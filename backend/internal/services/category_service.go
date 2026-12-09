package services

import (
	"context"

	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

// CategoryService holds category business rules.
type CategoryService struct {
	repo repositories.CategoryRepository
}

func NewCategoryService(repo repositories.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

// List returns all categories. Repository failures are wrapped as internal errors.
func (s *CategoryService) List(ctx context.Context) ([]models.Category, error) {
	cats, err := s.repo.List(ctx)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return cats, nil
}
