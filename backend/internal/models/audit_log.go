package models

import (
	"time"

	"github.com/google/uuid"
)

// AuditLog is one append-only audit row (FR-7.1). The database rejects UPDATE and DELETE.
// Before and After hold JSON documents as text (jsonb in the database).
type AuditLog struct {
	ID         int64      `gorm:"primaryKey;autoIncrement"`
	ActorID    *uuid.UUID `gorm:"type:uuid"`
	ActorRole  *string
	Action     string `gorm:"not null"`
	EntityType string `gorm:"not null"`
	EntityID   *string
	BeforeJSON *string `gorm:"column:before_json;type:jsonb"`
	AfterJSON  *string `gorm:"column:after_json;type:jsonb"`
	IP         *string `gorm:"column:ip"`
	PrevHash   *string
	RowHash    *string
	CreatedAt  time.Time
}

func (AuditLog) TableName() string { return "audit_logs" }
