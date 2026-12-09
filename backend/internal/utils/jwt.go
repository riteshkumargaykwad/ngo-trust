package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
)

const jwtIssuer = "trust-ngo"

// ErrInvalidToken is returned for any token that is malformed, expired, tampered or signed wrongly.
var ErrInvalidToken = errors.New("invalid or expired token")

// Claims are the values we read back from a verified access token.
type Claims struct {
	UserID    uuid.UUID
	Role      string
	ExpiresAt time.Time
}

// JWT issues and verifies short-lived access tokens (FR-1.2, 15 minutes by default).
type JWT struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// NewJWT creates a manager. The secret must be at least 32 bytes (checked in config).
func NewJWT(secret string, ttl time.Duration) *JWT {
	return &JWT{secret: []byte(secret), ttl: ttl, now: time.Now}
}

// TTL returns the access token lifetime.
func (j *JWT) TTL() time.Duration { return j.ttl }

// SetClock replaces the clock. Used by tests to prove tokens expire.
func (j *JWT) SetClock(now func() time.Time) { j.now = now }

type accessClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// Issue signs an HS256 access token for the user.
func (j *JWT) Issue(userID uuid.UUID, role string) (string, time.Time, error) {
	now := j.now()
	exp := now.Add(j.ttl)
	claims := accessClaims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    jwtIssuer,
			Subject:   userID.String(),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}
	return signed, exp, nil
}

// Parse verifies the signature, algorithm, issuer and expiry, and returns the claims.
func (j *JWT) Parse(token string) (Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &accessClaims{}, func(t *jwt.Token) (any, error) {
		return j.secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // blocks "none" and RS/HS confusion
		jwt.WithIssuer(jwtIssuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(j.now),
	)
	if err != nil || !parsed.Valid {
		return Claims{}, ErrInvalidToken
	}
	c, ok := parsed.Claims.(*accessClaims)
	if !ok {
		return Claims{}, ErrInvalidToken
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	switch c.Role {
	case models.RoleDonor, models.RoleNGOAdmin, models.RolePlatformAdmin:
	default:
		return Claims{}, ErrInvalidToken
	}
	return Claims{UserID: id, Role: c.Role, ExpiresAt: c.ExpiresAt.Time}, nil
}
