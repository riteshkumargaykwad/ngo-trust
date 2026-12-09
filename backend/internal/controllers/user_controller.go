package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/requests"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/views/presenters"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// UserController serves the signed-in user's profile (/me).
type UserController struct{ svc *services.UserService }

func NewUserController(svc *services.UserService) *UserController { return &UserController{svc: svc} }

// Me handles GET /me.
func (ctl *UserController) Me(c *gin.Context) {
	u, err := ctl.svc.Get(c.Request.Context(), middleware.MustActor(c).ID)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.User(u))
}

// UpdateMe handles PATCH /me.
func (ctl *UserController) UpdateMe(c *gin.Context) {
	var req requests.UpdateProfileRequest
	if err := bindJSON(c, &req); err != nil {
		responses.Error(c, err)
		return
	}
	u, err := ctl.svc.UpdateProfile(c.Request.Context(), middleware.MustActor(c).ID, req.ToInput())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.User(u))
}
