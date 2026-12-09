package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/utils"
	"github.com/trust-ngo/backend/internal/views/responses"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter *rate.Limiter
	seen    time.Time
}

// RateLimit allows each client IP at most perMinute requests per minute (token bucket with a
// burst of perMinute). Used on /auth/* against password guessing (NFR-S3). perMinute <= 0 disables it.
func RateLimit(perMinute int) gin.HandlerFunc {
	if perMinute <= 0 {
		return func(c *gin.Context) { c.Next() }
	}
	var (
		mu       sync.Mutex
		visitors = map[string]*visitor{}
		lastGC   = time.Now()
	)
	limit := rate.Limit(float64(perMinute) / 60.0)
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		if now.Sub(lastGC) > 5*time.Minute { // forget clients we have not seen for a while
			for k, v := range visitors {
				if now.Sub(v.seen) > 10*time.Minute {
					delete(visitors, k)
				}
			}
			lastGC = now
		}
		v, ok := visitors[ip]
		if !ok {
			v = &visitor{limiter: rate.NewLimiter(limit, perMinute)}
			visitors[ip] = v
		}
		v.seen = now
		allowed := v.limiter.AllowN(now, 1)
		mu.Unlock()

		if !allowed {
			c.Header("Retry-After", "60")
			responses.Error(c, utils.RateLimited("Too many requests. Please wait a minute and try again."))
			return
		}
		c.Next()
	}
}
