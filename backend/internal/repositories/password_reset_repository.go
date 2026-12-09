package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// PasswordResetRepository stores hashed single-use reset tokens (FR-1.8).
type PasswordResetRepository interface {
	Create(ctx context.Context, t *models.PasswordResetToken) error
	GetByHash(ctx context.Context, hash string) (*models.PasswordResetToken, error)
	// MarkUsed returns false when the token was already used.
	MarkUsed(ctx context.Context, id uuid.UUID, at time.Time) (bool, error)
}

type GormPasswordResetRepository struct{ db *gorm.DB }

func NewPasswordResetRepository(db *gorm.DB) *GormPasswordResetRepository {
	return &GormPasswordResetRepository{db: db}
}

func (r *GormPasswordResetRepository) Create(ctx context.Context, t *models.PasswordResetToken) error {
	return wrap(conn(ctx, r.db).Create(t).Error)
}

func (r *GormPasswordResetRepository) GetByHash(ctx context.Context, hash string) (*models.PasswordResetToken, error) {
	var t models.PasswordResetToken
	if err := conn(ctx, r.db).First(&t, "token_hash = ?", hash).Error; err != nil {
		return nil, wrap(err)
	}
	return &t, nil
}

func (r *GormPasswordResetRepository) MarkUsed(ctx context.Context, id uuid.UUID, at time.Time) (bool, error) {
	res := conn(ctx, r.db).Model(&models.PasswordResetToken{}).
		Where("id = ? AND used_at IS NULL", id).Update("used_at", at)
	if res.Error != nil {
		return false, wrap(res.Error)
	}
	return res.RowsAffected == 1, nil
}
