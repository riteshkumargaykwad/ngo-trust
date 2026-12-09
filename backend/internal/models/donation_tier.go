package models

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// DonationTier is a suggested donation amount with its impact text. Table: donation_tiers.
type DonationTier struct {
	ID         uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CampaignID uuid.UUID       `gorm:"type:uuid;not null;column:campaign_id"`
	Label      string          `gorm:"not null"`
	Amount     decimal.Decimal `gorm:"type:numeric(14,2);not null"`
	ImpactText *string
	SortOrder  int `gorm:"not null"`
}

func (DonationTier) TableName() string { return "donation_tiers" }
