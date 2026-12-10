package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// AllocationRepository is the data access contract for allocations.
type AllocationRepository interface {
	CreateMany(ctx context.Context, rows []models.Allocation) error
	ListByDonation(ctx context.Context, donationID uuid.UUID) ([]models.Allocation, error)
	// Reverse marks every reserved allocation of a donation as reversed and returns how many.
	Reverse(ctx context.Context, donationID uuid.UUID) (int64, error)
}

type GormAllocationRepository struct{ db *gorm.DB }

func NewAllocationRepository(db *gorm.DB) *GormAllocationRepository {
	return &GormAllocationRepository{db: db}
}

func (r *GormAllocationRepository) CreateMany(ctx context.Context, rows []models.Allocation) error {
	if len(rows) == 0 {
		return nil
	}
	return wrap(conn(ctx, r.db).Create(&rows).Error)
}

func (r *GormAllocationRepository) ListByDonation(ctx context.Context, donationID uuid.UUID) ([]models.Allocation, error) {
	var out []models.Allocation
	err := conn(ctx, r.db).Where("donation_id = ?", donationID).Order("created_at ASC, id ASC").Find(&out).Error
	return out, wrap(err)
}

func (r *GormAllocationRepository) Reverse(ctx context.Context, donationID uuid.UUID) (int64, error) {
	res := conn(ctx, r.db).Model(&models.Allocation{}).
		Where("donation_id = ? AND status = ?", donationID, models.AllocationReserved).
		Update("status", models.AllocationReversed)
	return res.RowsAffected, wrap(res.Error)
}
