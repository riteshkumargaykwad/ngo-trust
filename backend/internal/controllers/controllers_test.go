package controllers

import (
	"context"
	"encoding/json"
	"errors"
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
)

func init() { gin.SetMode(gin.TestMode) }

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

type fakeCategoryService struct {
	cats []models.Category
	err  error
}

func (f fakeCategoryService) List(context.Context) ([]models.Category, error) { return f.cats, f.err }

func (f fakeCategoryService) Create(context.Context, models.Actor, string) (*models.Category, error) {
	return nil, f.err
}

func serve(h gin.HandlerFunc) *httptest.ResponseRecorder {
	r := gin.New()
	r.GET("/t", h)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/t", nil))
	return w
}

func TestHealthz_OK(t *testing.T) {
	h := NewHealthController(fakePinger{}, "1.2.3")
	h.now = func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
	w := serve(h.Healthz)
	assert.Equal(t, 200, w.Code)
	var b map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &b))
	assert.Equal(t, "ok", b["status"])
	assert.Equal(t, "ok", b["database"])
	assert.Equal(t, "1.2.3", b["version"])
	assert.Equal(t, "2026-01-02T03:04:05Z", b["time"])
}

func TestHealthz_DatabaseDown(t *testing.T) {
	w := serve(NewHealthController(fakePinger{err: errors.New("dial tcp: connection refused host=secret-db")}, "x").Healthz)
	assert.Equal(t, 503, w.Code)
	var b map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &b))
	assert.Equal(t, "degraded", b["status"])
	assert.Equal(t, "down", b["database"])
	assert.NotContains(t, w.Body.String(), "secret-db") // no internals leaked
}

func TestCategoryList_ReturnsViews(t *testing.T) {
	id := uuid.New()
	svc := fakeCategoryService{cats: []models.Category{{ID: id, Name: "Eye-care", Slug: "eye-care"}}}
	w := serve(NewCategoryController(svc).List)
	assert.Equal(t, 200, w.Code)
	var b struct {
		Success bool `json:"success"`
		Data    []struct {
			ID, Name, Slug string
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &b))
	assert.True(t, b.Success)
	require.Len(t, b.Data, 1)
	assert.Equal(t, id.String(), b.Data[0].ID)
	assert.Equal(t, "eye-care", b.Data[0].Slug)
}

func TestCategoryList_EmptyIsArrayNotNull(t *testing.T) {
	w := serve(NewCategoryController(fakeCategoryService{}).List)
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), `"data":[]`)
}

func TestCategoryList_ServiceErrorBecomesEnvelope(t *testing.T) {
	w := serve(NewCategoryController(fakeCategoryService{err: utils.Internal(errors.New("db exploded"))}).List)
	assert.Equal(t, 500, w.Code)
	assert.Contains(t, w.Body.String(), `"success":false`)
	assert.NotContains(t, w.Body.String(), "exploded")
}
