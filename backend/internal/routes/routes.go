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
// Each phase adds fields here (auth, ngo, campaign, donation, ...).
type Dependencies struct {
	Config   *config.Config
	Logger   *slog.Logger
	Health   *controllers.HealthController
	Category *controllers.CategoryController
}

// New builds the Gin engine: global middleware, health check and the /api/v1 group.
func New(d Dependencies) *gin.Engine {
	if d.Config.Env != "development" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(
		middleware.RequestID(),
		middleware.Logger(d.Logger),
		middleware.Recover(d.Logger),
		middleware.SecurityHeaders(d.Config.IsProduction()),
		middleware.CORS(d.Config.AllowedOrigins),
	)

	r.GET("/healthz", d.Health.Healthz)

	api := r.Group("/api/v1")
	registerCampaignRoutes(api, d)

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
