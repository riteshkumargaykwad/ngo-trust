package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// ClaimLease is how long a claimed outbox row is hidden from other workers. If the worker dies
// mid-send, the row becomes due again after this time.
const ClaimLease = 5 * time.Minute

// OutboxRepository queues and delivers emails (ADR-6).
type OutboxRepository interface {
	Create(ctx context.Context, e *models.EmailOutbox) error
	// ClaimDue takes up to limit due pending rows for this worker. Rows are leased for
	// ClaimLease, so concurrent workers never send the same email twice.
	ClaimDue(ctx context.Context, now time.Time, limit int) ([]models.EmailOutbox, error)
	MarkSent(ctx context.Context, id uuid.UUID, at time.Time) error
	// MarkRetry records a failed attempt and schedules the next one.
	MarkRetry(ctx context.Context, id uuid.UUID, attempts int, next time.Time, reason string) error
	// MarkFailed gives up on a row for good.
	MarkFailed(ctx context.Context, id uuid.UUID, attempts int, reason string) error
}

type GormOutboxRepository struct{ db *gorm.DB }

func NewOutboxRepository(db *gorm.DB) *GormOutboxRepository { return &GormOutboxRepository{db: db} }

func (r *GormOutboxRepository) Create(ctx context.Context, e *models.EmailOutbox) error {
	return wrap(conn(ctx, r.db).Create(e).Error)
}

func (r *GormOutboxRepository) ClaimDue(ctx context.Context, now time.Time, limit int) ([]models.EmailOutbox, error) {
	var rows []models.EmailOutbox
	err := conn(ctx, r.db).Raw(`
		UPDATE email_outbox SET next_attempt_at = ?
		WHERE id IN (
			SELECT id FROM email_outbox
			WHERE status = 'pending' AND next_attempt_at <= ?
			ORDER BY next_attempt_at ASC, created_at ASC
			LIMIT ? FOR UPDATE SKIP LOCKED)
		RETURNING *`, now.Add(ClaimLease), now, limit).Scan(&rows).Error
	return rows, wrap(err)
}

func (r *GormOutboxRepository) MarkSent(ctx context.Context, id uuid.UUID, at time.Time) error {
	return wrap(conn(ctx, r.db).Model(&models.EmailOutbox{}).Where("id = ?", id).
		Updates(map[string]any{"status": "sent", "sent_at": at, "last_error": nil}).Error)
}

func (r *GormOutboxRepository) MarkRetry(ctx context.Context, id uuid.UUID, attempts int, next time.Time, reason string) error {
	return wrap(conn(ctx, r.db).Model(&models.EmailOutbox{}).Where("id = ?", id).
		Updates(map[string]any{"attempts": attempts, "next_attempt_at": next, "last_error": reason}).Error)
}

func (r *GormOutboxRepository) MarkFailed(ctx context.Context, id uuid.UUID, attempts int, reason string) error {
	return wrap(conn(ctx, r.db).Model(&models.EmailOutbox{}).Where("id = ?", id).
		Updates(map[string]any{"status": "failed", "attempts": attempts, "last_error": reason}).Error)
}
