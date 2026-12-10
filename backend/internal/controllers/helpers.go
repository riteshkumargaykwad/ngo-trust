package controllers

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/utils"
)

const maxJSONBody = 1 << 20 // 1 MB

// validator is implemented by request DTOs that check themselves.
type validator interface{ Validate() error }

// bindJSON reads a small JSON body into dst and, if dst can validate itself, validates it.
func bindJSON(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBody)
	if err := c.ShouldBindJSON(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return utils.PayloadTooLarge("That request is too large.")
		}
		if errors.Is(err, io.EOF) {
			return utils.BadRequest("The request body is empty.")
		}
		return utils.BadRequest("The request body must be valid JSON.")
	}
	if v, ok := dst.(validator); ok {
		return v.Validate()
	}
	return nil
}

// uuidParam reads a UUID path parameter. A malformed id is a plain 404 (it cannot exist).
func uuidParam(c *gin.Context, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		return uuid.Nil, utils.NotFound("")
	}
	return id, nil
}

// parseUUIDField reads a UUID from a JSON body field; a bad value is a field validation error.
func parseUUIDField(field, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(value))
	if err != nil {
		if strings.TrimSpace(value) == "" {
			return uuid.Nil, utils.FieldValidation(field, "is required")
		}
		return uuid.Nil, utils.FieldValidation(field, "is invalid")
	}
	return id, nil
}

// readUpload reads the "file" part of a multipart form, refusing anything over the limit.
// The body is capped before parsing, so an oversized upload is never held in memory.
func readUpload(c *gin.Context, max int64) ([]byte, string, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max+(1<<20)) // room for form fields
	fh, err := c.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return nil, "", utils.PayloadTooLarge("That file is larger than 10 MB. Please choose a smaller file.")
		}
		return nil, "", utils.FieldValidation("file", "is required")
	}
	if fh.Size > max {
		return nil, "", utils.PayloadTooLarge("That file is larger than 10 MB. Please choose a smaller file.")
	}
	f, err := fh.Open()
	if err != nil {
		return nil, "", utils.Internal(err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, "", utils.Internal(err)
	}
	return data, fh.Filename, nil
}
