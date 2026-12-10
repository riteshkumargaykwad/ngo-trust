package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

const (
	maxTiers           = 10
	defaultMinDonation = "100.00"
	dateLayout         = "2006-01-02"
)

// TierInput is one donation tier as sent by the client.
type TierInput struct {
	Label      string
	Amount     string
	ImpactText string
}

// CampaignInput is the create or edit payload (FR-3.1, FR-3.3). Money values are strings.
type CampaignInput struct {
	Title       string
	Description string
	CategoryID  string
	Target      string
	MinDonation string
	EndDate     string
	Tiers       []TierInput
}

// ListQuery is a public campaign search (FR-3.4).
type ListQuery struct {
	Query, Category, Status, MinTarget, MaxTarget, Sort string
	Page                                                utils.Page
}

// CampaignPage is one page of a campaign list.
type CampaignPage struct {
	Items []models.Campaign
	Total int64
}

// CampaignService implements M3: campaigns, tiers, publishing and browsing.
type CampaignService struct {
	campaigns  repositories.CampaignRepository
	ngos       repositories.NGORepository
	categories repositories.CategoryRepository
	audit      *AuditService
	tx         repositories.Transactor
	files      *FileService
	now        func() time.Time
}

func NewCampaignService(campaigns repositories.CampaignRepository, ngos repositories.NGORepository,
	categories repositories.CategoryRepository, audit *AuditService, tx repositories.Transactor, files *FileService) *CampaignService {
	return &CampaignService{campaigns: campaigns, ngos: ngos, categories: categories, audit: audit, tx: tx, files: files, now: time.Now}
}

// SetClock replaces the clock (tests).
func (s *CampaignService) SetClock(now func() time.Time) { s.now = now }

func (s *CampaignService) today() time.Time {
	n := s.now().UTC()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// parsed is a validated CampaignInput.
type parsed struct {
	title, description string
	categoryID         uuid.UUID
	target, minDonate  decimal.Decimal
	endDate            time.Time
	tiers              []models.DonationTier
}

// parse validates the payload and returns typed values, or field errors.
func (s *CampaignService) parse(ctx context.Context, in CampaignInput) (*parsed, error) {
	var c utils.Collector
	p := &parsed{title: strings.TrimSpace(in.Title), description: strings.TrimSpace(in.Description)}

	if c.Required("title", p.title) {
		c.MaxLen("title", p.title, 120)
	}
	if len([]rune(p.description)) < 10 {
		c.Add("description", "must be at least 10 characters")
	}
	c.MaxLen("description", p.description, 5000)

	if id, err := uuid.Parse(strings.TrimSpace(in.CategoryID)); err != nil {
		c.Add("category_id", "is required")
	} else if _, err := s.categories.GetByID(ctx, id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			c.Add("category_id", "does not exist")
		} else {
			return nil, utils.Internal(err)
		}
	} else {
		p.categoryID = id
	}

	if t, err := utils.ParseMoney(strings.TrimSpace(in.Target)); err != nil {
		c.Add("target_amount", "must be an amount like 100000.00")
	} else if !t.IsPositive() {
		c.Add("target_amount", "must be greater than zero")
	} else {
		p.target = t
	}

	minStr := strings.TrimSpace(in.MinDonation)
	if minStr == "" {
		minStr = defaultMinDonation
	}
	if m, err := utils.ParseMoney(minStr); err != nil {
		c.Add("min_donation", "must be an amount like 100.00")
	} else if !m.IsPositive() {
		c.Add("min_donation", "must be greater than zero")
	} else {
		p.minDonate = m
		if !p.target.IsZero() && m.GreaterThan(p.target) {
			c.Add("min_donation", "cannot be more than the target amount")
		}
	}

	if d, err := time.Parse(dateLayout, strings.TrimSpace(in.EndDate)); err != nil {
		c.Add("end_date", "must be a date like 2026-12-31")
	} else {
		p.endDate = d
	}

	if len(in.Tiers) > maxTiers {
		c.Add("tiers", fmt.Sprintf("can have at most %d tiers", maxTiers))
	} else {
		for i, t := range in.Tiers {
			label := strings.TrimSpace(t.Label)
			field := fmt.Sprintf("tiers[%d]", i)
			if label == "" || len([]rune(label)) > 60 {
				c.Add(field+".label", "is required (up to 60 characters)")
			}
			amt, err := utils.ParseMoney(strings.TrimSpace(t.Amount))
			if err != nil || !amt.IsPositive() {
				c.Add(field+".amount", "must be an amount greater than zero")
			}
			impact := strings.TrimSpace(t.ImpactText)
			if len([]rune(impact)) > 200 {
				c.Add(field+".impact_text", "must be at most 200 characters")
			}
			tier := models.DonationTier{Label: label, Amount: amt, SortOrder: i}
			if impact != "" {
				tier.ImpactText = &impact
			}
			p.tiers = append(p.tiers, tier)
		}
	}
	if err := c.Err(); err != nil {
		return nil, err
	}
	return p, nil
}

// verifiedNGO returns the actor's NGO, which must be verified to host campaigns.
func (s *CampaignService) verifiedNGO(ctx context.Context, actor models.Actor) (*models.NGO, error) {
	if !actor.IsNGOAdmin() {
		return nil, utils.Forbidden("Only NGO administrators can manage campaigns.")
	}
	n, err := s.ngos.GetByOwner(ctx, actor.ID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.Forbidden("Register your NGO first. Campaigns can be created once it is verified.")
		}
		return nil, utils.Internal(err)
	}
	if n.Status != models.NGOVerified {
		return nil, utils.Forbidden("Your NGO must be verified before you can create campaigns.")
	}
	return n, nil
}

// Create makes a draft campaign for the actor's verified NGO (FR-3.1, FR-3.2).
func (s *CampaignService) Create(ctx context.Context, actor models.Actor, in CampaignInput) (*models.Campaign, error) {
	ngo, err := s.verifiedNGO(ctx, actor)
	if err != nil {
		return nil, err
	}
	p, err := s.parse(ctx, in)
	if err != nil {
		return nil, err
	}
	if p.endDate.Before(s.today()) {
		return nil, utils.FieldValidation("end_date", "cannot be in the past")
	}
	c := &models.Campaign{
		NGOID: ngo.ID, CategoryID: p.categoryID, Title: p.title, Description: p.description,
		TargetAmount: p.target, RaisedAmount: decimal.Zero, MinDonation: p.minDonate,
		StartDate: s.today(), EndDate: p.endDate, Status: models.CampaignDraft, Tiers: p.tiers,
	}
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.campaigns.Create(ctx, c); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "campaign.create", EntityType: "campaign",
			EntityID: c.ID.String(), After: map[string]any{"title": c.Title, "target_amount": utils.FormatMoney(c.TargetAmount), "status": c.Status}})
	})
	if err != nil {
		var ce *repositories.CheckError
		if errors.As(err, &ce) && strings.Contains(ce.Message, "TN_NGO_NOT_VERIFIED") {
			return nil, utils.Forbidden("Your NGO must be verified before you can create campaigns.")
		}
		return nil, utils.AsAppError(err)
	}
	return s.campaigns.GetByID(ctx, c.ID)
}

// ownedCampaign loads a campaign and checks that the actor's NGO hosts it.
func (s *CampaignService) ownedCampaign(ctx context.Context, actor models.Actor, id uuid.UUID) (*models.Campaign, error) {
	c, err := s.campaigns.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("We could not find that campaign.")
		}
		return nil, utils.Internal(err)
	}
	if !actor.IsNGOAdmin() || c.NGO == nil || c.NGO.OwnerUserID != actor.ID {
		if c.Status == models.CampaignDraft && !actor.IsAdmin() {
			return nil, utils.NotFound("We could not find that campaign.") // hide other NGOs' drafts
		}
		return nil, utils.Forbidden("You can only manage your own campaigns.")
	}
	return c, nil
}

func sameTiers(existing, incoming []models.DonationTier) bool {
	if len(existing) != len(incoming) {
		return false
	}
	for i := range existing {
		a, b := existing[i], incoming[i]
		ai, bi := "", ""
		if a.ImpactText != nil {
			ai = *a.ImpactText
		}
		if b.ImpactText != nil {
			bi = *b.ImpactText
		}
		if a.Label != b.Label || !a.Amount.Equal(b.Amount) || ai != bi {
			return false
		}
	}
	return true
}

// Update edits a campaign (FR-3.3). Drafts are fully editable. Active campaigns keep their tiers,
// and the target can never go below the amount already raised. Closed campaigns are read-only.
func (s *CampaignService) Update(ctx context.Context, actor models.Actor, id uuid.UUID, in CampaignInput) (*models.Campaign, error) {
	c, err := s.ownedCampaign(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if c.Status != models.CampaignDraft && c.Status != models.CampaignActive {
		return nil, utils.Conflict("Completed or closed campaigns cannot be edited.")
	}
	p, err := s.parse(ctx, in)
	if err != nil {
		return nil, err
	}
	var extra utils.Collector
	if p.target.LessThan(c.RaisedAmount) {
		extra.Add("target_amount", fmt.Sprintf("cannot be lower than the amount already raised (%s)", utils.FormatMoney(c.RaisedAmount)))
	}
	if !p.endDate.Equal(c.EndDate) && p.endDate.Before(s.today()) {
		extra.Add("end_date", "cannot be in the past")
	}
	if c.Status == models.CampaignActive && !sameTiers(c.Tiers, p.tiers) {
		extra.Add("tiers", "can only be changed while the campaign is a draft")
	}
	if err := extra.Err(); err != nil {
		return nil, err
	}

	before := map[string]any{"title": c.Title, "target_amount": utils.FormatMoney(c.TargetAmount)}
	c.Title, c.Description, c.CategoryID = p.title, p.description, p.categoryID
	c.TargetAmount, c.MinDonation, c.EndDate = p.target, p.minDonate, p.endDate
	status := c.Status
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.campaigns.Save(ctx, c); err != nil {
			return err
		}
		if status == models.CampaignDraft {
			if err := s.campaigns.ReplaceTiers(ctx, c.ID, p.tiers); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "campaign.update", EntityType: "campaign", EntityID: c.ID.String(),
			Before: before, After: map[string]any{"title": c.Title, "target_amount": utils.FormatMoney(c.TargetAmount)}})
	})
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	return s.campaigns.GetByID(ctx, id)
}

// Publish moves a draft to active so the public can see and fund it (FR-3.2).
func (s *CampaignService) Publish(ctx context.Context, actor models.Actor, id uuid.UUID) (*models.Campaign, error) {
	c, err := s.ownedCampaign(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if c.Status != models.CampaignDraft {
		return nil, utils.Conflict("Only draft campaigns can be published. This campaign is " + c.Status + ".")
	}
	if c.NGO == nil || c.NGO.Status != models.NGOVerified {
		return nil, utils.Forbidden("Your NGO must be verified before you can publish campaigns.")
	}
	var chk utils.Collector
	if len(c.Tiers) == 0 {
		chk.Add("tiers", "needs at least one donation tier before publishing")
	}
	if c.EndDate.Before(s.today()) {
		chk.Add("end_date", "is in the past; choose a later date before publishing")
	}
	if err := chk.Err(); err != nil {
		return nil, err
	}
	now := s.now()
	c.Status, c.PublishedAt = models.CampaignActive, &now
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.campaigns.Save(ctx, c); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "campaign.publish", EntityType: "campaign", EntityID: c.ID.String(),
			Before: map[string]any{"status": models.CampaignDraft}, After: map[string]any{"status": models.CampaignActive}})
	})
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	return s.campaigns.GetByID(ctx, id)
}

// UploadCover stores a cover image and links it to the campaign.
func (s *CampaignService) UploadCover(ctx context.Context, actor models.Actor, id uuid.UUID, data []byte) (*models.Campaign, error) {
	c, err := s.ownedCampaign(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if c.Status != models.CampaignDraft && c.Status != models.CampaignActive {
		return nil, utils.Conflict("Completed or closed campaigns cannot be edited.")
	}
	stored, err := s.files.Store(ctx, "covers", data, true)
	if err != nil {
		return nil, err
	}
	url := "/api/v1/files/" + stored.Key
	c.CoverURL = &url
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.campaigns.Save(ctx, c); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "campaign.cover_upload", EntityType: "campaign",
			EntityID: c.ID.String(), After: map[string]any{"sha256": stored.SHA256}})
	})
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	return s.campaigns.GetByID(ctx, id)
}

// Get returns one campaign. Drafts are visible only to the owning NGO admin and to platform admins.
func (s *CampaignService) Get(ctx context.Context, viewer *models.Actor, id uuid.UUID) (*models.Campaign, error) {
	c, err := s.campaigns.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("We could not find that campaign.")
		}
		return nil, utils.Internal(err)
	}
	if c.Status == models.CampaignDraft {
		owner := viewer != nil && viewer.IsNGOAdmin() && c.NGO != nil && c.NGO.OwnerUserID == viewer.ID
		if !owner && !(viewer != nil && viewer.IsAdmin()) {
			return nil, utils.NotFound("We could not find that campaign.")
		}
	}
	return c, nil
}

var validSorts = map[string]bool{"": true, repositories.SortNewest: true, repositories.SortEndingSoon: true, repositories.SortMostFunded: true}

// List searches public campaigns (FR-3.4). Drafts are never listed here. The default status is active.
func (s *CampaignService) List(ctx context.Context, q ListQuery) (*CampaignPage, error) {
	var c utils.Collector
	status := q.Status
	if status == "" {
		status = models.CampaignActive
	}
	switch status {
	case models.CampaignActive, models.CampaignCompleted, models.CampaignClosed:
	default:
		c.Add("status", "must be active, completed or closed")
	}
	if !validSorts[q.Sort] {
		c.Add("sort", "must be newest, ending_soon or most_funded")
	}
	f := repositories.CampaignFilter{Query: q.Query, CategorySlug: q.Category, Status: status, Sort: q.Sort, Page: q.Page}
	if q.MinTarget != "" {
		if d, err := utils.ParseMoney(q.MinTarget); err != nil {
			c.Add("min_target", "must be an amount like 5000.00")
		} else {
			f.MinTarget = &d
		}
	}
	if q.MaxTarget != "" {
		if d, err := utils.ParseMoney(q.MaxTarget); err != nil {
			c.Add("max_target", "must be an amount like 500000.00")
		} else {
			f.MaxTarget = &d
		}
	}
	if f.MinTarget != nil && f.MaxTarget != nil && f.MinTarget.GreaterThan(*f.MaxTarget) {
		c.Add("min_target", "cannot be more than max_target")
	}
	if err := c.Err(); err != nil {
		return nil, err
	}
	items, total, err := s.campaigns.List(ctx, f)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &CampaignPage{Items: items, Total: total}, nil
}

// ListMine returns every campaign of the actor's NGO, drafts included.
func (s *CampaignService) ListMine(ctx context.Context, actor models.Actor, page utils.Page) (*CampaignPage, error) {
	if !actor.IsNGOAdmin() {
		return nil, utils.Forbidden("Only NGO administrators have campaigns.")
	}
	ngo, err := s.ngos.GetByOwner(ctx, actor.ID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return &CampaignPage{}, nil
		}
		return nil, utils.Internal(err)
	}
	items, total, err := s.campaigns.List(ctx, repositories.CampaignFilter{NGOID: &ngo.ID, Sort: repositories.SortNewest, Page: page})
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &CampaignPage{Items: items, Total: total}, nil
}

// AdminList is the platform admin's view of every campaign, drafts included. An empty status means all.
func (s *CampaignService) AdminList(ctx context.Context, actor models.Actor, q ListQuery) (*CampaignPage, error) {
	if !actor.IsAdmin() {
		return nil, utils.Forbidden("")
	}
	switch q.Status {
	case "", models.CampaignDraft, models.CampaignActive, models.CampaignCompleted, models.CampaignClosed:
	default:
		return nil, utils.FieldValidation("status", "must be draft, active, completed or closed")
	}
	if !validSorts[q.Sort] {
		return nil, utils.FieldValidation("sort", "must be newest, ending_soon or most_funded")
	}
	f := repositories.CampaignFilter{Query: q.Query, CategorySlug: q.Category, Status: q.Status, Sort: q.Sort, Page: q.Page}
	items, total, err := s.campaigns.List(ctx, f)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &CampaignPage{Items: items, Total: total}, nil
}
