package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/utils"
	"github.com/trust-ngo/backend/internal/views/responses"
)

func init() { gin.SetMode(gin.TestMode) }

func newRouter(mw ...gin.HandlerFunc) *gin.Engine {
	r := gin.New()
	r.Use(mw...)
	r.GET("/ok", func(c *gin.Context) { responses.OK(c, gin.H{"x": 1}) })
	r.GET("/fail", func(c *gin.Context) { responses.Error(c, utils.Conflict("dup")) })
	r.GET("/boom", func(c *gin.Context) { panic("kaboom secret=abc") })
	return r
}

func do(r http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ---------------------------------------------------------------- request id
func TestRequestID_GeneratesWhenMissing(t *testing.T) {
	w := do(newRouter(RequestID()), "GET", "/ok", nil)
	assert.Len(t, w.Header().Get(HeaderRequestID), 36) // uuid
}

func TestRequestID_KeepsSafeClientValue(t *testing.T) {
	w := do(newRouter(RequestID()), "GET", "/ok", map[string]string{HeaderRequestID: "abc-123_X.y"})
	assert.Equal(t, "abc-123_X.y", w.Header().Get(HeaderRequestID))
}

func TestRequestID_ReplacesUnsafeClientValue(t *testing.T) {
	for _, bad := range []string{"has space", strings.Repeat("a", 65), "semi;colon", "<script>"} {
		w := do(newRouter(RequestID()), "GET", "/ok", map[string]string{HeaderRequestID: bad})
		assert.NotEqual(t, bad, w.Header().Get(HeaderRequestID), bad)
		assert.Len(t, w.Header().Get(HeaderRequestID), 36)
	}
}

// ---------------------------------------------------------------- security headers
func TestSecurityHeaders(t *testing.T) {
	w := do(newRouter(SecurityHeaders(false)), "GET", "/ok", nil)
	assert.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", w.Header().Get("X-Frame-Options"))
	assert.NotEmpty(t, w.Header().Get("Content-Security-Policy"))
	assert.Empty(t, w.Header().Get("Strict-Transport-Security"))
}

func TestSecurityHeaders_HSTSInProduction(t *testing.T) {
	w := do(newRouter(SecurityHeaders(true)), "GET", "/ok", nil)
	assert.Contains(t, w.Header().Get("Strict-Transport-Security"), "max-age=31536000")
}

func TestSecurityHeaders_PresentOnErrorsToo(t *testing.T) {
	w := do(newRouter(SecurityHeaders(false)), "GET", "/fail", nil)
	assert.Equal(t, 409, w.Code)
	assert.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
}

// ---------------------------------------------------------------- CORS
func TestCORS_AllowedOrigin(t *testing.T) {
	r := newRouter(CORS([]string{"http://localhost:5173"}))
	w := do(r, "GET", "/ok", map[string]string{"Origin": "http://localhost:5173"})
	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, w.Header().Values("Vary"), "Origin")
}

func TestCORS_PreflightAllowed(t *testing.T) {
	r := newRouter(CORS([]string{"http://localhost:5173"}))
	w := do(r, "OPTIONS", "/ok", map[string]string{
		"Origin":                         "http://localhost:5173",
		"Access-Control-Request-Method":  "POST",
		"Access-Control-Request-Headers": "authorization,content-type",
	})
	assert.Equal(t, 204, w.Code)
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "POST")
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Headers"), "Authorization")
}

func TestCORS_DisallowedOriginGetsNoHeaders(t *testing.T) {
	r := newRouter(CORS([]string{"http://localhost:5173"}))
	w := do(r, "GET", "/ok", map[string]string{"Origin": "http://evil.example"})
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Credentials"))
}

func TestCORS_DisallowedPreflightRejected(t *testing.T) {
	r := newRouter(CORS([]string{"http://localhost:5173"}))
	w := do(r, "OPTIONS", "/ok", map[string]string{"Origin": "http://evil.example"})
	assert.Equal(t, 403, w.Code)
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORS_NoOriginHeaderIsPassedThrough(t *testing.T) {
	r := newRouter(CORS([]string{"http://localhost:5173"}))
	w := do(r, "GET", "/ok", nil)
	assert.Equal(t, 200, w.Code)
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORS_TrailingSlashInConfigIsIgnored(t *testing.T) {
	r := newRouter(CORS([]string{"http://localhost:5173/"}))
	w := do(r, "GET", "/ok", map[string]string{"Origin": "http://localhost:5173"})
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
}

// ---------------------------------------------------------------- recover
func TestRecover_ReturnsCleanJSON500AndLogsStack(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	w := do(newRouter(RequestID(), Recover(log)), "GET", "/boom", nil)
	assert.Equal(t, 500, w.Code)
	assert.Contains(t, w.Body.String(), "INTERNAL_ERROR")
	assert.NotContains(t, w.Body.String(), "kaboom")
	assert.NotContains(t, w.Body.String(), "secret")
	assert.Contains(t, buf.String(), "panic recovered")
	assert.Contains(t, buf.String(), "stack")
}

// ---------------------------------------------------------------- logger
func TestLogger_IncludesRequestIDAndOmitsQueryString(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	r := newRouter(RequestID(), Logger(log))
	do(r, "GET", "/ok?token=SECRET123&password=hunter2", map[string]string{HeaderRequestID: "req-1"})
	out := buf.String()
	require.NotEmpty(t, out)
	assert.Contains(t, out, `"request_id":"req-1"`)
	assert.Contains(t, out, `"path":"/ok"`)
	assert.Contains(t, out, `"status":200`)
	assert.NotContains(t, out, "SECRET123")
	assert.NotContains(t, out, "hunter2")
}

func TestLogger_LevelFollowsStatus(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	r := newRouter(RequestID(), Logger(log))
	do(r, "GET", "/fail", nil)
	assert.Contains(t, buf.String(), `"level":"WARN"`)
}
