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

// DashboardController serves the donor, NGO and platform-admin dashboards and the admin lists.
type DashboardController struct {
	svc       *services.DashboardService
	campaigns *services.CampaignService
}

func NewDashboardController(svc *services.DashboardService, campaigns *services.CampaignService) *DashboardController {
	return &DashboardController{svc: svc, campaigns: campaigns}
}

// Donor handles GET /me/dashboard.
func (ctl *DashboardController) Donor(c *gin.Context) {
	d, err := ctl.svc.Donor(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.DonorDashboard(d))
}

// NGO handles GET /me/ngo/dashboard.
func (ctl *DashboardController) NGO(c *gin.Context) {
	d, err := ctl.svc.NGO(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.NGODashboard(d))
}

// Admin handles GET /admin/dashboard.
func (ctl *DashboardController) Admin(c *gin.Context) {
	d, err := ctl.svc.Admin(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.AdminDashboard(d))
}

// AdminDonations handles GET /admin/donations?status=&page=&limit=.
func (ctl *DashboardController) AdminDonations(c *gin.Context) {
	p := requests.PageFromQuery(c)
	page, err := ctl.svc.AdminDonations(c.Request.Context(), middleware.MustActor(c), c.Query("status"), p)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.List(c, presenters.AdminDonations(page.Items), responses.NewMeta(p.Page, p.Limit, page.Total))
}

// AdminCampaigns handles GET /admin/campaigns?status=&q=&category=&page=&limit= (drafts included).
func (ctl *DashboardController) AdminCampaigns(c *gin.Context) {
	q := requests.CampaignListQuery(c)
	page, err := ctl.campaigns.AdminList(c.Request.Context(), middleware.MustActor(c), q)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.List(c, presenters.Campaigns(page.Items, time.Now()), responses.NewMeta(q.Page.Page, q.Page.Limit, page.Total))
}

// Public handles GET /stats (no sign-in needed).
func (ctl *DashboardController) Public(c *gin.Context) {
	s, err := ctl.svc.Public(c.Request.Context())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.PublicStats(s))
}
