package models

import (
	"time"

	"github.com/google/uuid"
)

// EmailOutbox is a queued email (ADR-6). Phase 3 only writes rows (password reset,
// NGO decisions); the sending worker arrives in Phase 6.
type EmailOutbox struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ToEmail       string    `gorm:"not null"`
	Template      string    `gorm:"not null"`
	Payload       string    `gorm:"type:jsonb;not null"`
	Status        string    `gorm:"not null"`
	Attempts      int       `gorm:"not null"`
	NextAttemptAt time.Time `gorm:"not null"`
	LastError     *string
	CreatedAt     time.Time
	SentAt        *time.Time
}

func (EmailOutbox) TableName() string { return "email_outbox" }
