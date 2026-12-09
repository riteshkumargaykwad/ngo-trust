package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/utils"
)

// ClientIP stores the caller's IP in the request context so services can write it into the
// audit log without depending on HTTP types.
func ClientIP() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(utils.WithClientIP(c.Request.Context(), c.ClientIP()))
		c.Next()
	}
}
