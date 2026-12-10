package requests

import (
	"strings"

	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/utils"
)

// RegisterRequest is the body of POST /auth/register (FR-1.1).
type RegisterRequest struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	Role       string `json:"role"`
	WebsiteURL string `json:"website_url"` // anti-bot honeypot; must stay empty
}

// Validate normalizes the request and returns field errors.
func (r *RegisterRequest) Validate() error {
	if strings.TrimSpace(r.WebsiteURL) != "" {
		return utils.BadRequest("Registration could not be completed.")
	}
	var c utils.Collector
	r.Name = strings.TrimSpace(r.Name)
	if c.Required("name", r.Name) {
		c.MaxLen("name", r.Name, 100)
		if utils.HasUnsafeText(r.Name) {
			c.Add("name", "contains invalid characters")
		}
	}
	if email, ok := utils.NormalizeEmail(r.Email); !ok {
		c.Add("email", "must be a valid email address")
	} else {
		r.Email = email
	}
	problems := utils.PasswordProblems(r.Password)
	for _, p := range problems {
		c.Add("password", p)
	}
	if len(problems) == 0 && utils.PasswordContainsPersonalInfo(r.Password, r.Name, r.Email) {
		c.Add("password", "must not contain your name or email")
	}
	if r.Role != models.RoleDonor && r.Role != models.RoleNGOAdmin {
		c.Add("role", "must be donor or ngo_admin")
	}
	return c.Err()
}

// LoginRequest is the body of POST /auth/login. It is not validated for password strength,
// so old passwords keep working if the policy changes.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *LoginRequest) Validate() error {
	var c utils.Collector
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	if c.Required("email", r.Email) {
		c.MaxLen("email", r.Email, 254)
	}
	if c.Required("password", r.Password) {
		c.MaxLen("password", r.Password, 256)
	}
	return c.Err()
}

// RefreshRequest is used by /auth/refresh and /auth/logout.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (r *RefreshRequest) Validate() error {
	var c utils.Collector
	c.Required("refresh_token", r.RefreshToken)
	return c.Err()
}

// ForgotPasswordRequest is the body of POST /auth/forgot-password.
type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

func (r *ForgotPasswordRequest) Validate() error {
	var c utils.Collector
	if email, ok := utils.NormalizeEmail(r.Email); !ok {
		c.Add("email", "must be a valid email address")
	} else {
		r.Email = email
	}
	return c.Err()
}

// ResetPasswordRequest is the body of POST /auth/reset-password.
type ResetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

func (r *ResetPasswordRequest) Validate() error {
	var c utils.Collector
	c.Required("token", r.Token)
	for _, p := range utils.PasswordProblems(r.NewPassword) {
		c.Add("new_password", p)
	}
	return c.Err()
}
