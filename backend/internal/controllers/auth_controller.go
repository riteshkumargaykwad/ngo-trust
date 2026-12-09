package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/requests"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/views/presenters"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// AuthController serves the /auth endpoints (M1).
type AuthController struct{ svc *services.AuthService }

func NewAuthController(svc *services.AuthService) *AuthController { return &AuthController{svc: svc} }

// Register handles POST /auth/register.
func (ctl *AuthController) Register(c *gin.Context) {
	var req requests.RegisterRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	res, err := ctl.svc.Register(c.Request.Context(), services.RegisterInput{
		Name: req.Name, Email: req.Email, Password: req.Password, Role: req.Role})
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.Created(c, presenters.Auth(res))
}

// Login handles POST /auth/login.
func (ctl *AuthController) Login(c *gin.Context) {
	var req requests.LoginRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	res, err := ctl.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Auth(res))
}

// Refresh handles POST /auth/refresh.
func (ctl *AuthController) Refresh(c *gin.Context) {
	var req requests.RefreshRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	res, err := ctl.svc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.Auth(res))
}

// Logout handles POST /auth/logout.
func (ctl *AuthController) Logout(c *gin.Context) {
	var req requests.RefreshRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	if err := ctl.svc.Logout(c.Request.Context(), middleware.MustActor(c), req.RefreshToken); err != nil {
		responses.Error(c, err)
		return
	}
	responses.NoContent(c)
}

// ForgotPassword handles POST /auth/forgot-password. The answer is the same whether or not the email exists.
func (ctl *AuthController) ForgotPassword(c *gin.Context) {
	var req requests.ForgotPasswordRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	if err := ctl.svc.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		responses.Error(c, err)
		return
	}
	c.Status(http.StatusAccepted)
}

// ResetPassword handles POST /auth/reset-password.
func (ctl *AuthController) ResetPassword(c *gin.Context) {
	var req requests.ResetPasswordRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	if err := ctl.svc.ResetPassword(c.Request.Context(), req.Token, req.NewPassword); err != nil {
		responses.Error(c, err)
		return
	}
	responses.NoContent(c)
}
