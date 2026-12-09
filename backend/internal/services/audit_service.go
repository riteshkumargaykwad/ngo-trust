package services

import (
	"context"
	"encoding/json"

	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

// AuditEntry describes one state-changing action (FR-7.1).
// Before and After must be small, curated maps or structs. Never put password hashes,
// tokens or file contents in them.
type AuditEntry struct {
	Actor      *models.Actor // nil for system actions
	Action     string        // e.g. "ngo.approve"
	EntityType string        // e.g. "ngo"
	EntityID   string
	Before     any
	After      any
}

// AuditService writes the audit trail. It is called inside the same transaction as the
// action it records, so an action can never succeed without its audit row (the hash chain
// that makes tampering detectable arrives in Phase 6).
type AuditService struct {
	repo repositories.AuditLogRepository
}

func NewAuditService(repo repositories.AuditLogRepository) *AuditService {
	return &AuditService{repo: repo}
}

// Record appends an audit row. The caller's IP is read from the context.
func (s *AuditService) Record(ctx context.Context, e AuditEntry) error {
	row := &models.AuditLog{Action: e.Action, EntityType: e.EntityType}
	if e.EntityID != "" {
		id := e.EntityID
		row.EntityID = &id
	}
	if e.Actor != nil {
		aid := e.Actor.ID
		role := e.Actor.Role
		row.ActorID, row.ActorRole = &aid, &role
	}
	if ip := utils.ClientIP(ctx); ip != "" {
		row.IP = &ip
	}
	var err error
	if row.BeforeJSON, err = toJSON(e.Before); err != nil {
		return err
	}
	if row.AfterJSON, err = toJSON(e.After); err != nil {
		return err
	}
	return s.repo.Create(ctx, row)
}

func toJSON(v any) (*string, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	s := string(b)
	return &s, nil
}
