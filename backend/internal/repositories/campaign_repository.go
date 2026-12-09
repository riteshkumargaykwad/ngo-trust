package repositories

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Sort options for campaign lists (FR-3.4).
const (
	SortNewest     = "newest"
	SortEndingSoon = "ending_soon"
	SortMostFunded = "most_funded"
)

// CampaignFilter describes a campaign list query. Zero values mean "no filter".
type CampaignFilter struct {
	Query        string // matches title or description, case-insensitive
	CategorySlug string
	Status       string // empty = every status
	MinTarget    *decimal.Decimal
	MaxTarget    *decimal.Decimal
	NGOID        *uuid.UUID
	Sort         string
	Page         utils.Page
}

// CampaignRepository is the data access contract for campaigns and their tiers.
type CampaignRepository interface {
	Create(ctx context.Context, c *models.Campaign) error // inserts the campaign and c.Tiers
	GetByID(ctx context.Context, id uuid.UUID) (*models.Campaign, error)
	Save(ctx context.Context, c *models.Campaign) error // never touches tiers
	ReplaceTiers(ctx context.Context, campaignID uuid.UUID, tiers []models.DonationTier) error
	List(ctx context.Context, f CampaignFilter) ([]models.Campaign, int64, error)
}

type GormCampaignRepository struct{ db *gorm.DB }

func NewCampaignRepository(db *gorm.DB) *GormCampaignRepository {
	return &GormCampaignRepository{db: db}
}

func (r *GormCampaignRepository) Create(ctx context.Context, c *models.Campaign) error {
	return wrap(conn(ctx, r.db).Omit("NGO", "Category").Create(c).Error)
}

func (r *GormCampaignRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Campaign, error) {
	var c models.Campaign
	err := conn(ctx, r.db).
		Preload("NGO").Preload("Category").
		Preload("Tiers", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order ASC, amount ASC") }).
		First(&c, "id = ?", id).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &c, nil
}

func (r *GormCampaignRepository) Save(ctx context.Context, c *models.Campaign) error {
	return wrap(conn(ctx, r.db).Omit(clause.Associations).Save(c).Error)
}

func (r *GormCampaignRepository) ReplaceTiers(ctx context.Context, campaignID uuid.UUID, tiers []models.DonationTier) error {
	db := conn(ctx, r.db)
	if err := db.Where("campaign_id = ?", campaignID).Delete(&models.DonationTier{}).Error; err != nil {
		return wrap(err)
	}
	if len(tiers) == 0 {
		return nil
	}
	for i := range tiers {
		tiers[i].CampaignID = campaignID
	}
	return wrap(db.Create(&tiers).Error)
}

// escapeLike makes user text safe inside ILIKE ... ESCAPE '\'.
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	return strings.ReplaceAll(s, `_`, `\_`)
}

func (r *GormCampaignRepository) List(ctx context.Context, f CampaignFilter) ([]models.Campaign, int64, error) {
	q := conn(ctx, r.db).Model(&models.Campaign{})
	if f.Status != "" {
		q = q.Where("campaigns.status = ?", f.Status)
	}
	if f.NGOID != nil {
		q = q.Where("campaigns.ngo_id = ?", *f.NGOID)
	}
	if f.CategorySlug != "" {
		q = q.Where("campaigns.category_id IN (SELECT id FROM categories WHERE slug = ?)", f.CategorySlug)
	}
	if t := strings.TrimSpace(f.Query); t != "" {
		like := "%" + escapeLike(t) + "%"
		q = q.Where(`(campaigns.title ILIKE ? ESCAPE '\' OR campaigns.description ILIKE ? ESCAPE '\')`, like, like)
	}
	if f.MinTarget != nil {
		q = q.Where("campaigns.target_amount >= ?", *f.MinTarget)
	}
	if f.MaxTarget != nil {
		q = q.Where("campaigns.target_amount <= ?", *f.MaxTarget)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, wrap(err)
	}

	var order string
	switch f.Sort {
	case SortEndingSoon:
		order = "campaigns.end_date ASC, campaigns.created_at DESC"
	case SortMostFunded:
		order = "campaigns.raised_amount DESC, campaigns.created_at DESC"
	default:
		order = "campaigns.published_at DESC NULLS LAST, campaigns.created_at DESC"
	}

	var out []models.Campaign
	err := q.Preload("NGO").Preload("Category").
		Order(order).Limit(f.Page.Limit).Offset(f.Page.Offset()).Find(&out).Error
	if err != nil {
		return nil, 0, wrap(err)
	}
	return out, total, nil
}
