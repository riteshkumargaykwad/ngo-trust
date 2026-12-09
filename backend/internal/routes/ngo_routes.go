package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/models"
)

// registerNGORoutes registers NGO registration and documents (M2).
func registerNGORoutes(api *gin.RouterGroup, d Dependencies) {
	auth := middleware.Auth(d.JWT)
	ngoAdmin := middleware.RequireRole(models.RoleNGOAdmin)

	api.POST("/ngos", auth, ngoAdmin, d.NGO.Create)
	api.GET("/ngos/:id", middleware.OptionalAuth(d.JWT), d.NGO.Get) // public for verified NGOs
	api.PATCH("/ngos/:id", auth, ngoAdmin, d.NGO.Update)
	api.POST("/ngos/:id/documents", auth, ngoAdmin, d.NGO.UploadDocument)

	// Documents are private: the owner and platform admins only (checked again in the service).
	api.GET("/documents/:id/file", auth, middleware.RequireRole(models.RoleNGOAdmin, models.RolePlatformAdmin), d.NGO.DownloadDocument)
}
