package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/middleware"
	"github.com/trust-ngo/backend/internal/requests"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/utils"
	"github.com/trust-ngo/backend/internal/views/presenters"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// AdminNGOController serves the NGO review queue for platform admins (FR-2.3 to FR-2.5).
type AdminNGOController struct{ svc *services.NGOService }

func NewAdminNGOController(svc *services.NGOService) *AdminNGOController {
	return &AdminNGOController{svc: svc}
}

// List handles GET /admin/ngos?status=pending.
func (ctl *AdminNGOController) List(c *gin.Context) {
	page := requests.PageFromQuery(c)
	list, total, err := ctl.svc.ListForAdmin(c.Request.Context(), c.Query("status"), page)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.List(c, presenters.NGOs(list), responses.NewMeta(page.Page, page.Limit, total))
}

// Approve handles POST /admin/ngos/:id/approve.
func (ctl *AdminNGOController) Approve(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	n, err := ctl.svc.Approve(c.Request.Context(), middleware.MustActor(c), id)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.NGO(n, true))
}

// Reject handles POST /admin/ngos/:id/reject. A reason is required.
func (ctl *AdminNGOController) Reject(c *gin.Context) {
	id, err := uuidParam(c, "id")
	if err != nil {
		responses.Error(c, err)
		return
	}
	var req requests.ReviewRequest
	if err := bindJSON(c, &req); err != nil {
		// an empty body is the same as a missing reason: report it as a field error
		if ae := utils.AsAppError(err); ae.Code == utils.CodeBadRequest {
			err = utils.FieldValidation("reason", "is required")
		}
		responses.Error(c, err)
		return
	}
	n, err := ctl.svc.Reject(c.Request.Context(), middleware.MustActor(c), id, req.Reason)
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.NGO(n, true))
}
