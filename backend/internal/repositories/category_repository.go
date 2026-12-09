package repositories

import (
	"context"

	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// CategoryRepository is the data access contract for categories.
type CategoryRepository interface {
	List(ctx context.Context) ([]models.Category, error)
}

// GormCategoryRepository is the PostgreSQL implementation.
type GormCategoryRepository struct{ db *gorm.DB }

func NewCategoryRepository(db *gorm.DB) *GormCategoryRepository {
	return &GormCategoryRepository{db: db}
}

// List returns all categories ordered by name.
func (r *GormCategoryRepository) List(ctx context.Context) ([]models.Category, error) {
	var out []models.Category
	if err := r.db.WithContext(ctx).Order("name ASC").Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}
