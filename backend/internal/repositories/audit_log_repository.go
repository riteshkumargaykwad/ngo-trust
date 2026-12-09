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
}

type GormAuditLogRepository struct{ db *gorm.DB }

func NewAuditLogRepository(db *gorm.DB) *GormAuditLogRepository {
	return &GormAuditLogRepository{db: db}
}

func (r *GormAuditLogRepository) Create(ctx context.Context, a *models.AuditLog) error {
	return wrap(conn(ctx, r.db).Create(a).Error)
}
