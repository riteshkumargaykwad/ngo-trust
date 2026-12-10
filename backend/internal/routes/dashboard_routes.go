package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/models"
)

// registerDashboardRoutes registers the three dashboards and the admin lists.
func registerDashboardRoutes(api *gin.RouterGroup, d Dependencies) {
	auth := middleware.Auth(d.JWT)
	api.GET("/stats", d.Dashboard.Public) // public: home page numbers
	api.GET("/me/dashboard", auth, middleware.RequireRole(models.RoleDonor), d.Dashboard.Donor)
	api.GET("/me/ngo/dashboard", auth, middleware.RequireRole(models.RoleNGOAdmin), d.Dashboard.NGO)

	admin := api.Group("/admin", auth, middleware.RequireRole(models.RolePlatformAdmin))
	admin.GET("/dashboard", d.Dashboard.Admin)
	admin.GET("/donations", d.Dashboard.AdminDonations)
	admin.GET("/campaigns", d.Dashboard.AdminCampaigns)
}
