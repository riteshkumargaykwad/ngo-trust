//go:build integration

// HTTP-level tests: the real router, real middleware, real services, real PostgreSQL.
// Run with:  DATABASE_URL=postgres://... go test -tags integration ./tests/integration/...
package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/app"
	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/testutil"
)

type client struct {
	t   *testing.T
	app *app.App
}

func newClient(t *testing.T, mutate ...func(*config.Config)) *client {
	t.Helper()
	return &client{t: t, app: testutil.NewApp(t, mutate...)}
}

type resp struct {
	t      *testing.T
	Code   int
	Body   []byte
	Header http.Header
}

func (c *client) send(req *http.Request) *resp {
	c.t.Helper()
	if req.RemoteAddr == "" || req.RemoteAddr == "192.0.2.1:1234" {
		req.RemoteAddr = "203.0.113.10:4000"
	}
	w := httptest.NewRecorder()
	c.app.Router.ServeHTTP(w, req)
	b, _ := io.ReadAll(w.Result().Body)
	return &resp{t: c.t, Code: w.Code, Body: b, Header: w.Result().Header}
}

// do sends a JSON request. body may be nil, a struct, a map or a raw string.
func (c *client) do(method, path string, body any, token string) *resp {
	c.t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		require.NoError(c.t, err)
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return c.send(req)
}

// upload sends a multipart form with one file part named "file".
func (c *client) upload(path, token string, fields map[string]string, filename string, content []byte) *resp {
	c.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		require.NoError(c.t, w.WriteField(k, v))
	}
	if filename != "" {
		part, err := w.CreateFormFile("file", filename)
		require.NoError(c.t, err)
		_, err = part.Write(content)
		require.NoError(c.t, err)
	}
	require.NoError(c.t, w.Close())
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return c.send(req)
}

func (r *resp) JSON() map[string]any {
	r.t.Helper()
	var m map[string]any
	require.NoError(r.t, json.Unmarshal(r.Body, &m), "body: %s", r.Body)
	return m
}

// Get reads a dotted path such as "data.user.id" or "data.0.ngo.name" from the JSON body.
func (r *resp) Get(path string) any {
	r.t.Helper()
	var cur any = r.JSON()
	for _, part := range strings.Split(path, ".") {
		switch node := cur.(type) {
		case map[string]any:
			cur = node[part]
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(node) {
				return nil
			}
			cur = node[i]
		default:
			return nil
		}
	}
	return cur
}

func (r *resp) Str(path string) string { s, _ := r.Get(path).(string); return s }

func (r *resp) Code2() string { return r.Str("error.code") }

// Fields returns the field names of a validation error.
func (r *resp) Fields() []string {
	var out []string
	if details, ok := r.Get("error.details").([]any); ok {
		for _, d := range details {
			if m, ok := d.(map[string]any); ok {
				out = append(out, m["field"].(string))
			}
		}
	}
	return out
}

func (r *resp) Len(path string) int {
	l, _ := r.Get(path).([]any)
	return len(l)
}
