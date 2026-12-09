package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/models"
)

// registerAdminRoutes registers platform admin endpoints. The whole group requires the
// platform_admin role, so a new admin route cannot be left open by accident.
func registerAdminRoutes(api *gin.RouterGroup, d Dependencies) {
	admin := api.Group("/admin", middleware.Auth(d.JWT), middleware.RequireRole(models.RolePlatformAdmin))
	admin.GET("/ngos", d.AdminNGO.List)
	admin.POST("/ngos/:id/approve", d.AdminNGO.Approve)
	admin.POST("/ngos/:id/reject", d.AdminNGO.Reject)
	admin.POST("/categories", d.Category.Create)
}
