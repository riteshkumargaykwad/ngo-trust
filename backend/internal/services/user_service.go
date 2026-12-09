package services

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

var phonePattern = regexp.MustCompile(`^[0-9+()\-\s]{7,20}$`)

// UserService handles the signed-in user's own profile (FR-1.7).
type UserService struct {
	users repositories.UserRepository
	audit *AuditService
	tx    repositories.Transactor
}

func NewUserService(users repositories.UserRepository, audit *AuditService, tx repositories.Transactor) *UserService {
	return &UserService{users: users, audit: audit, tx: tx}
}

// Get returns the user's profile. A user who no longer exists or is disabled is treated as logged out.
func (s *UserService) Get(ctx context.Context, id uuid.UUID) (*models.User, error) {
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.Unauthenticated("")
		}
		return nil, utils.Internal(err)
	}
	if !u.IsActive {
		return nil, utils.Unauthenticated("")
	}
	return u, nil
}

// ProfileInput is the validated profile update. Phone may be empty to clear it.
type ProfileInput struct {
	Name  string
	Phone string
}

// UpdateProfile changes name and phone.
func (s *UserService) UpdateProfile(ctx context.Context, id uuid.UUID, in ProfileInput) (*models.User, error) {
	var c utils.Collector
	name := strings.TrimSpace(in.Name)
	phone := strings.TrimSpace(in.Phone)
	if c.Required("name", name) {
		c.MaxLen("name", name, 100)
	}
	if phone != "" && !phonePattern.MatchString(phone) {
		c.Add("phone", "must be a valid phone number")
	}
	if err := c.Err(); err != nil {
		return nil, err
	}

	u, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	before := map[string]any{"name": u.Name}
	u.Name = name
	if phone == "" {
		u.Phone = nil
	} else {
		u.Phone = &phone
	}
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.users.Save(ctx, u); err != nil {
			return err
		}
		actor := models.Actor{ID: u.ID, Role: u.Role}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "user.update_profile", EntityType: "user",
			EntityID: u.ID.String(), Before: before, After: map[string]any{"name": u.Name}})
	})
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	return u, nil
}
