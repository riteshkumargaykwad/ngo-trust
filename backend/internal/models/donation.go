package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Donation statuses (see docs/uml/state-diagrams.md).
const (
	DonationInitiated = "initiated"
	DonationSuccess   = "success"
	DonationFailed    = "failed"
	DonationRefunded  = "refunded"
)

// Donation types.
const (
	DonationOneTime   = "one_time"
	DonationRecurring = "recurring"
)

// Donation is one payment from a donor to a campaign. Table: donations.
type Donation struct {
	ID               uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DonorID          uuid.UUID       `gorm:"type:uuid;not null;column:donor_id"`
	CampaignID       uuid.UUID       `gorm:"type:uuid;not null;column:campaign_id"`
	TierID           *uuid.UUID      `gorm:"type:uuid;column:tier_id"`
	SubscriptionID   *uuid.UUID      `gorm:"type:uuid;column:subscription_id"`
	Amount           decimal.Decimal `gorm:"type:numeric(14,2);not null"`
	Currency         string          `gorm:"type:char(3);not null"`
	Type             string          `gorm:"not null"`
	IsAnonymous      bool            `gorm:"not null;column:is_anonymous"`
	Gateway          string          `gorm:"not null"`
	GatewayOrderID   *string         `gorm:"column:gateway_order_id"`
	GatewayPaymentID *string         `gorm:"column:gateway_payment_id"`
	GatewayRefundID  *string         `gorm:"column:gateway_refund_id"`
	Status           string          `gorm:"not null"`
	ReceiptNo        *string         `gorm:"column:receipt_no"`
	FailureReason    *string         `gorm:"column:failure_reason"`
	PaidAt           *time.Time      `gorm:"column:paid_at"`
	RefundedAt       *time.Time      `gorm:"column:refunded_at"`
	CreatedAt        time.Time

	Campaign    *Campaign    `gorm:"foreignKey:CampaignID;references:ID"`
	Donor       *User        `gorm:"foreignKey:DonorID;references:ID"`
	Allocations []Allocation `gorm:"foreignKey:DonationID;references:ID"`
}

func (Donation) TableName() string { return "donations" }
