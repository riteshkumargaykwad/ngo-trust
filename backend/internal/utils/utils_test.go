package utils

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConstructorsSetStatusAndCode(t *testing.T) {
	cases := []struct {
		name   string
		err    *AppError
		status int
		code   string
	}{
		{"bad request", BadRequest("x"), http.StatusBadRequest, CodeBadRequest},
		{"unauthenticated", Unauthenticated(""), http.StatusUnauthorized, CodeUnauthenticated},
		{"forbidden", Forbidden(""), http.StatusForbidden, CodeForbidden},
		{"not found", NotFound(""), http.StatusNotFound, CodeNotFound},
		{"conflict", Conflict("dup"), http.StatusConflict, CodeConflict},
		{"validation", Validation(FieldError{"email", "required"}), http.StatusUnprocessableEntity, CodeValidation},
		{"unavailable", Unavailable("db down", nil), http.StatusServiceUnavailable, CodeUnavailable},
		{"internal", Internal(errors.New("boom")), http.StatusInternalServerError, CodeInternal},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.status, c.err.Status)
			assert.Equal(t, c.code, c.err.Code)
			assert.NotEmpty(t, c.err.Message)
		})
	}
}

func TestInternalNeverLeaksCauseInMessage(t *testing.T) {
	err := Internal(errors.New("password=secret connection refused"))
	assert.NotContains(t, err.Message, "secret")
	assert.Contains(t, err.Error(), "secret") // still available for logs
}

func TestAsAppError(t *testing.T) {
	assert.Nil(t, AsAppError(nil))

	original := Conflict("already exists")
	wrapped := errors.Join(errors.New("context"), original)
	assert.Same(t, original, AsAppError(wrapped))

	unknown := AsAppError(errors.New("something odd"))
	assert.Equal(t, http.StatusInternalServerError, unknown.Status)
	assert.Equal(t, CodeInternal, unknown.Code)
}

func TestValidationCarriesDetails(t *testing.T) {
	err := Validation(FieldError{"a", "bad"}, FieldError{"b", "worse"})
	assert.Len(t, err.Details, 2)
	assert.Equal(t, "b", err.Details[1].Field)
}

func TestParsePage(t *testing.T) {
	cases := []struct {
		page, limit  string
		wantP, wantL int
	}{
		{"", "", 1, 20},
		{"3", "10", 3, 10},
		{"0", "0", 1, 20},
		{"-2", "-5", 1, 20},
		{"abc", "xyz", 1, 20},
		{"2", "500", 2, 50}, // capped
		{"2", "50", 2, 50},
	}
	for _, c := range cases {
		p := ParsePage(c.page, c.limit)
		assert.Equal(t, c.wantP, p.Page, "page for %q", c.page)
		assert.Equal(t, c.wantL, p.Limit, "limit for %q", c.limit)
	}
}

func TestPageOffset(t *testing.T) {
	assert.Equal(t, 0, Page{Page: 1, Limit: 20}.Offset())
	assert.Equal(t, 40, Page{Page: 3, Limit: 20}.Offset())
}
