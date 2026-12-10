package controllers

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/providers/payment"
	"github.com/trust-ngo/backend/internal/requests"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/utils"
	"github.com/trust-ngo/backend/internal/views/presenters"
	"github.com/trust-ngo/backend/internal/views/responses"
)

const maxWebhookBody = 1 << 20

// PaymentController serves the payment endpoints: verify, webhook and the mock checkout.
type PaymentController struct {
	donations *services.DonationService
}

func NewPaymentController(donations *services.DonationService) *PaymentController {
	return &PaymentController{donations: donations}
}

// MockEnabled reports whether the built-in test checkout is available.
func (ctl *PaymentController) MockEnabled() bool {
	if ctl == nil || ctl.donations == nil {
		return false
	}
	_, ok := ctl.donations.Provider().(payment.Simulator)
	return ok
}

// Verify handles POST /payments/verify.
func (ctl *PaymentController) Verify(c *gin.Context) {
	var req requests.VerifyPaymentRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	res, err := ctl.donations.Verify(c.Request.Context(), middleware.MustActor(c), req.ToInput())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Donation(res))
}

// Webhook handles POST /payments/webhook. The signature covers the exact bytes of the body, so
// it is read raw (no JSON binding) before anything is parsed.
func (ctl *PaymentController) Webhook(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBody)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			responses.Error(c, utils.PayloadTooLarge("That request is too large."))
			return
		}
		responses.Error(c, utils.BadRequest("The request body could not be read."))
		return
	}
	sig := c.GetHeader("X-Razorpay-Signature")
	if sig == "" {
		sig = c.GetHeader("X-Webhook-Signature")
	}
	if err := ctl.donations.HandleWebhook(c.Request.Context(), body, sig); err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, gin.H{"received": true})
}

// MockPay handles POST /payments/mock/pay (only routed for the mock gateway).
func (ctl *PaymentController) MockPay(c *gin.Context) {
	var req requests.MockPayRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	id, err := parseUUIDField("donation_id", req.DonationID)
	if err != nil {
		responses.Error(c, err)
		return
	}
	res, err := ctl.donations.MockPay(c.Request.Context(), middleware.MustActor(c), id, req.Outcome)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, gin.H{"outcome": res.Outcome, "payment_id": res.PaymentID, "signature": res.Signature})
}
