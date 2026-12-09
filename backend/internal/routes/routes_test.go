package routes

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/controllers"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/utils"
)

type okPinger struct{ err error }

func (p okPinger) Ping(context.Context) error { return p.err }

type catSvc struct{ cats []models.Category }

func (c catSvc) List(context.Context) ([]models.Category, error) { return c.cats, nil }

func (c catSvc) Create(context.Context, models.Actor, string) (*models.Category, error) {
	return nil, nil
}

func newTestRouter(pingErr error) http.Handler {
	cfg := &config.Config{Env: "test", AllowedOrigins: []string{"http://localhost:5173"}, AuthRateLimitPerMin: 0}
	return New(Dependencies{
		Config:   cfg,
		JWT:      utils.NewJWT("0123456789abcdef0123456789abcdef", time.Minute),
		Logger:   slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Health:   controllers.NewHealthController(okPinger{err: pingErr}, "test"),
		Category: controllers.NewCategoryController(catSvc{cats: []models.Category{{ID: uuid.New(), Name: "Education", Slug: "education"}}}),
	})
}

func call(h http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestRouter_Healthz(t *testing.T) {
	w := call(newTestRouter(nil), "GET", "/healthz", nil)
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), `"database":"ok"`)
}

func TestRouter_HealthzReports503WhenDBDown(t *testing.T) {
	w := call(newTestRouter(errors.New("down")), "GET", "/healthz", nil)
	assert.Equal(t, 503, w.Code)
	assert.Contains(t, w.Body.String(), `"database":"down"`)
}

func TestRouter_Categories(t *testing.T) {
	w := call(newTestRouter(nil), "GET", "/api/v1/categories", nil)
	require.Equal(t, 200, w.Code)
	var b struct {
		Success bool             `json:"success"`
		Data    []map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &b))
	assert.True(t, b.Success)
	assert.Equal(t, "education", b.Data[0]["slug"])
}

func TestRouter_UnknownRouteIsJSON404(t *testing.T) {
	w := call(newTestRouter(nil), "GET", "/api/v1/nope", nil)
	assert.Equal(t, 404, w.Code)
	assert.Contains(t, w.Body.String(), `"code":"NOT_FOUND"`)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

func TestRouter_WrongMethodIs405(t *testing.T) {
	w := call(newTestRouter(nil), "DELETE", "/api/v1/categories", nil)
	assert.Equal(t, 405, w.Code)
}

func TestRouter_CarriesRequestIDAndSecurityHeaders(t *testing.T) {
	w := call(newTestRouter(nil), "GET", "/api/v1/categories", nil)
	assert.NotEmpty(t, w.Header().Get("X-Request-ID"))
	assert.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
}

func TestRouter_CORSPreflightFromFrontendOrigin(t *testing.T) {
	w := call(newTestRouter(nil), "OPTIONS", "/api/v1/categories", map[string]string{
		"Origin":                        "http://localhost:5173",
		"Access-Control-Request-Method": "GET",
	})
	assert.Equal(t, 204, w.Code)
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
}

func TestRouter_CORSBlocksUnknownOrigin(t *testing.T) {
	w := call(newTestRouter(nil), "GET", "/api/v1/categories", map[string]string{"Origin": "http://evil.example"})
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
}
