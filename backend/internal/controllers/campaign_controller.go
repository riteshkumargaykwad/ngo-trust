package controllers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/requests"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/views/presenters"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// CampaignController serves campaigns (M3).
type CampaignController struct {
	svc      *services.CampaignService
	maxBytes int64
	now      func() time.Time
}

func NewCampaignController(svc *services.CampaignService, maxBytes int64) *CampaignController {
	return &CampaignController{svc: svc, maxBytes: maxBytes, now: time.Now}
}

// List handles GET /campaigns (public search, filter, sort, pagination).
func (ctl *CampaignController) List(c *gin.Context) {
	q := requests.CampaignListQuery(c)
	page, err := ctl.svc.List(c.Request.Context(), q)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.List(c, presenters.Campaigns(page.Items, ctl.now()), responses.NewMeta(q.Page.Page, q.Page.Limit, page.Total))
}

// Mine handles GET /me/campaigns (every campaign of the NGO, drafts included).
func (ctl *CampaignController) Mine(c *gin.Context) {
	p := requests.PageFromQuery(c)
	page, err := ctl.svc.ListMine(c.Request.Context(), middleware.MustActor(c), p)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.List(c, presenters.Campaigns(page.Items, ctl.now()), responses.NewMeta(p.Page, p.Limit, page.Total))
}

// Get handles GET /campaigns/:id.
func (ctl *CampaignController) Get(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	camp, err := ctl.svc.Get(c.Request.Context(), middleware.ActorPtr(c), id)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Campaign(camp, ctl.now(), true))
}

// Create handles POST /campaigns.
func (ctl *CampaignController) Create(c *gin.Context) {
	var req requests.CampaignRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	camp, err := ctl.svc.Create(c.Request.Context(), middleware.MustActor(c), req.ToInput())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.Created(c, presenters.Campaign(camp, ctl.now(), true))
}

// Update handles PATCH /campaigns/:id.
func (ctl *CampaignController) Update(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	var req requests.CampaignRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	camp, err := ctl.svc.Update(c.Request.Context(), middleware.MustActor(c), id, req.ToInput())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Campaign(camp, ctl.now(), true))
}

// Publish handles POST /campaigns/:id/publish.
func (ctl *CampaignController) Publish(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	camp, err := ctl.svc.Publish(c.Request.Context(), middleware.MustActor(c), id)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Campaign(camp, ctl.now(), true))
}

// UploadCover handles POST /campaigns/:id/cover (multipart: file).
func (ctl *CampaignController) UploadCover(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	data, _, err := readUpload(c, ctl.maxBytes)
	if err != nil {
		responses.Error(c, err)
		return
	}
	camp, err := ctl.svc.UploadCover(c.Request.Context(), middleware.MustActor(c), id, data)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Campaign(camp, ctl.now(), true))
}
