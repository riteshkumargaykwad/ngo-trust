package controllers

import (
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// FileController serves public files. Only campaign cover images are public; everything else
// (NGO documents, evidence) goes through authenticated endpoints.
type FileController struct{ files *services.FileService }

func NewFileController(files *services.FileService) *FileController {
	return &FileController{files: files}
}

var coverTypes = map[string]string{".png": "image/png", ".jpg": "image/jpeg"}

// Serve handles GET /files/*key for keys under covers/.
func (ctl *FileController) Serve(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("key"), "/")
	ctype, ok := coverTypes[strings.ToLower(path.Ext(key))]
	if !strings.HasPrefix(key, "covers/") || !ok {
		c.AbortWithStatusJSON(http.StatusNotFound, responses.Envelope{Error: &responses.ErrorBody{Code: "NOT_FOUND", Message: "That file does not exist."}})
		return
	}
	opened, err := ctl.files.Open(c.Request.Context(), key)
	if err != nil {
		responses.Error(c, err)
		return
	}
	if opened.RedirectURL != "" {
		c.Redirect(http.StatusFound, opened.RedirectURL)
		return
	}
	defer opened.Reader.Close()
	c.Header("Cache-Control", "public, max-age=3600")
	c.Header("Content-Type", ctype)
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, opened.Reader)
}
