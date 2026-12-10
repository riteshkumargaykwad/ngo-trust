package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Milestone statuses (see docs/uml/state-diagrams.md).
const (
	MilestonePlanned    = "planned"
	MilestoneInProgress = "in_progress"
	MilestoneSubmitted  = "submitted"
	MilestoneVerified   = "verified"
	MilestoneRejected   = "rejected"
)

// Milestone is a planned stage of a campaign with its own budget. Phase 4 only reads
// milestones to split a donation over them; creating and verifying them arrives in Phase 5.
// Table: milestones.
type Milestone struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CampaignID     uuid.UUID       `gorm:"type:uuid;not null;column:campaign_id"`
	Seq            int             `gorm:"not null"`
	Title          string          `gorm:"not null"`
	Description    string          `gorm:"not null"`
	Budget         decimal.Decimal `gorm:"type:numeric(14,2);not null"`
	DueDate        *time.Time      `gorm:"type:date;column:due_date"`
	Status         string          `gorm:"not null"`
	RejectionCount int             `gorm:"not null;column:rejection_count"`
	ReviewNote     *string         `gorm:"column:review_note"`
	SubmittedAt    *time.Time      `gorm:"column:submitted_at"`
	VerifiedBy     *uuid.UUID      `gorm:"type:uuid;column:verified_by"`
	VerifiedAt     *time.Time      `gorm:"column:verified_at"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (Milestone) TableName() string { return "milestones" }
