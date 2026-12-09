package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
)

// registerAuthRoutes registers /auth/* (M1). All of them are rate limited per IP (NFR-S3).
func registerAuthRoutes(api *gin.RouterGroup, d Dependencies) {
	auth := api.Group("/auth", middleware.RateLimit(d.Config.AuthRateLimitPerMin))
	auth.POST("/register", d.Auth.Register)
	auth.POST("/login", d.Auth.Login)
	auth.POST("/refresh", d.Auth.Refresh)
	auth.POST("/forgot-password", d.Auth.ForgotPassword)
	auth.POST("/reset-password", d.Auth.ResetPassword)
	auth.POST("/logout", middleware.Auth(d.JWT), d.Auth.Logout)
}
