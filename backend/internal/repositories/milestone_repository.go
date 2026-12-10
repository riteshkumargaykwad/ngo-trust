package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"gorm.io/gorm"
)

// MilestoneRepository is the part of milestone access Phase 4 needs.
type MilestoneRepository interface {
	// ListOpenByCampaign returns the milestones that can still receive money
	// (every status except verified), ordered by seq.
	ListOpenByCampaign(ctx context.Context, campaignID uuid.UUID) ([]models.Milestone, error)
}

type GormMilestoneRepository struct{ db *gorm.DB }

func NewMilestoneRepository(db *gorm.DB) *GormMilestoneRepository {
	return &GormMilestoneRepository{db: db}
}

func (r *GormMilestoneRepository) ListOpenByCampaign(ctx context.Context, campaignID uuid.UUID) ([]models.Milestone, error) {
	var out []models.Milestone
	err := conn(ctx, r.db).
		Where("campaign_id = ? AND status <> ?", campaignID, models.MilestoneVerified).
		Order("seq ASC").Find(&out).Error
	return out, wrap(err)
}
