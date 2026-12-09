package controllers

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/requests"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/views/presenters"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// NGOController serves NGO registration and documents (M2).
type NGOController struct {
	svc      *services.NGOService
	maxBytes int64
}

func NewNGOController(svc *services.NGOService, maxBytes int64) *NGOController {
	return &NGOController{svc: svc, maxBytes: maxBytes}
}

// Create handles POST /ngos.
func (ctl *NGOController) Create(c *gin.Context) {
	var req requests.NGORequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	n, err := ctl.svc.Create(c.Request.Context(), middleware.MustActor(c), req.ToInput())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.Created(c, presenters.NGO(n, true))
}

// Mine handles GET /me/ngo.
func (ctl *NGOController) Mine(c *gin.Context) {
	n, err := ctl.svc.GetMine(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.NGO(n, true))
}

// Get handles GET /ngos/:id (public for verified NGOs).
func (ctl *NGOController) Get(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	n, private, err := ctl.svc.Get(c.Request.Context(), middleware.ActorPtr(c), id)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.NGO(n, private))
}

// Update handles PATCH /ngos/:id.
func (ctl *NGOController) Update(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	var req requests.NGORequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	n, err := ctl.svc.Update(c.Request.Context(), middleware.MustActor(c), id, req.ToInput())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.NGO(n, true))
}

// UploadDocument handles POST /ngos/:id/documents (multipart: doc_type, file).
func (ctl *NGOController) UploadDocument(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	data, name, err := readUpload(c, ctl.maxBytes)
	if err != nil {
		responses.Error(c, err)
		return
	}
	doc, err := ctl.svc.AddDocument(c.Request.Context(), middleware.MustActor(c), id, c.PostForm("doc_type"), name, data)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.Created(c, presenters.Document(doc))
}

// DownloadDocument handles GET /documents/:id/file (owner and admins only).
func (ctl *NGOController) DownloadDocument(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	doc, opened, err := ctl.svc.OpenDocument(c.Request.Context(), middleware.MustActor(c), id)
	if err != nil {
		responses.Error(c, err)
		return
	}
	if opened.RedirectURL != "" {
		c.Redirect(http.StatusFound, opened.RedirectURL)
		return
	}
	defer opened.Reader.Close()
	c.Header("Content-Disposition", `inline; filename="`+safeFilename(doc.FileName)+`"`)
	c.Header("Content-Length", strconv.FormatInt(doc.SizeBytes, 10))
	c.Header("Cache-Control", "private, no-store")
	c.Status(http.StatusOK)
	c.Header("Content-Type", doc.Mime)
	_, _ = io.Copy(c.Writer, opened.Reader)
}

// safeFilename keeps a download name free of quotes, slashes and control characters.
func safeFilename(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r < 32 || r == '"' || r == '\\' || r == '/' || r == 127 {
			r = '_'
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return "document"
	}
	return string(out)
}
