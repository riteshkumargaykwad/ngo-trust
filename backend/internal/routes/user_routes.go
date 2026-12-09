package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/models"
)

// registerUserRoutes registers the signed-in user's own resources under /me.
func registerUserRoutes(api *gin.RouterGroup, d Dependencies) {
	me := api.Group("/me", middleware.Auth(d.JWT))
	me.GET("", d.User.Me)
	me.PATCH("", d.User.UpdateMe)

	ngoAdmin := me.Group("", middleware.RequireRole(models.RoleNGOAdmin))
	ngoAdmin.GET("/ngo", d.NGO.Mine)
	ngoAdmin.GET("/campaigns", d.Campaign.Mine)
}
