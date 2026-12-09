package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Pinger reports whether a dependency (the database) is reachable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthController serves GET /healthz.
type HealthController struct {
	db      Pinger
	version string
	now     func() time.Time
}

func NewHealthController(db Pinger, version string) *HealthController {
	return &HealthController{db: db, version: version, now: time.Now}
}

// healthBody is intentionally outside the normal envelope: monitors and Docker
// health checks only need a flat, stable document.
type healthBody struct {
	Status   string `json:"status"`   // ok | degraded
	Database string `json:"database"` // ok | down
	Version  string `json:"version"`
	Time     string `json:"time"`
}

// Healthz answers 200 when the database responds within 2 seconds, otherwise 503.
func (h *HealthController) Healthz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	body := healthBody{Status: "ok", Database: "ok", Version: h.version, Time: h.now().UTC().Format(time.RFC3339)}
	code := http.StatusOK
	if err := h.db.Ping(ctx); err != nil {
		_ = c.Error(err) // logged by the logger middleware, not shown to the client
		body.Status, body.Database = "degraded", "down"
		code = http.StatusServiceUnavailable
	}
	c.JSON(code, body)
}
