package services_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/testutil"
	"github.com/trust-ngo/backend/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

func appErr(t *testing.T, err error) *utils.AppError {
	t.Helper()
	require.Error(t, err)
	ae := utils.AsAppError(err)
	require.NotNil(t, ae)
	return ae
}

func fieldsOf(ae *utils.AppError) []string {
	var out []string
	for _, d := range ae.Details {
		out = append(out, d.Field)
	}
	return out
}

// ---------------------------------------------------------------- register (AC3.1, AC3.4)
func TestRegister_CreatesUserWithBcryptHashOnly(t *testing.T) {
	a := testutil.NewApp(t)
	email := testutil.UniqueEmail("reg")
	res, err := a.Auth.Register(ctx, services.RegisterInput{Name: "Asha", Email: email, Password: testutil.Password, Role: models.RoleDonor})
	require.NoError(t, err)
	assert.NotEmpty(t, res.AccessToken)
	assert.NotEmpty(t, res.RefreshToken)
	assert.Equal(t, 900, res.ExpiresIn, "access token lives 15 minutes")

	// AC3.4: look at the row itself
	var hash string
	require.NoError(t, testutil.DB(t).Raw("SELECT password_hash FROM users WHERE id = ?", res.User.ID).Scan(&hash).Error)
	assert.NotContains(t, hash, testutil.Password)
	assert.NotEqual(t, testutil.Password, hash)
	cost, err := bcrypt.Cost([]byte(hash))
	require.NoError(t, err, "stored value is a bcrypt hash")
	assert.Equal(t, 4, cost, "cost comes from config (4 in tests, 12 in production)")
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(hash), []byte(testutil.Password)))

	// the refresh token is stored only as a hash
	var n int
	require.NoError(t, testutil.DB(t).Raw("SELECT count(*) FROM refresh_tokens WHERE user_id = ? AND token_hash = ?", res.User.ID, utils.HashToken(res.RefreshToken)).Scan(&n).Error)
	assert.Equal(t, 1, n)
	require.NoError(t, testutil.DB(t).Raw("SELECT count(*) FROM refresh_tokens WHERE token_hash = ?", res.RefreshToken).Scan(&n).Error)
	assert.Equal(t, 0, n, "the raw refresh token is never stored")
}

func TestRegister_DuplicateEmailIs409CaseInsensitive(t *testing.T) {
	a := testutil.NewApp(t)
	email := testutil.UniqueEmail("dup")
	in := services.RegisterInput{Name: "A", Email: email, Password: testutil.Password, Role: models.RoleDonor}
	_, err := a.Auth.Register(ctx, in)
	require.NoError(t, err)

	in.Email = strings.ToUpper(email)
	ae := appErr(t, func() error { _, err := a.Auth.Register(ctx, in); return err }())
	assert.Equal(t, 409, ae.Status)
	assert.Equal(t, utils.CodeConflict, ae.Code)
}

func TestRegister_OnlyDonorAndNGOAdminAllowed(t *testing.T) {
	a := testutil.NewApp(t)
	for _, role := range []string{models.RolePlatformAdmin, "superuser", ""} {
		_, err := a.Auth.Register(ctx, services.RegisterInput{Name: "A", Email: testutil.UniqueEmail("role"), Password: testutil.Password, Role: role})
		ae := appErr(t, err)
		assert.Equal(t, 422, ae.Status, role)
		assert.Contains(t, fieldsOf(ae), "role")
	}
}

func TestRegister_WritesAuditRow(t *testing.T) {
	a := testutil.NewApp(t)
	res := testutil.Register(t, a, models.RoleDonor)
	var action string
	require.NoError(t, testutil.DB(t).Raw("SELECT action FROM audit_logs WHERE entity_type='user' AND entity_id = ? ORDER BY id LIMIT 1", res.User.ID.String()).Scan(&action).Error)
	assert.Equal(t, "user.register", action)
}

// ---------------------------------------------------------------- login (AC3.2)
func TestLogin_Succeeds(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleNGOAdmin)
	res, err := a.Auth.Login(ctx, reg.User.Email, testutil.Password)
	require.NoError(t, err)
	assert.Equal(t, reg.User.ID, res.User.ID)
	claims, err := a.JWT.Parse(res.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, models.RoleNGOAdmin, claims.Role)

	// email lookup ignores case and surrounding spaces are handled at the request layer
	_, err = a.Auth.Login(ctx, strings.ToUpper(reg.User.Email), testutil.Password)
	assert.NoError(t, err)
}

func TestLogin_WrongPasswordAndUnknownEmailLookIdentical(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)

	_, e1 := a.Auth.Login(ctx, reg.User.Email, "Wrong-Passw0rd")
	_, e2 := a.Auth.Login(ctx, testutil.UniqueEmail("ghost"), "Wrong-Passw0rd")
	ae1, ae2 := appErr(t, e1), appErr(t, e2)
	assert.Equal(t, 401, ae1.Status)
	assert.Equal(t, ae1.Status, ae2.Status)
	assert.Equal(t, ae1.Code, ae2.Code)
	assert.Equal(t, ae1.Message, ae2.Message, "must not reveal whether the email exists")
	assert.Nil(t, ae1.Details)
}

func TestLogin_LocksAfterFiveFailures(t *testing.T) { // AC3.2
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)
	now := time.Now()
	a.Auth.SetClock(func() time.Time { return now })

	for i := 1; i <= 5; i++ {
		_, err := a.Auth.Login(ctx, reg.User.Email, "Wrong-Passw0rd")
		assert.Equal(t, 401, appErr(t, err).Status, "failure %d", i)
	}
	// sixth attempt is blocked, even with the right password
	_, err := a.Auth.Login(ctx, reg.User.Email, testutil.Password)
	ae := appErr(t, err)
	assert.Equal(t, 429, ae.Status)
	assert.Equal(t, utils.CodeAccountLocked, ae.Code)
	assert.Contains(t, ae.Message, "minute")

	// still locked 14 minutes later
	a.Auth.SetClock(func() time.Time { return now.Add(14 * time.Minute) })
	_, err = a.Auth.Login(ctx, reg.User.Email, testutil.Password)
	assert.Equal(t, 429, appErr(t, err).Status)

	// unlocked after 15 minutes
	a.Auth.SetClock(func() time.Time { return now.Add(16 * time.Minute) })
	_, err = a.Auth.Login(ctx, reg.User.Email, testutil.Password)
	assert.NoError(t, err)
}

func TestLogin_FailuresOutsideTheWindowDoNotAccumulate(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)
	now := time.Now()

	a.Auth.SetClock(func() time.Time { return now })
	for i := 0; i < 4; i++ {
		_, _ = a.Auth.Login(ctx, reg.User.Email, "Wrong-Passw0rd")
	}
	// 16 minutes later the old failures are forgotten: 4 more failures still do not lock
	a.Auth.SetClock(func() time.Time { return now.Add(16 * time.Minute) })
	for i := 0; i < 4; i++ {
		_, err := a.Auth.Login(ctx, reg.User.Email, "Wrong-Passw0rd")
		assert.Equal(t, 401, appErr(t, err).Status)
	}
	_, err := a.Auth.Login(ctx, reg.User.Email, testutil.Password)
	assert.NoError(t, err, "not locked: only 4 failures inside the current window")
}

func TestLogin_SuccessResetsTheFailureCounter(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)
	for i := 0; i < 4; i++ {
		_, _ = a.Auth.Login(ctx, reg.User.Email, "Wrong-Passw0rd")
	}
	_, err := a.Auth.Login(ctx, reg.User.Email, testutil.Password)
	require.NoError(t, err)
	for i := 0; i < 4; i++ { // would have locked if the counter had not been reset
		_, _ = a.Auth.Login(ctx, reg.User.Email, "Wrong-Passw0rd")
	}
	_, err = a.Auth.Login(ctx, reg.User.Email, testutil.Password)
	assert.NoError(t, err)
}

func TestLogin_DisabledAccountCannotLogIn(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)
	require.NoError(t, testutil.DB(t).Model(&models.User{}).Where("id = ?", reg.User.ID).Update("is_active", false).Error)
	_, err := a.Auth.Login(ctx, reg.User.Email, testutil.Password)
	assert.Equal(t, 401, appErr(t, err).Status)
	_, err = a.Users.Get(ctx, reg.User.ID)
	assert.Equal(t, 401, appErr(t, err).Status, "an existing token stops working for a disabled user")
}

// ---------------------------------------------------------------- refresh (AC3.3)
func TestRefresh_RotatesTheToken(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)

	next, err := a.Auth.Refresh(ctx, reg.RefreshToken)
	require.NoError(t, err)
	assert.NotEqual(t, reg.RefreshToken, next.RefreshToken, "a new refresh token every time")
	assert.NotEmpty(t, next.AccessToken)
	assert.Equal(t, reg.User.ID, next.User.ID)

	// both belong to one family
	var fams []string
	require.NoError(t, testutil.DB(t).Raw("SELECT DISTINCT family_id::text FROM refresh_tokens WHERE user_id = ?", reg.User.ID).Scan(&fams).Error)
	assert.Len(t, fams, 1)
}

func TestRefresh_ReusingAnOldTokenRevokesTheWholeSession(t *testing.T) { // AC3.3
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)
	second, err := a.Auth.Refresh(ctx, reg.RefreshToken)
	require.NoError(t, err)

	// an attacker (or a bug) replays the first token
	_, err = a.Auth.Refresh(ctx, reg.RefreshToken)
	assert.Equal(t, 401, appErr(t, err).Status)

	// the legitimate newest token is now dead too: the session was revoked
	_, err = a.Auth.Refresh(ctx, second.RefreshToken)
	assert.Equal(t, 401, appErr(t, err).Status)
}

func TestRefresh_RejectsUnknownAndExpiredTokens(t *testing.T) {
	a := testutil.NewApp(t)
	_, err := a.Auth.Refresh(ctx, "nope")
	assert.Equal(t, 401, appErr(t, err).Status)

	reg := testutil.Register(t, a, models.RoleDonor)
	a.Auth.SetClock(func() time.Time { return time.Now().Add(8 * 24 * time.Hour) })
	_, err = a.Auth.Refresh(ctx, reg.RefreshToken)
	assert.Equal(t, 401, appErr(t, err).Status, "refresh tokens last 7 days")
}

func TestRefresh_TwoSessionsAreIndependent(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)
	other, err := a.Auth.Login(ctx, reg.User.Email, testutil.Password) // a second device
	require.NoError(t, err)

	_, _ = a.Auth.Refresh(ctx, reg.RefreshToken)
	_, _ = a.Auth.Refresh(ctx, reg.RefreshToken) // reuse kills session 1 only
	_, err = a.Auth.Refresh(ctx, other.RefreshToken)
	assert.NoError(t, err, "the other device stays signed in")
}

func TestLogout_RevokesTheSession(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)
	require.NoError(t, a.Auth.Logout(ctx, testutil.ActorOf(reg), reg.RefreshToken))
	_, err := a.Auth.Refresh(ctx, reg.RefreshToken)
	assert.Equal(t, 401, appErr(t, err).Status)
	assert.NoError(t, a.Auth.Logout(ctx, testutil.ActorOf(reg), reg.RefreshToken), "logging out twice is harmless")
	assert.NoError(t, a.Auth.Logout(ctx, testutil.ActorOf(reg), "unknown-token"))
}

func TestLogout_CannotEndSomeoneElsesSession(t *testing.T) {
	a := testutil.NewApp(t)
	victim := testutil.Register(t, a, models.RoleDonor)
	attacker := testutil.Register(t, a, models.RoleDonor)
	require.NoError(t, a.Auth.Logout(ctx, testutil.ActorOf(attacker), victim.RefreshToken))
	_, err := a.Auth.Refresh(ctx, victim.RefreshToken)
	assert.NoError(t, err, "the victim's session is untouched")
}

// ---------------------------------------------------------------- password reset (FR-1.8)
func resetTokenFor(t *testing.T, email string) string {
	t.Helper()
	var payload string
	require.NoError(t, testutil.DB(t).Raw(
		"SELECT payload::text FROM email_outbox WHERE to_email = ? AND template = 'password_reset' ORDER BY created_at DESC LIMIT 1", email).Scan(&payload).Error)
	var p map[string]string
	require.NoError(t, json.Unmarshal([]byte(payload), &p))
	idx := strings.Index(p["reset_url"], "token=")
	require.GreaterOrEqual(t, idx, 0)
	return p["reset_url"][idx+len("token="):]
}

func TestPasswordReset_FullFlow(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)
	require.NoError(t, a.Auth.ForgotPassword(ctx, reg.User.Email))
	token := resetTokenFor(t, reg.User.Email)

	// only the hash is stored
	var n int
	require.NoError(t, testutil.DB(t).Raw("SELECT count(*) FROM password_reset_tokens WHERE token_hash = ?", token).Scan(&n).Error)
	assert.Equal(t, 0, n)

	require.NoError(t, a.Auth.ResetPassword(ctx, token, "Brand-New1pass"))

	_, err := a.Auth.Login(ctx, reg.User.Email, testutil.Password)
	assert.Equal(t, 401, appErr(t, err).Status, "old password no longer works")
	_, err = a.Auth.Login(ctx, reg.User.Email, "Brand-New1pass")
	assert.NoError(t, err)

	_, err = a.Auth.Refresh(ctx, reg.RefreshToken)
	assert.Equal(t, 401, appErr(t, err).Status, "all old sessions are ended")

	err = a.Auth.ResetPassword(ctx, token, "Another-New1pass")
	assert.Equal(t, 400, appErr(t, err).Status, "a reset link works once")
}

func TestPasswordReset_UnknownEmailLooksTheSameAndQueuesNothing(t *testing.T) {
	a := testutil.NewApp(t)
	email := testutil.UniqueEmail("nobody")
	assert.NoError(t, a.Auth.ForgotPassword(ctx, email))
	var n int
	require.NoError(t, testutil.DB(t).Raw("SELECT count(*) FROM email_outbox WHERE to_email = ?", email).Scan(&n).Error)
	assert.Equal(t, 0, n)
}

func TestPasswordReset_ExpiresAfter30Minutes(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)
	require.NoError(t, a.Auth.ForgotPassword(ctx, reg.User.Email))
	token := resetTokenFor(t, reg.User.Email)

	a.Auth.SetClock(func() time.Time { return time.Now().Add(31 * time.Minute) })
	assert.Equal(t, 400, appErr(t, a.Auth.ResetPassword(ctx, token, "Brand-New1pass")).Status)
}

func TestPasswordReset_BadTokenAndLockResetting(t *testing.T) {
	a := testutil.NewApp(t)
	assert.Equal(t, 400, appErr(t, a.Auth.ResetPassword(ctx, "not-a-token", "Brand-New1pass")).Status)

	reg := testutil.Register(t, a, models.RoleDonor)
	for i := 0; i < 5; i++ {
		_, _ = a.Auth.Login(ctx, reg.User.Email, "Wrong-Passw0rd")
	}
	require.NoError(t, a.Auth.ForgotPassword(ctx, reg.User.Email))
	require.NoError(t, a.Auth.ResetPassword(ctx, resetTokenFor(t, reg.User.Email), "Brand-New1pass"))
	_, err := a.Auth.Login(ctx, reg.User.Email, "Brand-New1pass")
	assert.NoError(t, err, "a reset also clears the lockout")
}

// ---------------------------------------------------------------- admin seeding and profile
func TestEnsureAdmin_IsIdempotent(t *testing.T) {
	a := testutil.NewApp(t)
	email := testutil.UniqueEmail("seed")
	created, err := a.Auth.EnsureAdmin(ctx, "Seed Admin", email, testutil.Password)
	require.NoError(t, err)
	assert.True(t, created)
	created, err = a.Auth.EnsureAdmin(ctx, "Seed Admin", email, "Different-Passw0rd")
	require.NoError(t, err)
	assert.False(t, created)

	res, err := a.Auth.Login(ctx, email, testutil.Password)
	require.NoError(t, err, "the existing admin's password is not overwritten")
	assert.Equal(t, models.RolePlatformAdmin, res.User.Role)
}

func TestUpdateProfile(t *testing.T) {
	a := testutil.NewApp(t)
	reg := testutil.Register(t, a, models.RoleDonor)

	u, err := a.Users.UpdateProfile(ctx, reg.User.ID, services.ProfileInput{Name: "  New Name ", Phone: "+91 98765 43210"})
	require.NoError(t, err)
	assert.Equal(t, "New Name", u.Name)
	require.NotNil(t, u.Phone)

	u, err = a.Users.UpdateProfile(ctx, reg.User.ID, services.ProfileInput{Name: "New Name", Phone: ""})
	require.NoError(t, err)
	assert.Nil(t, u.Phone, "an empty phone clears it")

	for name, in := range map[string]services.ProfileInput{
		"blank name": {Name: "  "}, "long name": {Name: strings.Repeat("x", 101)}, "bad phone": {Name: "A", Phone: "call me"},
	} {
		_, err := a.Users.UpdateProfile(ctx, reg.User.ID, in)
		assert.Equal(t, 422, appErr(t, err).Status, name)
	}
}
