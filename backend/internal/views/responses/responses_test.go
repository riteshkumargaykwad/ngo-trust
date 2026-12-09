package responses

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/utils"
)

func init() { gin.SetMode(gin.TestMode) }

func run(h gin.HandlerFunc) *httptest.ResponseRecorder {
	r := gin.New()
	r.GET("/t", h)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/t", nil))
	return w
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &m))
	return m
}

func TestOK(t *testing.T) {
	w := run(func(c *gin.Context) { OK(c, gin.H{"hello": "world"}) })
	assert.Equal(t, 200, w.Code)
	body := decode(t, w)
	assert.Equal(t, true, body["success"])
	assert.Equal(t, "world", body["data"].(map[string]any)["hello"])
	assert.NotContains(t, body, "error")
	assert.NotContains(t, body, "meta")
}

func TestCreated(t *testing.T) {
	w := run(func(c *gin.Context) { Created(c, gin.H{"id": 1}) })
	assert.Equal(t, 201, w.Code)
}

func TestNoContent(t *testing.T) {
	w := run(func(c *gin.Context) { NoContent(c) })
	assert.Equal(t, 204, w.Code)
	assert.Empty(t, w.Body.String())
}

func TestListIncludesMeta(t *testing.T) {
	w := run(func(c *gin.Context) { List(c, []int{1, 2}, NewMeta(2, 20, 41)) })
	body := decode(t, w)
	meta := body["meta"].(map[string]any)
	assert.EqualValues(t, 2, meta["page"])
	assert.EqualValues(t, 20, meta["limit"])
	assert.EqualValues(t, 41, meta["total"])
	assert.EqualValues(t, 3, meta["total_pages"])
}

func TestNewMetaTotalPages(t *testing.T) {
	assert.Equal(t, 0, NewMeta(1, 20, 0).TotalPages)
	assert.Equal(t, 1, NewMeta(1, 20, 1).TotalPages)
	assert.Equal(t, 1, NewMeta(1, 20, 20).TotalPages)
	assert.Equal(t, 2, NewMeta(1, 20, 21).TotalPages)
}

func TestErrorUsesAppErrorFields(t *testing.T) {
	w := run(func(c *gin.Context) {
		Error(c, utils.Validation(utils.FieldError{Field: "email", Message: "must be valid"}))
	})
	assert.Equal(t, 422, w.Code)
	body := decode(t, w)
	assert.Equal(t, false, body["success"])
	e := body["error"].(map[string]any)
	assert.Equal(t, "VALIDATION_FAILED", e["code"])
	details := e["details"].([]any)
	assert.Equal(t, "email", details[0].(map[string]any)["field"])
}

func TestErrorHidesInternalCause(t *testing.T) {
	w := run(func(c *gin.Context) { Error(c, errors.New("pq: password authentication failed for user admin")) })
	assert.Equal(t, 500, w.Code)
	assert.NotContains(t, w.Body.String(), "password")
	assert.NotContains(t, w.Body.String(), "admin")
	assert.Equal(t, "INTERNAL_ERROR", decode(t, w)["error"].(map[string]any)["code"])
}
