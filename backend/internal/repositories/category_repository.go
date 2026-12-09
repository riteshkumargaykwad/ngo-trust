package repositories

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// CategoryRepository is the data access contract for categories.
type CategoryRepository interface {
	List(ctx context.Context) ([]models.Category, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Category, error)
	Create(ctx context.Context, c *models.Category) error
}

// GormCategoryRepository is the PostgreSQL implementation.
type GormCategoryRepository struct{ db *gorm.DB }

func NewCategoryRepository(db *gorm.DB) *GormCategoryRepository {
	return &GormCategoryRepository{db: db}
}

// List returns all categories ordered by name.
func (r *GormCategoryRepository) List(ctx context.Context) ([]models.Category, error) {
	var out []models.Category
	if err := conn(ctx, r.db).Order("name ASC").Find(&out).Error; err != nil {
		return nil, wrap(err)
	}
	return out, nil
}

func (r *GormCategoryRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Category, error) {
	var c models.Category
	if err := conn(ctx, r.db).First(&c, "id = ?", id).Error; err != nil {
		return nil, wrap(err)
	}
	return &c, nil
}

func (r *GormCategoryRepository) Create(ctx context.Context, c *models.Category) error {
	c.Name = strings.TrimSpace(c.Name)
	return wrap(conn(ctx, r.db).Create(c).Error)
}
