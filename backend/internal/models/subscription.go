package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Subscription statuses and frequency.
const (
	SubscriptionActive    = "active"
	SubscriptionPaused    = "paused"
	SubscriptionCancelled = "cancelled"

	FrequencyMonthly = "monthly"
)

// Subscription is a monthly gift to a campaign (FR-4.8). The recurring job turns each due
// subscription into an initiated donation and emails the donor a payment link.
// Table: subscriptions.
type Subscription struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DonorID      uuid.UUID       `gorm:"type:uuid;not null;column:donor_id"`
	CampaignID   uuid.UUID       `gorm:"type:uuid;not null;column:campaign_id"`
	TierID       *uuid.UUID      `gorm:"type:uuid;column:tier_id"`
	Amount       decimal.Decimal `gorm:"type:numeric(14,2);not null"`
	Frequency    string          `gorm:"not null"`
	Status       string          `gorm:"not null"`
	NextChargeAt time.Time       `gorm:"not null;column:next_charge_at"`
	CreatedAt    time.Time
	UpdatedAt    time.Time

	Campaign *Campaign `gorm:"foreignKey:CampaignID;references:ID"`
}

func (Subscription) TableName() string { return "subscriptions" }
