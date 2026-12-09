package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// RefreshTokenRepository stores hashed refresh tokens.
type RefreshTokenRepository interface {
	Create(ctx context.Context, t *models.RefreshToken) error
	GetByHash(ctx context.Context, hash string) (*models.RefreshToken, error)
	// Revoke marks one token revoked and returns false if it was already revoked
	// (which means two requests raced on the same token, i.e. reuse).
	Revoke(ctx context.Context, id uuid.UUID, replacedBy *uuid.UUID, at time.Time) (bool, error)
	RevokeFamily(ctx context.Context, familyID uuid.UUID, at time.Time) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID, at time.Time) error
}

type GormRefreshTokenRepository struct{ db *gorm.DB }

func NewRefreshTokenRepository(db *gorm.DB) *GormRefreshTokenRepository {
	return &GormRefreshTokenRepository{db: db}
}

func (r *GormRefreshTokenRepository) Create(ctx context.Context, t *models.RefreshToken) error {
	return wrap(conn(ctx, r.db).Create(t).Error)
}

func (r *GormRefreshTokenRepository) GetByHash(ctx context.Context, hash string) (*models.RefreshToken, error) {
	var t models.RefreshToken
	if err := conn(ctx, r.db).First(&t, "token_hash = ?", hash).Error; err != nil {
		return nil, wrap(err)
	}
	return &t, nil
}

func (r *GormRefreshTokenRepository) Revoke(ctx context.Context, id uuid.UUID, replacedBy *uuid.UUID, at time.Time) (bool, error) {
	res := conn(ctx, r.db).Model(&models.RefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Updates(map[string]any{"revoked_at": at, "replaced_by": replacedBy})
	if res.Error != nil {
		return false, wrap(res.Error)
	}
	return res.RowsAffected == 1, nil
}

func (r *GormRefreshTokenRepository) RevokeFamily(ctx context.Context, familyID uuid.UUID, at time.Time) error {
	return wrap(conn(ctx, r.db).Model(&models.RefreshToken{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).
		Update("revoked_at", at).Error)
}

func (r *GormRefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID, at time.Time) error {
	return wrap(conn(ctx, r.db).Model(&models.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", at).Error)
}
