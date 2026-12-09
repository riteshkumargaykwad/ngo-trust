package models

import (
	"time"

	"github.com/google/uuid"
)

// Category groups campaigns by cause (FR-3.7). Table: categories.
type Category struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name      string    `gorm:"not null;uniqueIndex"`
	Slug      string    `gorm:"not null;uniqueIndex"`
	CreatedAt time.Time `gorm:"not null;default:now()"`
}

// TableName pins the GORM table name to the migration.
func (Category) TableName() string { return "categories" }
