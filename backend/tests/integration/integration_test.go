//go:build integration

// Integration test: real PostgreSQL + real migrations + the full MVC stack.
// Run with:  DATABASE_URL=postgres://... go test -tags integration ./tests/integration/...
package integration

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/controllers"
	"github.com/trust-ngo/backend/internal/database"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/routes"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/migrations"
)

func newStack(t *testing.T) http.Handler {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	cfg := &config.Config{Env: "test", DatabaseURL: url, DBMaxOpenConns: 5, DBMaxIdleConns: 2,
		AllowedOrigins: []string{"http://localhost:5173"}, Version: "it"}

	// Running migrations twice proves they are idempotent ("no change" is not an error).
	require.NoError(t, database.RunMigrations(url, migrations.FS))
	require.NoError(t, database.RunMigrations(url, migrations.FS))

	db, err := database.Connect(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })

	return routes.New(routes.Dependencies{
		Config:   cfg,
		Logger:   slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Health:   controllers.NewHealthController(database.Pinger{DB: db}, cfg.Version),
		Category: controllers.NewCategoryController(services.NewCategoryService(repositories.NewCategoryRepository(db))),
	})
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestHealthzReportsDatabaseOK(t *testing.T) {
	w := get(newStack(t), "/healthz")
	require.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), `"database":"ok"`)
}

func TestCategoriesComeFromTheDatabase(t *testing.T) {
	w := get(newStack(t), "/api/v1/categories")
	require.Equal(t, 200, w.Code)
	var b struct {
		Success bool `json:"success"`
		Data    []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Slug string `json:"slug"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &b))
	assert.True(t, b.Success)
	assert.Len(t, b.Data, 8)
	// ordered by name: Animal Welfare first
	assert.Equal(t, "Animal Welfare", b.Data[0].Name)
	assert.Len(t, b.Data[0].ID, 36)
}
