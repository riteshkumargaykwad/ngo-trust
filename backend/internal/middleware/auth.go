package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/utils"
	"github.com/trust-ngo/backend/internal/views/responses"
)

const contextActor = "actor"

// bearerToken extracts the token from "Authorization: Bearer <token>".
func bearerToken(c *gin.Context) (string, bool) {
	h := c.GetHeader("Authorization")
	if len(h) < 8 || !strings.EqualFold(h[:7], "bearer ") {
		return "", false
	}
	return strings.TrimSpace(h[7:]), true
}

// Auth requires a valid access token. Missing, malformed, tampered or expired tokens get 401
// (FR-1.5). On success the caller is available through CurrentActor.
func Auth(j *utils.JWT) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := bearerToken(c)
		if !ok {
			responses.Error(c, utils.Unauthenticated(""))
			return
		}
		claims, err := j.Parse(raw)
		if err != nil {
			responses.Error(c, utils.Unauthenticated("Your session has expired. Please log in again."))
			return
		}
		c.Set(contextActor, models.Actor{ID: claims.UserID, Role: claims.Role})
		c.Next()
	}
}

// OptionalAuth lets public endpoints adapt to a signed-in caller (for example, an NGO admin can
// see their own draft campaign). No token is fine; a bad token is still a 401 so the client refreshes.
func OptionalAuth(j *utils.JWT) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.Next()
			return
		}
		Auth(j)(c)
	}
}

// CurrentActor returns the authenticated caller, if any.
func CurrentActor(c *gin.Context) (models.Actor, bool) {
	v, ok := c.Get(contextActor)
	if !ok {
		return models.Actor{}, false
	}
	a, ok := v.(models.Actor)
	return a, ok
}

// MustActor returns the caller of a route protected by Auth.
func MustActor(c *gin.Context) models.Actor {
	a, _ := CurrentActor(c)
	return a
}

// ActorPtr returns the caller as a pointer for routes behind OptionalAuth (nil when anonymous).
func ActorPtr(c *gin.Context) *models.Actor {
	a, ok := CurrentActor(c)
	if !ok {
		return nil
	}
	return &a
}
