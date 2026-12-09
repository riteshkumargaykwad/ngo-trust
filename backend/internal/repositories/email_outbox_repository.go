package repositories

import (
	"context"

	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// OutboxRepository queues emails (ADR-6). Sending happens in a worker (Phase 6).
type OutboxRepository interface {
	Create(ctx context.Context, e *models.EmailOutbox) error
}

type GormOutboxRepository struct{ db *gorm.DB }

func NewOutboxRepository(db *gorm.DB) *GormOutboxRepository { return &GormOutboxRepository{db: db} }

func (r *GormOutboxRepository) Create(ctx context.Context, e *models.EmailOutbox) error {
	return wrap(conn(ctx, r.db).Create(e).Error)
}
