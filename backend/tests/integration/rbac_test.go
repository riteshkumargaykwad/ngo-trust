//go:build integration

package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/testutil"
	"github.com/trust-ngo/backend/internal/utils"
)

// access describes who may call a route.
type access int

const (
	public       access = iota // anyone, signed in or not
	authed                     // any signed-in user
	ngoOnly                    // role ngo_admin
	adminOnly                  // role platform_admin
	ngoOrAdmin                 // role ngo_admin or platform_admin
	donorOnly                  // role donor
	donorOrAdmin               // role donor or platform_admin
)

func (a access) allows(role string) bool {
	switch a {
	case public, authed:
		return true
	case ngoOnly:
		return role == models.RoleNGOAdmin
	case adminOnly:
		return role == models.RolePlatformAdmin
	case ngoOrAdmin:
		return role == models.RoleNGOAdmin || role == models.RolePlatformAdmin
	case donorOnly:
		return role == models.RoleDonor
	case donorOrAdmin:
		return role == models.RoleDonor || role == models.RolePlatformAdmin
	}
	return false
}

// The RBAC matrix (AC3.5). Every route of the API must be listed here with the roles that may call it.
// The test below fails if a route is added without a decision, or if an entry is stale.
var rbacMatrix = map[string]access{
	"GET /healthz": public,

	"POST /api/v1/auth/register":        public,
	"POST /api/v1/auth/login":           public,
	"POST /api/v1/auth/refresh":         public,
	"POST /api/v1/auth/forgot-password": public,
	"POST /api/v1/auth/reset-password":  public,
	"POST /api/v1/auth/logout":          authed,

	"GET /api/v1/me":           authed,
	"PATCH /api/v1/me":         authed,
	"GET /api/v1/me/ngo":       ngoOnly,
	"GET /api/v1/me/campaigns": ngoOnly,

	"POST /api/v1/ngos":               ngoOnly,
	"GET /api/v1/ngos/:id":            public,
	"PATCH /api/v1/ngos/:id":          ngoOnly,
	"POST /api/v1/ngos/:id/documents": ngoOnly,
	"GET /api/v1/documents/:id/file":  ngoOrAdmin,

	"GET /api/v1/categories":             public,
	"GET /api/v1/campaigns":              public,
	"GET /api/v1/campaigns/:id":          public,
	"GET /api/v1/files/*key":             public,
	"POST /api/v1/campaigns":             ngoOnly,
	"PATCH /api/v1/campaigns/:id":        ngoOnly,
	"POST /api/v1/campaigns/:id/publish": ngoOnly,
	"POST /api/v1/campaigns/:id/cover":   ngoOnly,

	"GET /api/v1/admin/ngos":              adminOnly,
	"POST /api/v1/admin/ngos/:id/approve": adminOnly,
	"POST /api/v1/admin/ngos/:id/reject":  adminOnly,
	"POST /api/v1/admin/categories":       adminOnly,

	// Phase 4: donations, payments, monthly gifts
	"POST /api/v1/campaigns/:id/donate":       donorOnly,
	"POST /api/v1/payments/verify":            donorOnly,
	"POST /api/v1/payments/webhook":           public, // authenticated by the gateway's HMAC signature
	"POST /api/v1/payments/mock/pay":          donorOnly,
	"GET /api/v1/me/donations":                donorOnly,
	"GET /api/v1/donations/:id":               donorOrAdmin,
	"GET /api/v1/donations/:id/receipt":       donorOrAdmin,
	"POST /api/v1/admin/donations/:id/refund": adminOnly,
	"POST /api/v1/subscriptions":              donorOnly,
	"GET /api/v1/subscriptions":               donorOnly,
	"POST /api/v1/subscriptions/:id/cancel":   donorOnly,

	// dashboards and admin lists
	"GET /api/v1/stats":            public,
	"GET /api/v1/me/dashboard":     donorOnly,
	"GET /api/v1/me/ngo/dashboard": ngoOnly,
	"GET /api/v1/admin/dashboard":  adminOnly,
	"GET /api/v1/admin/donations":  adminOnly,
	"GET /api/v1/admin/campaigns":  adminOnly,
}

func TestRBACMatrix(t *testing.T) { // AC3.5
	c := newClient(t)

	// the matrix and the router must describe exactly the same routes
	registered := map[string]bool{}
	for _, r := range c.app.Router.Routes() {
		registered[r.Method+" "+r.Path] = true
	}
	for key := range registered {
		_, ok := rbacMatrix[key]
		assert.True(t, ok, "route %q has no entry in the RBAC matrix: decide who may call it", key)
	}
	for key := range rbacMatrix {
		assert.True(t, registered[key], "matrix entry %q does not match any route (stale?)", key)
	}

	// identities. The NGO admin owns a verified NGO so service-level rules never get in the way.
	_, donor, _ := register(c, models.RoleDonor)
	_, ngo, _ := register(c, models.RoleNGOAdmin)
	r := c.do("POST", "/api/v1/ngos", map[string]string{"name": "RBAC NGO " + testutil.Token(), "registration_no": "REG-" + testutil.Token()}, ngo)
	require.Equal(t, 201, r.Code)
	require.Equal(t, 200, c.do("POST", "/api/v1/admin/ngos/"+r.Str("data.id")+"/approve", nil, adminToken(c)).Code)
	admin := adminToken(c)

	identities := []struct {
		name, role, token string
	}{
		{"anonymous", "", ""}, {"donor", models.RoleDonor, donor}, {"ngo_admin", models.RoleNGOAdmin, ngo}, {"platform_admin", models.RolePlatformAdmin, admin},
	}

	expired := func() string {
		j := utils.NewJWT(strings.Repeat("s", 40), 15*time.Minute)
		j.SetClock(func() time.Time { return time.Now().Add(-time.Hour) })
		tok, _, _ := j.Issue(uuid.New(), models.RoleNGOAdmin)
		return tok
	}()

	checked := 0
	for key, rule := range rbacMatrix {
		method, path, _ := strings.Cut(key, " ")
		url := strings.NewReplacer(":id", uuid.NewString(), "*key", "covers/none.png").Replace(path)

		for _, id := range identities {
			var res *resp
			switch method {
			case "POST", "PATCH":
				res = c.do(method, url, nil, id.token)
			default:
				res = c.do(method, url, nil, id.token)
			}
			label := key + " as " + id.name

			switch {
			case rule == public || (id.role != "" && rule.allows(id.role)):
				assert.NotContains(t, []int{401, 403}, res.Code, "%s must be allowed, got %d: %s", label, res.Code, res.Body)
			case id.role == "":
				assert.Equal(t, 401, res.Code, "%s must be 401 (not signed in), got %d", label, res.Code)
				assert.Equal(t, "UNAUTHENTICATED", res.Code2(), label)
			default:
				assert.Equal(t, 403, res.Code, "%s must be 403 (wrong role), got %d", label, res.Code)
				assert.Equal(t, "FORBIDDEN", res.Code2(), label)
			}
			checked++
		}

		// a signed-in route never accepts a bad, tampered or expired token
		if rule != public {
			for name, tok := range map[string]string{"expired token": expired, "garbage token": "abc.def.ghi"} {
				res := c.do(method, url, nil, tok)
				assert.Equal(t, 401, res.Code, "%s with %s must be 401, got %d", key, name, res.Code)
			}
		}
	}
	t.Logf("checked %d route x identity combinations over %d routes", checked, len(rbacMatrix))
	assert.GreaterOrEqual(t, checked, 100)
}

func TestOptionalAuthRoutesRejectBadTokens(t *testing.T) {
	c := newClient(t)
	for _, p := range []string{"/api/v1/campaigns/" + uuid.NewString(), "/api/v1/ngos/" + uuid.NewString()} {
		assert.Equal(t, 401, c.do("GET", p, nil, "garbage").Code, p+": a bad token is a 401, not a silent downgrade to anonymous")
		assert.Equal(t, 404, c.do("GET", p, nil, "").Code, p+": no token is fine")
	}
}

func TestUnknownIDsAre404NotServerErrors(t *testing.T) {
	c := newClient(t)
	admin := adminToken(c)
	for _, p := range []string{"/api/v1/campaigns/not-a-uuid", "/api/v1/ngos/12345", "/api/v1/documents/xyz/file"} {
		r := c.do("GET", p, nil, admin)
		assert.Equal(t, 404, r.Code, p)
		assert.Equal(t, "NOT_FOUND", r.Code2(), p)
	}
}
