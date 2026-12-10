package utils

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
)

const testSecret = "0123456789abcdef0123456789abcdef"

// ---------------------------------------------------------------- passwords
func TestHashPassword(t *testing.T) {
	old := BcryptCost
	BcryptCost = 4
	defer func() { BcryptCost = old }()

	h1, err := HashPassword("Passw0rd!")
	require.NoError(t, err)
	h2, _ := HashPassword("Passw0rd!")
	assert.NotEqual(t, h1, h2, "salted: same password gives different hashes")
	assert.NotContains(t, h1, "Passw0rd!")
	assert.True(t, strings.HasPrefix(h1, "$2"), "bcrypt format")
	assert.True(t, CheckPassword(h1, "Passw0rd!"))
	assert.False(t, CheckPassword(h1, "passw0rd!"))
	assert.False(t, CheckPassword("not-a-hash", "Passw0rd!"))
	BurnPasswordCheck("anything") // must not panic
}

func TestDefaultBcryptCostIs12(t *testing.T) { assert.Equal(t, 12, BcryptCost) } // NFR-S1

// ---------------------------------------------------------------- tokens
func TestOpaqueTokens(t *testing.T) {
	raw1, hash1, err := NewOpaqueToken()
	require.NoError(t, err)
	raw2, _, _ := NewOpaqueToken()
	assert.NotEqual(t, raw1, raw2)
	assert.GreaterOrEqual(t, len(raw1), 43, "256 bits of randomness")
	assert.Equal(t, hash1, HashToken(raw1))
	assert.Len(t, hash1, 64)
	assert.NotContains(t, hash1, raw1)
}

func TestSHA256Hex(t *testing.T) {
	assert.Equal(t, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", SHA256Hex(nil))
	assert.Equal(t, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", SHA256Hex([]byte("abc")))
}

// ---------------------------------------------------------------- JWT
func TestJWT_IssueAndParse(t *testing.T) {
	j := NewJWT(testSecret, 15*time.Minute)
	id := uuid.New()
	tok, exp, err := j.Issue(id, models.RoleNGOAdmin)
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(15*time.Minute), exp, 5*time.Second)

	c, err := j.Parse(tok)
	require.NoError(t, err)
	assert.Equal(t, id, c.UserID)
	assert.Equal(t, models.RoleNGOAdmin, c.Role)
}

func TestJWT_ExpiresAfterFifteenMinutes(t *testing.T) { // AC3.3
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	j := NewJWT(testSecret, 15*time.Minute)
	j.SetClock(func() time.Time { return now })
	tok, _, err := j.Issue(uuid.New(), models.RoleDonor)
	require.NoError(t, err)

	j.SetClock(func() time.Time { return now.Add(14*time.Minute + 59*time.Second) })
	_, err = j.Parse(tok)
	assert.NoError(t, err, "still valid just before 15 minutes")

	j.SetClock(func() time.Time { return now.Add(15*time.Minute + time.Second) })
	_, err = j.Parse(tok)
	assert.ErrorIs(t, err, ErrInvalidToken, "expired after 15 minutes")
}

func TestJWT_RejectsBadTokens(t *testing.T) {
	j := NewJWT(testSecret, time.Minute)
	good, _, _ := j.Issue(uuid.New(), models.RoleDonor)

	other := NewJWT("another-secret-another-secret-123456", time.Minute)
	foreign, _, _ := other.Issue(uuid.New(), models.RoleDonor)

	claims := func(role, iss string) jwt.Claims {
		return jwt.MapClaims{"sub": uuid.NewString(), "role": role, "iss": iss, "exp": time.Now().Add(time.Hour).Unix()}
	}
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims(models.RoleDonor, "trust-ngo")).SignedString(jwt.UnsafeAllowNoneSignatureType)
	hs512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, claims(models.RoleDonor, "trust-ngo")).SignedString([]byte(testSecret))
	wrongIssuer, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims(models.RoleDonor, "evil")).SignedString([]byte(testSecret))
	badRole, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims("superuser", "trust-ngo")).SignedString([]byte(testSecret))
	noExp, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": uuid.NewString(), "role": models.RoleDonor, "iss": "trust-ngo"}).SignedString([]byte(testSecret))
	badSub, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "not-a-uuid", "role": models.RoleDonor, "iss": "trust-ngo", "exp": time.Now().Add(time.Hour).Unix()}).SignedString([]byte(testSecret))

	cases := map[string]string{
		"empty": "", "garbage": "not.a.jwt", "tampered": good[:len(good)-3] + "abc",
		"payload swapped": strings.Split(good, ".")[0] + "." + strings.Split(foreign, ".")[1] + "." + strings.Split(good, ".")[2],
		"wrong secret":    foreign, "alg none": none, "alg HS512": hs512, "wrong issuer": wrongIssuer,
		"unknown role": badRole, "no expiry": noExp, "bad subject": badSub,
	}
	for name, tok := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := j.Parse(tok)
			assert.ErrorIs(t, err, ErrInvalidToken)
		})
	}
}

// ---------------------------------------------------------------- uploads (NFR-S4)
func TestDetectUpload(t *testing.T) {
	jpeg := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 64)...)
	png := append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 64)...)
	cases := []struct {
		name string
		data []byte
		mime string
		ok   bool
	}{
		{"pdf", []byte("%PDF-1.7\n%âãÏÓ\n"), "application/pdf", true},
		{"png", png, "image/png", true},
		{"jpeg", jpeg, "image/jpeg", true},
		{"windows exe", append([]byte("MZ\x90\x00"), make([]byte, 64)...), "application/octet-stream", false},
		{"html", []byte("<!DOCTYPE html><html><script>alert(1)</script></html>"), "text/html", false},
		{"svg", []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"></svg>`), "text/xml", false},
		{"plain text", []byte("hello world"), "text/plain", false},
		{"zip", []byte("PK\x03\x04rest"), "application/zip", false},
		{"empty", nil, "text/plain", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mime, ext, ok := DetectUpload(c.data)
			assert.Equal(t, c.ok, ok)
			if c.ok {
				assert.Equal(t, c.mime, mime)
				assert.NotEmpty(t, ext)
			}
		})
	}
	assert.True(t, IsImage("image/png"))
	assert.False(t, IsImage("application/pdf"))
}

func TestMaxUploadIs10MB(t *testing.T) { assert.Equal(t, int64(10*1024*1024), MaxUploadBytes) }

// ---------------------------------------------------------------- validation
func TestNormalizeEmail(t *testing.T) {
	good := map[string]string{"A@B.com": "a@b.com", "  user@example.org ": "user@example.org", "first.last+tag@sub.example.co.in": "first.last+tag@sub.example.co.in"}
	for in, want := range good {
		got, ok := NormalizeEmail(in)
		assert.True(t, ok, in)
		assert.Equal(t, want, got)
	}
	for _, bad := range []string{"", "plain", "a@b", "@b.com", "a b@c.com", "Name <a@b.com>", "a@b.com, c@d.com", strings.Repeat("a", 250) + "@b.com"} {
		_, ok := NormalizeEmail(bad)
		assert.False(t, ok, bad)
	}
}

func TestPasswordProblems(t *testing.T) {
	assert.Empty(t, PasswordProblems("Passw0rd"))
	assert.Empty(t, PasswordProblems("Ünïcode9Pass"))
	assert.Contains(t, PasswordProblems("Sh0rt"), "must be at least 8 characters")
	assert.Contains(t, PasswordProblems("alllowercase1"), "must include an uppercase letter")
	assert.Contains(t, PasswordProblems("ALLUPPERCASE1"), "must include a lowercase letter")
	assert.Contains(t, PasswordProblems("NoDigitsHere"), "must include a digit")
	assert.Contains(t, PasswordProblems("Password123"), "is too common; choose a stronger password")
	assert.Contains(t, PasswordProblems("A1a"+strings.Repeat("x", 80)), "must be at most 72 characters")
	assert.Len(t, PasswordProblems(""), 4)

	assert.True(t, PasswordContainsPersonalInfo("Asha12345", "Asha Patil", "donor@example.org"))
	assert.True(t, PasswordContainsPersonalInfo("MyDonor99", "Rohan", "donor@example.org"))
	assert.False(t, PasswordContainsPersonalInfo("Strong-99Pass", "Asha Patil", "donor@example.org"))

	assert.True(t, HasUnsafeText("<script>alert(1)</script>"))
	assert.False(t, HasUnsafeText("Dr. Kavita Rao-Patil"))
}

func TestCollector(t *testing.T) {
	var c Collector
	assert.NoError(t, c.Err())
	assert.False(t, c.Required("name", "   "))
	assert.True(t, c.Required("ok", "x"))
	c.MaxLen("title", strings.Repeat("é", 6), 5)
	err := c.Err()
	require.Error(t, err)
	ae := AsAppError(err)
	assert.Equal(t, 422, ae.Status)
	require.Len(t, ae.Details, 2)
	assert.Equal(t, "name", ae.Details[0].Field)
	assert.Equal(t, "must be at most 5 characters", ae.Details[1].Message)
}

func TestFieldValidationHelpers(t *testing.T) {
	assert.Equal(t, 413, PayloadTooLarge("x").Status)
	assert.Equal(t, 415, UnsupportedMedia("x").Status)
	assert.Equal(t, 429, Locked("x").Status)
	assert.Equal(t, CodeAccountLocked, Locked("x").Code)
	assert.Equal(t, CodeRateLimited, RateLimited("x").Code)
	assert.Equal(t, "email", FieldValidation("email", "bad").Details[0].Field)
}

func TestParseMoney(t *testing.T) {
	for in, want := range map[string]string{"0": "0.00", "500": "500.00", "1250.5": "1250.50", "99999999999.99": "99999999999.99", "007.10": "7.10"} {
		d, err := ParseMoney(in)
		require.NoError(t, err, in)
		assert.Equal(t, want, FormatMoney(d))
	}
	for _, bad := range []string{"", "-1", "+5", "1e3", "1,000", "abc", "1.234", ".5", "5.", " 5", "1000000000000", "NaN", "0x10"} {
		_, err := ParseMoney(bad)
		assert.ErrorIs(t, err, ErrInvalidMoney, bad)
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{"Eye-care & Vision": "eye-care-vision", "  Animal Welfare ": "animal-welfare", "Food & Hunger": "food-hunger", "!!!": "", "Ünï Café": "n-caf"} {
		assert.Equal(t, want, Slugify(in), in)
	}
}

func TestClientIPContext(t *testing.T) {
	ctx := WithClientIP(t.Context(), "203.0.113.9")
	assert.Equal(t, "203.0.113.9", ClientIP(ctx))
	assert.Equal(t, "", ClientIP(t.Context()))
}
