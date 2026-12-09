package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/providers/storage"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

const maxNGODocuments = 10

// NGOInput is the registration data for an NGO (FR-2.1). Empty optional fields mean "not given".
type NGOInput struct {
	Name           string
	RegistrationNo string
	Tax80gNo       string
	Description    string
	Address        string
	City           string
	State          string
	Website        string
}

// Validate checks field rules and returns field errors.
func (in *NGOInput) Validate() error {
	var c utils.Collector
	in.Name, in.RegistrationNo = strings.TrimSpace(in.Name), strings.TrimSpace(in.RegistrationNo)
	in.Tax80gNo, in.Description = strings.TrimSpace(in.Tax80gNo), strings.TrimSpace(in.Description)
	in.Address, in.City = strings.TrimSpace(in.Address), strings.TrimSpace(in.City)
	in.State, in.Website = strings.TrimSpace(in.State), strings.TrimSpace(in.Website)

	if c.Required("name", in.Name) {
		c.MaxLen("name", in.Name, 150)
	}
	if c.Required("registration_no", in.RegistrationNo) {
		c.MaxLen("registration_no", in.RegistrationNo, 50)
	}
	c.MaxLen("tax_80g_no", in.Tax80gNo, 50)
	c.MaxLen("description", in.Description, 2000)
	c.MaxLen("address", in.Address, 300)
	c.MaxLen("city", in.City, 80)
	c.MaxLen("state", in.State, 80)
	if in.Website != "" {
		u, err := url.Parse(in.Website)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			c.Add("website", "must be a full web address starting with http:// or https://")
		}
	}
	return c.Err()
}

func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// NGOService implements M2: registration, documents and admin verification.
type NGOService struct {
	ngos   repositories.NGORepository
	users  repositories.UserRepository
	outbox repositories.OutboxRepository
	audit  *AuditService
	tx     repositories.Transactor
	files  *FileService
	now    func() time.Time
}

func NewNGOService(ngos repositories.NGORepository, users repositories.UserRepository,
	outbox repositories.OutboxRepository, audit *AuditService, tx repositories.Transactor, files *FileService) *NGOService {
	return &NGOService{ngos: ngos, users: users, outbox: outbox, audit: audit, tx: tx, files: files, now: time.Now}
}

func mapNGOWriteError(err error) error {
	var dup *repositories.DuplicateError
	if errors.As(err, &dup) {
		if strings.Contains(dup.Constraint, "owner") {
			return utils.Conflict("You have already registered an NGO.")
		}
		return utils.Conflict("An NGO with this registration number is already registered.")
	}
	return utils.AsAppError(err)
}

// Create registers an NGO for the signed-in NGO admin. It starts as pending (FR-2.1).
func (s *NGOService) Create(ctx context.Context, actor models.Actor, in NGOInput) (*models.NGO, error) {
	if !actor.IsNGOAdmin() {
		return nil, utils.Forbidden("Only NGO administrators can register an NGO.")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	n := &models.NGO{
		OwnerUserID: actor.ID, Name: in.Name, RegistrationNo: in.RegistrationNo, Tax80gNo: opt(in.Tax80gNo),
		Description: opt(in.Description), Address: opt(in.Address), City: opt(in.City), State: opt(in.State),
		Website: opt(in.Website), Status: models.NGOPending,
	}
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.ngos.Create(ctx, n); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "ngo.create", EntityType: "ngo",
			EntityID: n.ID.String(), After: map[string]any{"name": n.Name, "status": n.Status}})
	})
	if err != nil {
		return nil, mapNGOWriteError(err)
	}
	return s.ngos.GetByID(ctx, n.ID)
}

func isOwnerOrAdmin(a models.Actor, n *models.NGO) bool { return a.IsAdmin() || n.OwnerUserID == a.ID }

func (s *NGOService) load(ctx context.Context, id uuid.UUID) (*models.NGO, error) {
	n, err := s.ngos.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("We could not find that NGO.")
		}
		return nil, utils.Internal(err)
	}
	return n, nil
}

// Get returns an NGO. Anyone can see a verified NGO; others are visible only to their owner and to
// admins. The second result says whether private details (documents, review note) may be shown.
func (s *NGOService) Get(ctx context.Context, viewer *models.Actor, id uuid.UUID) (*models.NGO, bool, error) {
	n, err := s.load(ctx, id)
	if err != nil {
		return nil, false, err
	}
	private := viewer != nil && isOwnerOrAdmin(*viewer, n)
	if n.Status != models.NGOVerified && !private {
		return nil, false, utils.NotFound("We could not find that NGO.")
	}
	return n, private, nil
}

// GetMine returns the NGO owned by the signed-in NGO admin.
func (s *NGOService) GetMine(ctx context.Context, actor models.Actor) (*models.NGO, error) {
	n, err := s.ngos.GetByOwner(ctx, actor.ID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("You have not registered an NGO yet.")
		}
		return nil, utils.Internal(err)
	}
	return n, nil
}

// Update lets the owner correct the details of a pending or rejected NGO. Editing a rejected
// NGO sends it back to pending for another review (FR-2.7).
func (s *NGOService) Update(ctx context.Context, actor models.Actor, id uuid.UUID, in NGOInput) (*models.NGO, error) {
	n, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	if n.OwnerUserID != actor.ID {
		return nil, utils.Forbidden("You can only edit your own NGO.")
	}
	if n.Status != models.NGOPending && n.Status != models.NGORejected {
		return nil, utils.Conflict("Verified NGOs cannot change their registration details. Please contact an administrator.")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	before := map[string]any{"name": n.Name, "status": n.Status}
	action := "ngo.update"
	if n.Status == models.NGORejected {
		action = "ngo.resubmit"
		n.Status, n.ReviewNote, n.ReviewedBy, n.ReviewedAt = models.NGOPending, nil, nil, nil
	}
	n.Name, n.RegistrationNo, n.Tax80gNo = in.Name, in.RegistrationNo, opt(in.Tax80gNo)
	n.Description, n.Address, n.City, n.State, n.Website = opt(in.Description), opt(in.Address), opt(in.City), opt(in.State), opt(in.Website)

	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.ngos.Save(ctx, n); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: action, EntityType: "ngo", EntityID: n.ID.String(),
			Before: before, After: map[string]any{"name": n.Name, "status": n.Status}})
	})
	if err != nil {
		return nil, mapNGOWriteError(err)
	}
	return s.load(ctx, id)
}

// AddDocument stores a registration document (FR-2.2). The file type is decided from its bytes
// and the SHA-256 is stored for integrity.
func (s *NGOService) AddDocument(ctx context.Context, actor models.Actor, ngoID uuid.UUID, docType, originalName string, data []byte) (*models.NGODocument, error) {
	n, err := s.load(ctx, ngoID)
	if err != nil {
		return nil, err
	}
	if n.OwnerUserID != actor.ID {
		return nil, utils.Forbidden("You can only upload documents for your own NGO.")
	}
	if n.Status != models.NGOPending && n.Status != models.NGORejected {
		return nil, utils.Conflict("Documents can only be added while the NGO is pending or rejected.")
	}
	if !models.IsValidNGODocumentType(docType) {
		return nil, utils.FieldValidation("doc_type", "must be one of: "+strings.Join(models.NGODocumentTypes, ", "))
	}
	count, err := s.ngos.CountDocuments(ctx, ngoID)
	if err != nil {
		return nil, utils.Internal(err)
	}
	if count >= maxNGODocuments {
		return nil, utils.Conflict("You can upload at most 10 documents.")
	}
	stored, err := s.files.Store(ctx, "ngo-documents", data, false)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(originalName)
	if len(name) > 150 {
		name = name[:150]
	}
	if name == "" {
		name = "document"
	}
	doc := &models.NGODocument{NGOID: ngoID, DocType: docType, FileName: name, FileURL: stored.Key,
		SHA256: stored.SHA256, Mime: stored.MIME, SizeBytes: stored.Size, UploadedAt: s.now()}
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.ngos.AddDocument(ctx, doc); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "ngo.document_upload", EntityType: "ngo", EntityID: ngoID.String(),
			After: map[string]any{"doc_type": docType, "sha256": doc.SHA256, "size_bytes": doc.SizeBytes}})
	})
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	return doc, nil
}

// OpenDocument lets the NGO owner and admins download a document.
func (s *NGOService) OpenDocument(ctx context.Context, actor models.Actor, docID uuid.UUID) (*models.NGODocument, storage.Opened, error) {
	doc, err := s.ngos.GetDocument(ctx, docID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, storage.Opened{}, utils.NotFound("We could not find that document.")
		}
		return nil, storage.Opened{}, utils.Internal(err)
	}
	n, err := s.load(ctx, doc.NGOID)
	if err != nil {
		return nil, storage.Opened{}, err
	}
	if !isOwnerOrAdmin(actor, n) {
		return nil, storage.Opened{}, utils.Forbidden("")
	}
	opened, err := s.files.Open(ctx, doc.FileURL)
	if err != nil {
		return nil, storage.Opened{}, err
	}
	return doc, opened, nil
}

// ListForAdmin returns NGOs by status for the review queue (FR-2.3).
func (s *NGOService) ListForAdmin(ctx context.Context, status string, page utils.Page) ([]models.NGO, int64, error) {
	if status == "" {
		status = models.NGOPending
	}
	switch status {
	case models.NGOPending, models.NGOVerified, models.NGORejected, models.NGOSuspended:
	default:
		return nil, 0, utils.FieldValidation("status", "must be pending, verified, rejected or suspended")
	}
	list, total, err := s.ngos.List(ctx, status, page)
	if err != nil {
		return nil, 0, utils.Internal(err)
	}
	return list, total, nil
}

// Approve verifies a pending NGO (FR-2.4). It writes an audit row and queues an email.
func (s *NGOService) Approve(ctx context.Context, actor models.Actor, id uuid.UUID) (*models.NGO, error) {
	return s.review(ctx, actor, id, true, "")
}

// Reject turns down a pending NGO. A written reason is mandatory (FR-2.5).
func (s *NGOService) Reject(ctx context.Context, actor models.Actor, id uuid.UUID, reason string) (*models.NGO, error) {
	reason = strings.TrimSpace(reason)
	var c utils.Collector
	if c.Required("reason", reason) {
		if len([]rune(reason)) < 3 {
			c.Add("reason", "must be at least 3 characters")
		}
		c.MaxLen("reason", reason, 500)
	}
	if err := c.Err(); err != nil {
		return nil, err
	}
	return s.review(ctx, actor, id, false, reason)
}

func (s *NGOService) review(ctx context.Context, actor models.Actor, id uuid.UUID, approve bool, reason string) (*models.NGO, error) {
	if !actor.IsAdmin() {
		return nil, utils.Forbidden("Only platform administrators can review NGOs.")
	}
	n, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	if n.Status != models.NGOPending {
		return nil, utils.Conflict("Only pending NGOs can be reviewed. This NGO is " + n.Status + ".")
	}
	owner, err := s.users.GetByID(ctx, n.OwnerUserID)
	if err != nil {
		return nil, utils.Internal(err)
	}
	now := s.now()
	before := map[string]any{"status": n.Status}
	n.ReviewedBy, n.ReviewedAt = &actor.ID, &now
	action, template := "ngo.reject", "ngo_rejected"
	after := map[string]any{"status": models.NGORejected, "reason": reason}
	if approve {
		action, template = "ngo.approve", "ngo_approved"
		n.Status, n.VerifiedAt, n.ReviewNote = models.NGOVerified, &now, nil
		after = map[string]any{"status": models.NGOVerified}
	} else {
		n.Status, n.ReviewNote = models.NGORejected, &reason
	}
	payload, _ := json.Marshal(map[string]string{"name": n.Name, "reason": reason})

	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.ngos.Save(ctx, n); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: action, EntityType: "ngo",
			EntityID: n.ID.String(), Before: before, After: after}); err != nil {
			return err
		}
		return s.outbox.Create(ctx, &models.EmailOutbox{ToEmail: owner.Email, Template: template,
			Payload: string(payload), Status: "pending", NextAttemptAt: now})
	})
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	return s.load(ctx, id)
}
