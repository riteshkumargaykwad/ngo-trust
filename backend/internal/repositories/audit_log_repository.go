package repositories

import (
	"context"

	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// AuditLogRepository appends audit rows. There is deliberately no update or delete method:
// the table is append-only (FR-7.2).
type AuditLogRepository interface {
	Create(ctx context.Context, a *models.AuditLog) error
	// Recent returns the newest rows (admin dashboard).
	Recent(ctx context.Context, limit int) ([]models.AuditLog, error)
}

type GormAuditLogRepository struct{ db *gorm.DB }

func NewAuditLogRepository(db *gorm.DB) *GormAuditLogRepository {
	return &GormAuditLogRepository{db: db}
}

func (r *GormAuditLogRepository) Create(ctx context.Context, a *models.AuditLog) error {
	return wrap(conn(ctx, r.db).Create(a).Error)
}

func (r *GormAuditLogRepository) Recent(ctx context.Context, limit int) ([]models.AuditLog, error) {
	var out []models.AuditLog
	err := conn(ctx, r.db).Order("id DESC").Limit(limit).Find(&out).Error
	return out, wrap(err)
}
