package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Allocation statuses.
const (
	AllocationReserved = "reserved"
	AllocationReleased = "released"
	AllocationReversed = "reversed"
)

// Allocation assigns part of a donation to a milestone (or to the general campaign pool when
// MilestoneID is nil). Reserved money is released when the milestone is verified (Phase 5).
// Table: allocations.
type Allocation struct {
	ID          uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DonationID  uuid.UUID       `gorm:"type:uuid;not null;column:donation_id"`
	CampaignID  uuid.UUID       `gorm:"type:uuid;not null;column:campaign_id"`
	MilestoneID *uuid.UUID      `gorm:"type:uuid;column:milestone_id"`
	Amount      decimal.Decimal `gorm:"type:numeric(14,2);not null"`
	Status      string          `gorm:"not null"`
	ReleasedAt  *time.Time      `gorm:"column:released_at"`
	CreatedAt   time.Time
}

func (Allocation) TableName() string { return "allocations" }
