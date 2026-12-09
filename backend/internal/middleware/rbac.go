package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/utils"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// RequireRole allows only callers with one of the given roles. Use it after Auth:
// anonymous callers get 401, signed-in callers with another role get 403 (FR-1.5).
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(c *gin.Context) {
		actor, ok := CurrentActor(c)
		if !ok {
			responses.Error(c, utils.Unauthenticated(""))
			return
		}
		if _, ok := allowed[actor.Role]; !ok {
			responses.Error(c, utils.Forbidden(""))
			return
		}
		c.Next()
	}
}
