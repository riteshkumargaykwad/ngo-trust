//go:build integration

package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/testutil"
	"github.com/trust-ngo/backend/internal/utils"
)

func register(c *client, role string) (email, token, refresh string) {
	c.t.Helper()
	email = testutil.UniqueEmail(role)
	r := c.do("POST", "/api/v1/auth/register", map[string]string{"name": "Test " + role, "email": email, "password": testutil.Password, "role": role}, "")
	require.Equal(c.t, 201, r.Code, string(r.Body))
	return email, r.Str("data.access_token"), r.Str("data.refresh_token")
}

func adminToken(c *client) string {
	c.t.Helper()
	testutil.Admin(c.t, c.app) // makes sure the shared admin exists
	r := c.do("POST", "/api/v1/auth/login", map[string]string{"email": testutil.AdminEmail, "password": testutil.Password}, "")
	require.Equal(c.t, 200, r.Code, string(r.Body))
	return r.Str("data.access_token")
}

// ---------------------------------------------------------------- the demo from the plan
// Register an NGO -> admin approves -> NGO creates and publishes a campaign -> it shows on
// Home and is searchable.
func TestDemoFlow(t *testing.T) {
	c := newClient(t)
	_, ngoToken, _ := register(c, models.RoleNGOAdmin)

	// 1. the NGO registers and uploads a document
	ngoName := "Demo NGO " + testutil.Token()
	r := c.do("POST", "/api/v1/ngos", map[string]string{"name": ngoName, "registration_no": "REG-" + testutil.Token(), "city": "Pune"}, ngoToken)
	require.Equal(t, 201, r.Code, string(r.Body))
	assert.Equal(t, "pending", r.Str("data.status"))
	assert.False(t, r.Get("data.verified").(bool))
	ngoID := r.Str("data.id")

	r = c.upload("/api/v1/ngos/"+ngoID+"/documents", ngoToken, map[string]string{"doc_type": "registration_certificate"}, "certificate.pdf", testutil.PDF())
	require.Equal(t, 201, r.Code, string(r.Body))
	assert.Equal(t, utils.SHA256Hex(testutil.PDF()), r.Str("data.sha256"))
	assert.NotContains(t, string(r.Body), "file_url", "the storage key is never exposed")

	// 2. a campaign cannot be created yet
	cat := c.do("GET", "/api/v1/categories", nil, "").Get("data").([]any)[0].(map[string]any)
	campaignBody := map[string]any{
		"title": "Eye camp " + testutil.Token(), "description": "Free eye screening for 500 people in rural Maharashtra.",
		"category_id": cat["id"], "target_amount": "100000.00", "min_donation": "100",
		"end_date": time.Now().UTC().AddDate(0, 0, 30).Format("2006-01-02"),
		"tiers":    []map[string]string{{"label": "Screening", "amount": "500", "impact_text": "Screens one person"}},
	}
	r = c.do("POST", "/api/v1/campaigns", campaignBody, ngoToken)
	assert.Equal(t, 403, r.Code, "unverified NGO (AC3.9)")

	// 3. the platform admin reviews and approves
	admin := adminToken(c)
	r = c.do("GET", "/api/v1/admin/ngos?status=pending&limit=50", nil, admin)
	require.Equal(t, 200, r.Code)
	var queued map[string]any
	for _, n := range r.Get("data").([]any) {
		if n.(map[string]any)["id"] == ngoID {
			queued = n.(map[string]any)
		}
	}
	if queued == nil {
		t.Log("the new NGO is not on the first page of a shared database; continuing")
	} else {
		require.Len(t, queued["documents"], 1)
		assert.Contains(t, queued["documents"].([]any)[0].(map[string]any)["download_url"], "/api/v1/documents/")
	}
	r = c.do("POST", "/api/v1/admin/ngos/"+ngoID+"/approve", nil, admin)
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.Equal(t, "verified", r.Str("data.status"))

	// 4. the NGO creates a draft (hidden from the public) and publishes it
	r = c.do("POST", "/api/v1/campaigns", campaignBody, ngoToken)
	require.Equal(t, 201, r.Code, string(r.Body))
	assert.Equal(t, "draft", r.Str("data.status"))
	id := r.Str("data.id")
	assert.Equal(t, 404, c.do("GET", "/api/v1/campaigns/"+id, nil, "").Code, "drafts are hidden")
	assert.Equal(t, 200, c.do("GET", "/api/v1/campaigns/"+id, nil, ngoToken).Code, "the owner sees their draft")

	r = c.do("POST", "/api/v1/campaigns/"+id+"/publish", nil, ngoToken)
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.Equal(t, "active", r.Str("data.status"))

	// 5. it shows on Home and is searchable
	token := strings.Fields(campaignBody["title"].(string))[2]
	r = c.do("GET", "/api/v1/campaigns?q="+token, nil, "")
	require.Equal(t, 200, r.Code)
	require.Equal(t, 1, r.Len("data"))
	assert.Equal(t, id, r.Get("data").([]any)[0].(map[string]any)["id"])
	assert.EqualValues(t, 1, r.Get("meta.total"))
	assert.Equal(t, ngoName, r.Str("data.0.ngo.name"))
	assert.Equal(t, true, r.Get("data.0.ngo.verified"))
	assert.Equal(t, "100000.00", r.Str("data.0.target_amount"))
	assert.EqualValues(t, 0, r.Get("data.0.progress_percent"))
	assert.EqualValues(t, 30, r.Get("data.0.days_left"))
	assert.Nil(t, r.Get("data.0.tiers"), "list cards do not carry tiers")

	r = c.do("GET", "/api/v1/campaigns?q=no-such-"+token, nil, "")
	assert.Equal(t, 200, r.Code)
	assert.Contains(t, string(r.Body), `"data":[]`)

	r = c.do("GET", "/api/v1/campaigns/"+id, nil, "")
	require.Equal(t, 200, r.Code)
	assert.Equal(t, 1, r.Len("data.tiers"))
	assert.Equal(t, "500.00", r.Str("data.tiers.0.amount"))
}

// ---------------------------------------------------------------- auth over HTTP (AC3.1 - AC3.4)
func TestAuthRegisterContract(t *testing.T) { // AC3.1
	c := newClient(t)
	email := testutil.UniqueEmail("contract")
	body := map[string]string{"name": "Asha", "email": email, "password": testutil.Password, "role": "donor"}

	r := c.do("POST", "/api/v1/auth/register", body, "")
	require.Equal(t, 201, r.Code, string(r.Body))
	assert.Equal(t, true, r.Get("success"))
	assert.Equal(t, email, r.Str("data.user.email"))
	assert.Equal(t, "donor", r.Str("data.user.role"))
	assert.NotEmpty(t, r.Str("data.access_token"))
	assert.NotEmpty(t, r.Str("data.refresh_token"))
	assert.EqualValues(t, 900, r.Get("data.expires_in"))
	for _, secret := range []string{"password", "hash", testutil.Password} {
		assert.NotContains(t, strings.ToLower(string(r.Body)), strings.ToLower(secret), "the response never contains password data")
	}

	r = c.do("POST", "/api/v1/auth/register", body, "")
	assert.Equal(t, 409, r.Code, "duplicate email")
	assert.Equal(t, "CONFLICT", r.Code2())
	body["email"] = strings.ToUpper(email)
	assert.Equal(t, 409, c.do("POST", "/api/v1/auth/register", body, "").Code, "duplicate email ignoring case")
}

func TestAuthRegisterValidation(t *testing.T) { // AC3.1
	c := newClient(t)
	weak := map[string]string{"name": "A", "email": testutil.UniqueEmail("weak"), "password": "abc", "role": "donor"}
	r := c.do("POST", "/api/v1/auth/register", weak, "")
	assert.Equal(t, 422, r.Code)
	assert.Equal(t, "VALIDATION_FAILED", r.Code2())
	assert.Equal(t, []string{"password", "password", "password"}, r.Fields(), "length, uppercase and digit are each reported")

	r = c.do("POST", "/api/v1/auth/register", map[string]string{"name": " ", "email": "not-an-email", "password": testutil.Password, "role": "platform_admin"}, "")
	assert.Equal(t, 422, r.Code)
	assert.ElementsMatch(t, []string{"name", "email", "role"}, r.Fields())

	assert.Equal(t, 400, c.do("POST", "/api/v1/auth/register", "{not json", "").Code)
	assert.Equal(t, 400, c.do("POST", "/api/v1/auth/register", nil, "").Code, "empty body")
	assert.Equal(t, 413, c.do("POST", "/api/v1/auth/register", `{"name":"`+strings.Repeat("x", 2<<20)+`"}`, "").Code, "oversized body")
}

func TestAuthLoginIsGenericAndLocks(t *testing.T) { // AC3.2
	c := newClient(t)
	email, _, _ := register(c, "donor")

	wrong := c.do("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": "Wrong-Passw0rd"}, "")
	ghost := c.do("POST", "/api/v1/auth/login", map[string]string{"email": testutil.UniqueEmail("ghost"), "password": "Wrong-Passw0rd"}, "")
	assert.Equal(t, 401, wrong.Code)
	assert.Equal(t, 401, ghost.Code)
	assert.JSONEq(t, string(wrong.Body), string(ghost.Body), "identical responses: no account enumeration")

	for i := 0; i < 4; i++ { // 2 failures so far (wrong + earlier), reach 5
		c.do("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": "Wrong-Passw0rd"}, "")
	}
	r := c.do("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": testutil.Password}, "")
	assert.Equal(t, 429, r.Code, "locked even with the right password")
	assert.Equal(t, "ACCOUNT_LOCKED", r.Code2())
}

func TestTokenLifecycle(t *testing.T) { // AC3.3
	c := newClient(t)
	_, access, refresh := register(c, "donor")

	assert.Equal(t, 200, c.do("GET", "/api/v1/me", nil, access).Code)

	// an expired access token is rejected
	old := utils.NewJWT(strings.Repeat("s", 40), 15*time.Minute)
	old.SetClock(func() time.Time { return time.Now().Add(-20 * time.Minute) })
	expired, _, _ := old.Issue(uuid.New(), models.RoleDonor)
	r := c.do("GET", "/api/v1/me", nil, expired)
	assert.Equal(t, 401, r.Code)
	assert.Equal(t, "UNAUTHENTICATED", r.Code2())

	// refresh rotates
	r = c.do("POST", "/api/v1/auth/refresh", map[string]string{"refresh_token": refresh}, "")
	require.Equal(t, 200, r.Code, string(r.Body))
	newRefresh := r.Str("data.refresh_token")
	assert.NotEqual(t, refresh, newRefresh)
	assert.Equal(t, 200, c.do("GET", "/api/v1/me", nil, r.Str("data.access_token")).Code)

	// replaying the old token is rejected and kills the session
	assert.Equal(t, 401, c.do("POST", "/api/v1/auth/refresh", map[string]string{"refresh_token": refresh}, "").Code)
	assert.Equal(t, 401, c.do("POST", "/api/v1/auth/refresh", map[string]string{"refresh_token": newRefresh}, "").Code)
	assert.Equal(t, 422, c.do("POST", "/api/v1/auth/refresh", map[string]string{}, "").Code, "missing token is a validation problem")
}

func TestLogoutAndMeAndProfile(t *testing.T) {
	c := newClient(t)
	_, access, refresh := register(c, "ngo_admin")

	r := c.do("PATCH", "/api/v1/me", map[string]string{"name": "  Renamed  ", "phone": "+91 98765 43210"}, access)
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.Equal(t, "Renamed", r.Str("data.name"))
	assert.Equal(t, "+91 98765 43210", r.Str("data.phone"))
	r = c.do("PATCH", "/api/v1/me", map[string]string{"name": "", "phone": "abc"}, access)
	assert.Equal(t, 422, r.Code)
	assert.ElementsMatch(t, []string{"name", "phone"}, r.Fields())

	assert.Equal(t, 204, c.do("POST", "/api/v1/auth/logout", map[string]string{"refresh_token": refresh}, access).Code)
	assert.Equal(t, 401, c.do("POST", "/api/v1/auth/refresh", map[string]string{"refresh_token": refresh}, "").Code)
	assert.Equal(t, 401, c.do("POST", "/api/v1/auth/logout", map[string]string{"refresh_token": refresh}, "").Code, "logout needs a token")
}

func TestForgotAndResetPasswordOverHTTP(t *testing.T) {
	c := newClient(t)
	email, _, _ := register(c, "donor")

	assert.Equal(t, 202, c.do("POST", "/api/v1/auth/forgot-password", map[string]string{"email": email}, "").Code)
	assert.Equal(t, 202, c.do("POST", "/api/v1/auth/forgot-password", map[string]string{"email": testutil.UniqueEmail("nobody")}, "").Code, "same answer for unknown emails")
	assert.Equal(t, 422, c.do("POST", "/api/v1/auth/forgot-password", map[string]string{"email": "bad"}, "").Code)

	var payload string
	require.NoError(t, testutil.DB(t).Raw("SELECT payload::text FROM email_outbox WHERE to_email = ? AND template='password_reset' LIMIT 1", email).Scan(&payload).Error)
	token := payload[strings.Index(payload, "token=")+6:]
	token = token[:strings.IndexAny(token, `"\`)]

	assert.Equal(t, 422, c.do("POST", "/api/v1/auth/reset-password", map[string]string{"token": token, "new_password": "weak"}, "").Code)
	assert.Equal(t, 204, c.do("POST", "/api/v1/auth/reset-password", map[string]string{"token": token, "new_password": "Brand-New1pass"}, "").Code)
	assert.Equal(t, 400, c.do("POST", "/api/v1/auth/reset-password", map[string]string{"token": token, "new_password": "Brand-New1pass"}, "").Code, "single use")
	assert.Equal(t, 200, c.do("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": "Brand-New1pass"}, "").Code)
}

func TestAuthEndpointsAreRateLimited(t *testing.T) { // NFR-S3
	c := newClient(t, func(cfg *config.Config) { cfg.AuthRateLimitPerMin = 3 })
	for i := 0; i < 3; i++ {
		r := c.do("POST", "/api/v1/auth/login", map[string]string{"email": "x@y.zz", "password": "nope"}, "")
		require.Equal(t, 401, r.Code, "request %d", i+1)
	}
	r := c.do("POST", "/api/v1/auth/login", map[string]string{"email": "x@y.zz", "password": "nope"}, "")
	assert.Equal(t, 429, r.Code)
	assert.Equal(t, "RATE_LIMITED", r.Code2())
	assert.Equal(t, "60", r.Header.Get("Retry-After"))
	assert.Equal(t, 200, c.do("GET", "/api/v1/categories", nil, "").Code, "only /auth/* is limited")
}
