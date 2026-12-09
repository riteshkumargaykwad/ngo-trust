package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Campaign statuses (see docs/uml/state-diagrams.md).
const (
	CampaignDraft     = "draft"
	CampaignActive    = "active"
	CampaignCompleted = "completed"
	CampaignClosed    = "closed"
)

// Campaign is a fundraising campaign hosted by a verified NGO. Table: campaigns.
// Money uses decimal.Decimal, never float (ADR-7).
type Campaign struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	NGOID        uuid.UUID       `gorm:"type:uuid;not null;column:ngo_id"`
	CategoryID   uuid.UUID       `gorm:"type:uuid;not null;column:category_id"`
	Title        string          `gorm:"not null"`
	Description  string          `gorm:"not null"`
	CoverURL     *string         `gorm:"column:cover_url"`
	TargetAmount decimal.Decimal `gorm:"type:numeric(14,2);not null"`
	RaisedAmount decimal.Decimal `gorm:"type:numeric(14,2);not null"`
	MinDonation  decimal.Decimal `gorm:"type:numeric(14,2);not null"`
	StartDate    time.Time       `gorm:"type:date;not null"`
	EndDate      time.Time       `gorm:"type:date;not null"`
	Status       string          `gorm:"not null"`
	PublishedAt  *time.Time
	ClosedAt     *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time

	NGO      *NGO           `gorm:"foreignKey:NGOID;references:ID"`
	Category *Category      `gorm:"foreignKey:CategoryID;references:ID"`
	Tiers    []DonationTier `gorm:"foreignKey:CampaignID;references:ID"`
}

func (Campaign) TableName() string { return "campaigns" }
