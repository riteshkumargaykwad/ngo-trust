package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/models"
)

// registerCampaignRoutes registers the campaign module (M3).
func registerCampaignRoutes(api *gin.RouterGroup, d Dependencies) {
	auth := middleware.Auth(d.JWT)
	ngoAdmin := middleware.RequireRole(models.RoleNGOAdmin)

	// public
	api.GET("/categories", d.Category.List)
	api.GET("/campaigns", d.Campaign.List)
	api.GET("/campaigns/:id", middleware.OptionalAuth(d.JWT), d.Campaign.Get) // drafts only for the owner and admins
	api.GET("/files/*key", d.File.Serve)                                      // campaign cover images only

	// NGO admins manage their own campaigns
	api.POST("/campaigns", auth, ngoAdmin, d.Campaign.Create)
	api.PATCH("/campaigns/:id", auth, ngoAdmin, d.Campaign.Update)
	api.POST("/campaigns/:id/publish", auth, ngoAdmin, d.Campaign.Publish)
	api.POST("/campaigns/:id/cover", auth, ngoAdmin, d.Campaign.UploadCover)
}
