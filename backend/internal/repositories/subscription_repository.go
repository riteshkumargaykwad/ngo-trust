package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// SubscriptionRepository is the data access contract for monthly gifts.
type SubscriptionRepository interface {
	Create(ctx context.Context, s *models.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error)
	Save(ctx context.Context, s *models.Subscription) error
	// ListByDonor returns the donor's subscriptions (not cancelled first), newest first.
	ListByDonor(ctx context.Context, donorID uuid.UUID) ([]models.Subscription, error)
	// ListDue returns active subscriptions whose next_charge_at has passed.
	ListDue(ctx context.Context, now time.Time, limit int) ([]models.Subscription, error)
	// Advance moves next_charge_at forward only if it still equals expected and the subscription
	// is active, so two job runs never bill the same cycle twice. It reports whether it moved.
	Advance(ctx context.Context, id uuid.UUID, expected, next time.Time) (bool, error)
}

type GormSubscriptionRepository struct{ db *gorm.DB }

func NewSubscriptionRepository(db *gorm.DB) *GormSubscriptionRepository {
	return &GormSubscriptionRepository{db: db}
}

func (r *GormSubscriptionRepository) Create(ctx context.Context, s *models.Subscription) error {
	return wrap(conn(ctx, r.db).Omit("Campaign").Create(s).Error)
}

func (r *GormSubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	var s models.Subscription
	if err := conn(ctx, r.db).Preload("Campaign").First(&s, "id = ?", id).Error; err != nil {
		return nil, wrap(err)
	}
	return &s, nil
}

func (r *GormSubscriptionRepository) Save(ctx context.Context, s *models.Subscription) error {
	return wrap(conn(ctx, r.db).Omit("Campaign").Save(s).Error)
}

func (r *GormSubscriptionRepository) ListByDonor(ctx context.Context, donorID uuid.UUID) ([]models.Subscription, error) {
	var out []models.Subscription
	err := conn(ctx, r.db).Preload("Campaign").Where("donor_id = ?", donorID).
		Order("(status = 'cancelled') ASC, created_at DESC, id DESC").Find(&out).Error
	return out, wrap(err)
}

func (r *GormSubscriptionRepository) ListDue(ctx context.Context, now time.Time, limit int) ([]models.Subscription, error) {
	var out []models.Subscription
	err := conn(ctx, r.db).Preload("Campaign").
		Where("status = ? AND next_charge_at <= ?", models.SubscriptionActive, now).
		Order("next_charge_at ASC").Limit(limit).Find(&out).Error
	return out, wrap(err)
}

func (r *GormSubscriptionRepository) Advance(ctx context.Context, id uuid.UUID, expected, next time.Time) (bool, error) {
	res := conn(ctx, r.db).Model(&models.Subscription{}).
		Where("id = ? AND status = ? AND next_charge_at = ?", id, models.SubscriptionActive, expected).
		Update("next_charge_at", next)
	return res.RowsAffected == 1, wrap(res.Error)
}
