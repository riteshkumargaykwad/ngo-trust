package models

import (
	"time"

	"github.com/google/uuid"
)

// User is an account. Table: users. Passwords are only ever stored as bcrypt hashes.
type User struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name              string    `gorm:"not null"`
	Email             string    `gorm:"not null"`
	Phone             *string
	PasswordHash      string `gorm:"not null"`
	Role              string `gorm:"not null"`
	IsActive          bool   `gorm:"not null"`
	FailedLoginCount  int    `gorm:"not null"`
	LockedUntil       *time.Time
	LastFailedLoginAt *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (User) TableName() string { return "users" }

// RefreshToken is one link in a rotating refresh chain. Only the SHA-256 hash of the
// token is stored. All rotations of one login share a FamilyID, so a reused (stolen)
// token can revoke the whole session.
type RefreshToken struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;column:user_id"`
	FamilyID   uuid.UUID `gorm:"type:uuid;not null;column:family_id"`
	TokenHash  string    `gorm:"not null;column:token_hash"`
	ExpiresAt  time.Time `gorm:"not null"`
	RevokedAt  *time.Time
	ReplacedBy *uuid.UUID `gorm:"type:uuid"`
	CreatedAt  time.Time
}

func (RefreshToken) TableName() string { return "refresh_tokens" }

// PasswordResetToken is a single-use reset link token (FR-1.8). Only its hash is stored.
type PasswordResetToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;column:user_id"`
	TokenHash string    `gorm:"not null;column:token_hash"`
	ExpiresAt time.Time `gorm:"not null"`
	UsedAt    *time.Time
	CreatedAt time.Time
}

func (PasswordResetToken) TableName() string { return "password_reset_tokens" }
