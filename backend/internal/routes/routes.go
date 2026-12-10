package routes

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/controllers"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/utils"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// Dependencies are the already-built controllers the router wires up.
// Each phase adds fields here.
type Dependencies struct {
	Config    *config.Config
	Logger    *slog.Logger
	JWT       *utils.JWT
	Health    *controllers.HealthController
	Auth      *controllers.AuthController
	User      *controllers.UserController
	NGO       *controllers.NGOController
	AdminNGO  *controllers.AdminNGOController
	Category  *controllers.CategoryController
	Campaign  *controllers.CampaignController
	File      *controllers.FileController
	Donation  *controllers.DonationController
	Payment   *controllers.PaymentController
	Dashboard *controllers.DashboardController
}

// New builds the Gin engine: global middleware, health check and the /api/v1 group.
// Every route declares its access rule here, next to its path: public, Auth, or Auth + RequireRole.
func New(d Dependencies) *gin.Engine {
	if d.Config.Env != "development" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.HandleMethodNotAllowed = true
	// Only trust X-Forwarded-For from proxies we were told about (rate limiting and audit use the IP).
	_ = r.SetTrustedProxies(d.Config.TrustedProxies)
	r.Use(
		middleware.RequestID(),
		middleware.ClientIP(),
		middleware.Logger(d.Logger),
		middleware.Recover(d.Logger),
		middleware.SecurityHeaders(d.Config.IsProduction()),
		middleware.CORS(d.Config.AllowedOrigins),
	)

	r.GET("/healthz", d.Health.Healthz)

	api := r.Group("/api/v1")
	registerAuthRoutes(api, d)
	registerUserRoutes(api, d)
	registerNGORoutes(api, d)
	registerCampaignRoutes(api, d)
	registerDonationRoutes(api, d)
	registerDashboardRoutes(api, d)
	registerAdminRoutes(api, d)

	r.NoRoute(func(c *gin.Context) {
		responses.Error(c, utils.NotFound("That page or endpoint does not exist."))
	})
	r.NoMethod(func(c *gin.Context) {
		c.Header("Allow", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		c.AbortWithStatusJSON(http.StatusMethodNotAllowed, responses.Envelope{
			Error: &responses.ErrorBody{Code: utils.CodeBadRequest, Message: "That method is not allowed here."},
		})
	})
	return r
}
