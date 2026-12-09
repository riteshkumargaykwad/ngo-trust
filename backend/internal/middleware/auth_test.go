package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/utils"
	"github.com/trust-ngo/backend/internal/views/responses"
)

const secret = "0123456789abcdef0123456789abcdef"

func authRouter(j *utils.JWT) *gin.Engine {
	r := gin.New()
	r.GET("/private", Auth(j), func(c *gin.Context) {
		a := MustActor(c)
		responses.OK(c, gin.H{"id": a.ID.String(), "role": a.Role})
	})
	r.GET("/ngo-only", Auth(j), RequireRole(models.RoleNGOAdmin), func(c *gin.Context) { responses.OK(c, gin.H{}) })
	r.GET("/two-roles", Auth(j), RequireRole(models.RoleNGOAdmin, models.RolePlatformAdmin), func(c *gin.Context) { responses.OK(c, gin.H{}) })
	r.GET("/rbac-without-auth", RequireRole(models.RoleDonor), func(c *gin.Context) { responses.OK(c, gin.H{}) })
	r.GET("/maybe", OptionalAuth(j), func(c *gin.Context) {
		if a := ActorPtr(c); a != nil {
			responses.OK(c, gin.H{"who": a.Role})
			return
		}
		responses.OK(c, gin.H{"who": "anonymous"})
	})
	return r
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func TestAuth_RequiresValidToken(t *testing.T) {
	j := utils.NewJWT(secret, time.Minute)
	r := authRouter(j)
	good, _, _ := j.Issue(uuid.New(), models.RoleDonor)

	w := do(r, "GET", "/private", bearer(good))
	assert.Equal(t, 200, w.Code)

	for name, h := range map[string]map[string]string{
		"no header":     nil,
		"empty bearer":  {"Authorization": "Bearer "},
		"basic scheme":  {"Authorization": "Basic abc"},
		"garbage token": bearer("abc.def.ghi"),
		"token only":    {"Authorization": good},
	} {
		t.Run(name, func(t *testing.T) {
			w := do(r, "GET", "/private", h)
			assert.Equal(t, 401, w.Code)
			assert.Contains(t, w.Body.String(), "UNAUTHENTICATED")
		})
	}
}

func TestAuth_AcceptsLowercaseBearer(t *testing.T) {
	j := utils.NewJWT(secret, time.Minute)
	good, _, _ := j.Issue(uuid.New(), models.RoleDonor)
	assert.Equal(t, 200, do(authRouter(j), "GET", "/private", map[string]string{"Authorization": "bearer " + good}).Code)
}

func TestAuth_ExpiredTokenIs401(t *testing.T) { // AC3.3
	now := time.Now()
	j := utils.NewJWT(secret, 15*time.Minute)
	j.SetClock(func() time.Time { return now.Add(-16 * time.Minute) })
	old, _, _ := j.Issue(uuid.New(), models.RoleDonor)
	j.SetClock(time.Now)
	w := do(authRouter(j), "GET", "/private", bearer(old))
	assert.Equal(t, 401, w.Code)
}

func TestRequireRole(t *testing.T) {
	j := utils.NewJWT(secret, time.Minute)
	r := authRouter(j)
	tok := func(role string) map[string]string { s, _, _ := j.Issue(uuid.New(), role); return bearer(s) }

	assert.Equal(t, 200, do(r, "GET", "/ngo-only", tok(models.RoleNGOAdmin)).Code)
	assert.Equal(t, 403, do(r, "GET", "/ngo-only", tok(models.RoleDonor)).Code)
	assert.Equal(t, 403, do(r, "GET", "/ngo-only", tok(models.RolePlatformAdmin)).Code)
	assert.Equal(t, 401, do(r, "GET", "/ngo-only", nil).Code)

	assert.Equal(t, 200, do(r, "GET", "/two-roles", tok(models.RolePlatformAdmin)).Code)
	assert.Equal(t, 200, do(r, "GET", "/two-roles", tok(models.RoleNGOAdmin)).Code)
	assert.Equal(t, 403, do(r, "GET", "/two-roles", tok(models.RoleDonor)).Code)

	// RequireRole without Auth in front must fail closed, not open
	assert.Equal(t, 401, do(r, "GET", "/rbac-without-auth", nil).Code)
}

func TestOptionalAuth(t *testing.T) {
	j := utils.NewJWT(secret, time.Minute)
	r := authRouter(j)
	assert.Contains(t, do(r, "GET", "/maybe", nil).Body.String(), "anonymous")

	s, _, _ := j.Issue(uuid.New(), models.RoleNGOAdmin)
	assert.Contains(t, do(r, "GET", "/maybe", bearer(s)).Body.String(), models.RoleNGOAdmin)

	// a bad token is still rejected, so clients know to refresh
	assert.Equal(t, 401, do(r, "GET", "/maybe", bearer("nonsense")).Code)
}

func TestCurrentActorWithoutAuth(t *testing.T) {
	r := gin.New()
	r.GET("/x", func(c *gin.Context) {
		_, ok := CurrentActor(c)
		assert.False(t, ok)
		assert.Nil(t, ActorPtr(c))
		c.Status(204)
	})
	assert.Equal(t, 204, do(r, "GET", "/x", nil).Code)
}

// ---------------------------------------------------------------- rate limit (NFR-S3)
func rateRouter(perMin int) *gin.Engine {
	r := gin.New()
	r.POST("/login", RateLimit(perMin), func(c *gin.Context) { c.Status(200) })
	return r
}

func fromIP(r http.Handler, ip string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/login", nil)
	req.RemoteAddr = ip + ":4000"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRateLimit_BlocksAfterTheBudget(t *testing.T) {
	r := rateRouter(3)
	for i := 0; i < 3; i++ {
		require.Equal(t, 200, fromIP(r, "198.51.100.1").Code, "request %d", i+1)
	}
	w := fromIP(r, "198.51.100.1")
	assert.Equal(t, 429, w.Code)
	assert.Contains(t, w.Body.String(), "RATE_LIMITED")
	assert.Equal(t, "60", w.Header().Get("Retry-After"))
}

func TestRateLimit_IsPerClient(t *testing.T) {
	r := rateRouter(1)
	assert.Equal(t, 200, fromIP(r, "198.51.100.1").Code)
	assert.Equal(t, 429, fromIP(r, "198.51.100.1").Code)
	assert.Equal(t, 200, fromIP(r, "198.51.100.2").Code, "another client has its own budget")
}

func TestRateLimit_DisabledWhenZero(t *testing.T) {
	r := rateRouter(0)
	for i := 0; i < 50; i++ {
		require.Equal(t, 200, fromIP(r, "198.51.100.1").Code)
	}
}

func TestClientIPMiddlewareStoresIP(t *testing.T) {
	r := gin.New()
	r.Use(ClientIP())
	r.GET("/ip", func(c *gin.Context) { c.String(200, utils.ClientIP(c.Request.Context())) })
	req := httptest.NewRequest("GET", "/ip", nil)
	req.RemoteAddr = "203.0.113.77:5555"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, "203.0.113.77", w.Body.String())
}
