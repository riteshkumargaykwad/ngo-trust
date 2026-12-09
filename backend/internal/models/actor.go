package models

import "github.com/google/uuid"

// Roles (FR-1.5). Stored in users.role and carried inside the JWT.
const (
	RoleDonor         = "donor"
	RoleNGOAdmin      = "ngo_admin"
	RolePlatformAdmin = "platform_admin"
)

// Actor is the authenticated caller. Controllers build it from the JWT and hand it to
// services, which never see HTTP types.
type Actor struct {
	ID   uuid.UUID
	Role string
}

// IsAdmin reports whether the caller is a platform administrator.
func (a Actor) IsAdmin() bool { return a.Role == RolePlatformAdmin }

// IsNGOAdmin reports whether the caller is an NGO administrator.
func (a Actor) IsNGOAdmin() bool { return a.Role == RoleNGOAdmin }
