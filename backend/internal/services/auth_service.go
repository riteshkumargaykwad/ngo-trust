package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

// Lockout rule (FR-1.6): 5 failed logins inside a 15 minute window lock the account for 15 minutes.
const (
	MaxFailedLogins = 5
	LockoutWindow   = 15 * time.Minute
	LockoutDuration = 15 * time.Minute
	ResetTokenTTL   = 30 * time.Minute // FR-1.8
)

// AuthConfig carries the settings AuthService needs.
type AuthConfig struct {
	RefreshTTL  time.Duration
	FrontendURL string
}

// AuthResult is a freshly issued session.
type AuthResult struct {
	User         *models.User
	AccessToken  string
	RefreshToken string
	ExpiresIn    int // seconds until the access token expires

	refreshID uuid.UUID // id of the stored refresh token row (used when rotating)
}

// RegisterInput is the validated data for creating an account.
type RegisterInput struct {
	Name     string
	Email    string
	Password string
	Role     string
}

// AuthService implements M1: register, login, refresh, logout and password reset.
type AuthService struct {
	users  repositories.UserRepository
	tokens repositories.RefreshTokenRepository
	resets repositories.PasswordResetRepository
	outbox repositories.OutboxRepository
	audit  *AuditService
	tx     repositories.Transactor
	jwt    *utils.JWT
	cfg    AuthConfig
	now    func() time.Time
}

func NewAuthService(users repositories.UserRepository, tokens repositories.RefreshTokenRepository,
	resets repositories.PasswordResetRepository, outbox repositories.OutboxRepository,
	audit *AuditService, tx repositories.Transactor, jwt *utils.JWT, cfg AuthConfig) *AuthService {
	return &AuthService{users: users, tokens: tokens, resets: resets, outbox: outbox,
		audit: audit, tx: tx, jwt: jwt, cfg: cfg, now: time.Now}
}

// SetClock replaces the clock (tests).
func (s *AuthService) SetClock(now func() time.Time) { s.now = now }

var errTokenReuse = errors.New("refresh token reuse detected")

func errInvalidLogin() error { return utils.Unauthenticated("Email or password is incorrect.") }

// Register creates a donor or NGO admin account and signs the user in (FR-1.1).
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*AuthResult, error) {
	if in.Role != models.RoleDonor && in.Role != models.RoleNGOAdmin {
		return nil, utils.FieldValidation("role", "must be donor or ngo_admin")
	}
	hash, err := utils.HashPassword(in.Password)
	if err != nil {
		return nil, utils.Internal(err)
	}
	user := &models.User{Name: in.Name, Email: in.Email, PasswordHash: hash, Role: in.Role, IsActive: true}

	var result *AuthResult
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.users.Create(ctx, user); err != nil {
			return err
		}
		actor := models.Actor{ID: user.ID, Role: user.Role}
		if err := s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "user.register", EntityType: "user",
			EntityID: user.ID.String(), After: map[string]any{"role": user.Role}}); err != nil {
			return err
		}
		result, err = s.issueSession(ctx, user, uuid.New())
		return err
	})
	if err != nil {
		var dup *repositories.DuplicateError
		if errors.As(err, &dup) {
			return nil, utils.Conflict("An account with this email already exists.")
		}
		return nil, utils.AsAppError(err)
	}
	return result, nil
}

// Login checks credentials. Wrong email and wrong password give the same 401 (FR-1.2),
// and repeated failures lock the account (FR-1.6).
func (s *AuthService) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	now := s.now()
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.BurnPasswordCheck(password) // same timing as a real check
			return nil, errInvalidLogin()
		}
		return nil, utils.Internal(err)
	}
	if user.LockedUntil != nil && now.Before(*user.LockedUntil) {
		mins := int(user.LockedUntil.Sub(now).Minutes()) + 1
		return nil, utils.Locked(fmt.Sprintf("Too many failed attempts. Try again in %d minute(s).", mins))
	}
	if !user.IsActive {
		utils.BurnPasswordCheck(password)
		return nil, errInvalidLogin()
	}
	if !utils.CheckPassword(user.PasswordHash, password) {
		s.recordFailedLogin(ctx, user, now)
		return nil, errInvalidLogin()
	}
	if user.FailedLoginCount != 0 || user.LockedUntil != nil || user.LastFailedLoginAt != nil {
		user.FailedLoginCount, user.LockedUntil, user.LastFailedLoginAt = 0, nil, nil
		if err := s.users.Save(ctx, user); err != nil {
			return nil, utils.Internal(err)
		}
	}
	res, err := s.issueSession(ctx, user, uuid.New())
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	actor := models.Actor{ID: user.ID, Role: user.Role}
	_ = s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "user.login", EntityType: "user", EntityID: user.ID.String()})
	return res, nil
}

// recordFailedLogin counts a failure inside the window and locks the account at the limit.
func (s *AuthService) recordFailedLogin(ctx context.Context, user *models.User, now time.Time) {
	if user.LastFailedLoginAt == nil || now.Sub(*user.LastFailedLoginAt) > LockoutWindow {
		user.FailedLoginCount = 0 // the old failures are outside the window
	}
	user.FailedLoginCount++
	user.LastFailedLoginAt = &now
	locked := false
	if user.FailedLoginCount >= MaxFailedLogins {
		until := now.Add(LockoutDuration)
		user.LockedUntil = &until
		locked = true
	}
	_ = s.users.Save(ctx, user) // best effort: a failed save must not turn a 401 into a 500
	if locked {
		_ = s.audit.Record(ctx, AuditEntry{Action: "user.account_locked", EntityType: "user",
			EntityID: user.ID.String(), After: map[string]any{"failed_count": user.FailedLoginCount}})
	}
}

// issueSession creates an access token and a new refresh token in the given family.
func (s *AuthService) issueSession(ctx context.Context, user *models.User, family uuid.UUID) (*AuthResult, error) {
	access, _, err := s.jwt.Issue(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	raw, hash, err := utils.NewOpaqueToken()
	if err != nil {
		return nil, err
	}
	rt := &models.RefreshToken{UserID: user.ID, FamilyID: family, TokenHash: hash, ExpiresAt: s.now().Add(s.cfg.RefreshTTL)}
	if err := s.tokens.Create(ctx, rt); err != nil {
		return nil, err
	}
	return &AuthResult{User: user, AccessToken: access, RefreshToken: raw, refreshID: rt.ID,
		ExpiresIn: int(s.jwt.TTL().Seconds())}, nil
}

// Refresh rotates a refresh token (FR-1.3). Using an already-used token is treated as theft:
// the whole session family is revoked.
func (s *AuthService) Refresh(ctx context.Context, raw string) (*AuthResult, error) {
	now := s.now()
	invalid := utils.Unauthenticated("Your session has expired. Please log in again.")
	old, err := s.tokens.GetByHash(ctx, utils.HashToken(raw))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, invalid
		}
		return nil, utils.Internal(err)
	}
	if old.RevokedAt != nil {
		_ = s.tokens.RevokeFamily(ctx, old.FamilyID, now) // reuse: kill the whole session
		return nil, invalid
	}
	if !now.Before(old.ExpiresAt) {
		return nil, invalid
	}
	user, err := s.users.GetByID(ctx, old.UserID)
	if err != nil || !user.IsActive {
		return nil, invalid
	}

	var result *AuthResult
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		res, err := s.issueSession(ctx, user, old.FamilyID)
		if err != nil {
			return err
		}
		ok, err := s.tokens.Revoke(ctx, old.ID, &res.refreshID, now)
		if err != nil {
			return err
		}
		if !ok {
			return errTokenReuse // two requests used the same token at once
		}
		result = res
		return nil
	})
	if err != nil {
		if errors.Is(err, errTokenReuse) {
			_ = s.tokens.RevokeFamily(ctx, old.FamilyID, now)
			return nil, invalid
		}
		return nil, utils.AsAppError(err)
	}
	return result, nil
}

// Logout ends the session that owns the refresh token. Unknown tokens are ignored, so
// logging out twice is harmless.
func (s *AuthService) Logout(ctx context.Context, actor models.Actor, raw string) error {
	tok, err := s.tokens.GetByHash(ctx, utils.HashToken(raw))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil
		}
		return utils.Internal(err)
	}
	if tok.UserID != actor.ID {
		return nil // never reveal or touch someone else's session
	}
	if err := s.tokens.RevokeFamily(ctx, tok.FamilyID, s.now()); err != nil {
		return utils.Internal(err)
	}
	return nil
}

// ForgotPassword queues a reset email. It always succeeds from the caller's point of view,
// so the endpoint cannot be used to find out which emails are registered (FR-1.8).
func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil
		}
		return utils.Internal(err)
	}
	if !user.IsActive {
		return nil
	}
	raw, hash, err := utils.NewOpaqueToken()
	if err != nil {
		return utils.Internal(err)
	}
	payload, _ := json.Marshal(map[string]string{
		"name":      user.Name,
		"reset_url": strings.TrimRight(s.cfg.FrontendURL, "/") + "/reset-password?token=" + raw,
	})
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.resets.Create(ctx, &models.PasswordResetToken{UserID: user.ID, TokenHash: hash, ExpiresAt: s.now().Add(ResetTokenTTL)}); err != nil {
			return err
		}
		return s.outbox.Create(ctx, &models.EmailOutbox{ToEmail: user.Email, Template: "password_reset",
			Payload: string(payload), Status: "pending", NextAttemptAt: s.now()})
	})
	if err != nil {
		return utils.AsAppError(err)
	}
	return nil
}

// ResetPassword sets a new password from a single-use token and ends all sessions.
func (s *AuthService) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	bad := utils.BadRequest("This reset link is invalid or has expired. Please request a new one.")
	tok, err := s.resets.GetByHash(ctx, utils.HashToken(rawToken))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return bad
		}
		return utils.Internal(err)
	}
	now := s.now()
	if tok.UsedAt != nil || !now.Before(tok.ExpiresAt) {
		return bad
	}
	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		return utils.Internal(err)
	}
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		ok, err := s.resets.MarkUsed(ctx, tok.ID, now)
		if err != nil {
			return err
		}
		if !ok {
			return bad
		}
		user, err := s.users.GetByID(ctx, tok.UserID)
		if err != nil {
			return err
		}
		user.PasswordHash = hash
		user.FailedLoginCount, user.LockedUntil, user.LastFailedLoginAt = 0, nil, nil
		if err := s.users.Save(ctx, user); err != nil {
			return err
		}
		if err := s.tokens.RevokeAllForUser(ctx, user.ID, now); err != nil {
			return err
		}
		actor := models.Actor{ID: user.ID, Role: user.Role}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "user.password_reset", EntityType: "user", EntityID: user.ID.String()})
	})
	if err != nil {
		return utils.AsAppError(err)
	}
	return nil
}

// EnsureAdmin creates the first platform admin if no user has that email. Used at startup
// when SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD are set. Existing users are left untouched.
func (s *AuthService) EnsureAdmin(ctx context.Context, name, email, password string) (created bool, err error) {
	if _, err := s.users.GetByEmail(ctx, email); err == nil {
		return false, nil
	} else if !errors.Is(err, repositories.ErrNotFound) {
		return false, err
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return false, err
	}
	user := &models.User{Name: name, Email: strings.ToLower(email), PasswordHash: hash, Role: models.RolePlatformAdmin, IsActive: true}
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.users.Create(ctx, user); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Action: "user.seed_admin", EntityType: "user", EntityID: user.ID.String()})
	})
	return err == nil, err
}
