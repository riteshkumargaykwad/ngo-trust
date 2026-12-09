package models

import (
	"time"

	"github.com/google/uuid"
)

// NGO statuses (see docs/uml/state-diagrams.md).
const (
	NGOPending   = "pending"
	NGOVerified  = "verified"
	NGORejected  = "rejected"
	NGOSuspended = "suspended"
)

// NGO is an organization that hosts campaigns. Table: ngos.
type NGO struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OwnerUserID    uuid.UUID `gorm:"type:uuid;not null;column:owner_user_id"`
	Name           string    `gorm:"not null"`
	RegistrationNo string    `gorm:"not null;column:registration_no"`
	Tax80gNo       *string   `gorm:"column:tax_80g_no"`
	Description    *string
	Address        *string
	City           *string
	State          *string
	Website        *string
	Status         string `gorm:"not null"`
	ReviewNote     *string
	ReviewedBy     *uuid.UUID `gorm:"type:uuid"`
	ReviewedAt     *time.Time
	VerifiedAt     *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time

	Documents []NGODocument `gorm:"foreignKey:NGOID;references:ID"`
	Owner     *User         `gorm:"foreignKey:OwnerUserID;references:ID"`
}

func (NGO) TableName() string { return "ngos" }

// NGODocument is a registration document. FileURL holds the storage key (never sent to clients).
type NGODocument struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	NGOID      uuid.UUID `gorm:"type:uuid;not null;column:ngo_id"`
	DocType    string    `gorm:"not null"`
	FileName   string    `gorm:"not null"`
	FileURL    string    `gorm:"not null;column:file_url"`
	SHA256     string    `gorm:"not null;column:sha256"`
	Mime       string    `gorm:"not null"`
	SizeBytes  int64     `gorm:"not null"`
	UploadedAt time.Time `gorm:"not null"`
}

func (NGODocument) TableName() string { return "ngo_documents" }
