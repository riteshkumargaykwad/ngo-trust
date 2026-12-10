package controllers

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/requests"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/views/pdf"
	"github.com/trust-ngo/backend/internal/views/presenters"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// DonationController serves donations and monthly gifts (M4).
type DonationController struct {
	donations   *services.DonationService
	subs        *services.SubscriptionService
	frontendURL string
}

func NewDonationController(donations *services.DonationService, subs *services.SubscriptionService, frontendURL string) *DonationController {
	return &DonationController{donations: donations, subs: subs, frontendURL: frontendURL}
}

// Donate handles POST /campaigns/:id/donate.
func (ctl *DonationController) Donate(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	var req requests.DonateRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	res, err := ctl.donations.Donate(c.Request.Context(), middleware.MustActor(c), id, req.ToInput())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.Created(c, presenters.Donation(res))
}

// Get handles GET /donations/:id (also used to resume an unpaid donation).
func (ctl *DonationController) Get(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	res, err := ctl.donations.Get(c.Request.Context(), middleware.MustActor(c), id)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Donation(res))
}

// Mine handles GET /me/donations.
func (ctl *DonationController) Mine(c *gin.Context) {
	p := requests.PageFromQuery(c)
	page, err := ctl.donations.ListMine(c.Request.Context(), middleware.MustActor(c), p)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.List(c, presenters.Donations(page.Items), responses.NewMeta(p.Page, p.Limit, page.Total))
}

// Receipt handles GET /donations/:id/receipt (PDF download).
func (ctl *DonationController) Receipt(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	d, err := ctl.donations.ForReceipt(c.Request.Context(), middleware.MustActor(c), id)
	if err != nil {
		responses.Error(c, err)
		return
	}
	data := pdf.ReceiptData{ReceiptNo: *d.ReceiptNo, Amount: d.Amount, Status: d.Status,
		PaymentID: valueOr(d.GatewayPaymentID), VerifyURL: ctl.frontendURL + "/donations/" + d.ID.String()}
	if d.PaidAt != nil {
		data.PaidAt = *d.PaidAt
	}
	if d.Donor != nil {
		data.DonorName = d.Donor.Name
	}
	if d.Campaign != nil {
		data.CampaignTitle = d.Campaign.Title
		if d.Campaign.NGO != nil {
			data.NGOName = d.Campaign.NGO.Name
		}
	}
	b, err := pdf.Receipt(data)
	if err != nil {
		responses.Error(c, err)
		return
	}
	disp := "attachment"
	if c.Query("inline") == "1" {
		disp = "inline"
	}
	c.Header("Content-Disposition", fmt.Sprintf(`%s; filename="receipt-%s.pdf"`, disp, *d.ReceiptNo))
	c.Header("Content-Length", strconv.Itoa(len(b)))
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Frame-Options", "SAMEORIGIN")
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src 'self' data: blob:; object-src 'self' blob:; frame-ancestors 'self'")
	c.Data(200, "application/pdf", b)
}

// Refund handles POST /admin/donations/:id/refund.
func (ctl *DonationController) Refund(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	var req requests.RefundRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	res, err := ctl.donations.Refund(c.Request.Context(), middleware.MustActor(c), id, req.Reason)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Donation(res))
}

// Subscribe handles POST /subscriptions.
func (ctl *DonationController) Subscribe(c *gin.Context) {
	var req requests.SubscribeRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	campaignID, err := parseUUIDField("campaign_id", req.CampaignID)
	if err != nil {
		responses.Error(c, err)
		return
	}
	res, err := ctl.subs.Subscribe(c.Request.Context(), middleware.MustActor(c), campaignID, req.ToInput())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.Created(c, presenters.Subscribed(res))
}

// Subscriptions handles GET /subscriptions.
func (ctl *DonationController) Subscriptions(c *gin.Context) {
	items, err := ctl.subs.ListMine(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Subscriptions(items))
}

// CancelSubscription handles POST /subscriptions/:id/cancel.
func (ctl *DonationController) CancelSubscription(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	s, err := ctl.subs.Cancel(c.Request.Context(), middleware.MustActor(c), id)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Subscription(s))
}

func valueOr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
