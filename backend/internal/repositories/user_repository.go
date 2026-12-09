package repositories

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// UserRepository is the data access contract for users.
type UserRepository interface {
	Create(ctx context.Context, u *models.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Save(ctx context.Context, u *models.User) error
}

type GormUserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *GormUserRepository { return &GormUserRepository{db: db} }

func (r *GormUserRepository) Create(ctx context.Context, u *models.User) error {
	return wrap(conn(ctx, r.db).Create(u).Error)
}

func (r *GormUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var u models.User
	if err := conn(ctx, r.db).First(&u, "id = ?", id).Error; err != nil {
		return nil, wrap(err)
	}
	return &u, nil
}

// GetByEmail matches case-insensitively (the unique index is on lower(email)).
func (r *GormUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	if err := conn(ctx, r.db).First(&u, "lower(email) = ?", strings.ToLower(email)).Error; err != nil {
		return nil, wrap(err)
	}
	return &u, nil
}

func (r *GormUserRepository) Save(ctx context.Context, u *models.User) error {
	return wrap(conn(ctx, r.db).Save(u).Error)
}
