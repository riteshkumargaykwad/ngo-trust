package services

import (
	"context"
	"errors"
	"strings"

	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

// CategoryService holds category business rules.
type CategoryService struct {
	repo  repositories.CategoryRepository
	audit *AuditService
	tx    repositories.Transactor
}

func NewCategoryService(repo repositories.CategoryRepository, audit *AuditService, tx repositories.Transactor) *CategoryService {
	return &CategoryService{repo: repo, audit: audit, tx: tx}
}

// List returns all categories. Repository failures are wrapped as internal errors.
func (s *CategoryService) List(ctx context.Context) ([]models.Category, error) {
	cats, err := s.repo.List(ctx)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return cats, nil
}

// Create adds a category. Only platform admins may do this (FR-3.7).
func (s *CategoryService) Create(ctx context.Context, actor models.Actor, name string) (*models.Category, error) {
	if !actor.IsAdmin() {
		return nil, utils.Forbidden("Only platform administrators can add categories.")
	}
	name = strings.TrimSpace(name)
	var c utils.Collector
	if c.Required("name", name) {
		if len([]rune(name)) < 2 {
			c.Add("name", "must be at least 2 characters")
		}
		c.MaxLen("name", name, 50)
	}
	slug := utils.Slugify(name)
	if name != "" && slug == "" {
		c.Add("name", "must contain letters or digits")
	}
	if err := c.Err(); err != nil {
		return nil, err
	}
	cat := &models.Category{Name: name, Slug: slug}
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, cat); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "category.create", EntityType: "category",
			EntityID: cat.ID.String(), After: map[string]any{"name": cat.Name, "slug": cat.Slug}})
	})
	if err != nil {
		var dup *repositories.DuplicateError
		if errors.As(err, &dup) {
			return nil, utils.Conflict("A category with this name already exists.")
		}
		return nil, utils.AsAppError(err)
	}
	return cat, nil
}
