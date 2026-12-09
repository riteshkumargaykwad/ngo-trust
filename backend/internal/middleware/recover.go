package middleware

import (
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/utils"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// Recover turns a panic into a clean 500 JSON response and logs the stack trace.
func Recover(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("panic recovered",
					"request_id", c.GetString(ContextRequestID),
					"panic", fmt.Sprint(rec),
					"stack", string(debug.Stack()))
				responses.Error(c, utils.Internal(errors.New("panic recovered")))
			}
		}()
		c.Next()
	}
}
