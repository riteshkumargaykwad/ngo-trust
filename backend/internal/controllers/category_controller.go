package controllers

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/views/presenters"
	"github.com/trust-ngo/backend/internal/views/responses"
)

// CategoryService is what the controller needs from the service layer.
type CategoryService interface {
	List(ctx context.Context) ([]models.Category, error)
}

// CategoryController serves category endpoints.
type CategoryController struct{ svc CategoryService }

func NewCategoryController(svc CategoryService) *CategoryController {
	return &CategoryController{svc: svc}
}

// List handles GET /api/v1/categories.
func (ctl *CategoryController) List(c *gin.Context) {
	cats, err := ctl.svc.List(c.Request.Context())
	if err != nil {
		responses.Error(c, err)
		return
	}
	responses.OK(c, presenters.CategoryViews(cats))
}
