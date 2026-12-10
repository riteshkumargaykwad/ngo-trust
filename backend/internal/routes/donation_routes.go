package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/models"
)

// registerDonationRoutes registers donations, payments and monthly gifts (M4).
func registerDonationRoutes(api *gin.RouterGroup, d Dependencies) {
	auth := middleware.Auth(d.JWT)
	donor := middleware.RequireRole(models.RoleDonor)
	donorOrAdmin := middleware.RequireRole(models.RoleDonor, models.RolePlatformAdmin)
	admin := middleware.RequireRole(models.RolePlatformAdmin)

	// donors
	api.POST("/campaigns/:id/donate", auth, donor, d.Donation.Donate)
	api.POST("/payments/verify", auth, donor, d.Payment.Verify)
	api.GET("/me/donations", auth, donor, d.Donation.Mine)
	api.POST("/subscriptions", auth, donor, d.Donation.Subscribe)
	api.GET("/subscriptions", auth, donor, d.Donation.Subscriptions)
	api.POST("/subscriptions/:id/cancel", auth, donor, d.Donation.CancelSubscription)

	// the donor, or a platform admin (the service hides other people's donations as 404)
	api.GET("/donations/:id", auth, donorOrAdmin, d.Donation.Get)
	api.GET("/donations/:id/receipt", auth, donorOrAdmin, d.Donation.Receipt)

	// platform admin
	api.POST("/admin/donations/:id/refund", auth, admin, d.Donation.Refund)

	// the payment gateway calls this; the HMAC signature is the authentication
	api.POST("/payments/webhook", d.Payment.Webhook)

	// test checkout of the mock gateway: not routed at all when a real gateway is configured
	if d.Payment.MockEnabled() {
		api.POST("/payments/mock/pay", auth, donor, d.Payment.MockPay)
	}
}
