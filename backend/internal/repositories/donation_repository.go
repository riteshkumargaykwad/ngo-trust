package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DonationRepository is the data access contract for donations.
type DonationRepository interface {
	Create(ctx context.Context, d *models.Donation) error
	// GetByID loads a donation with its campaign (and NGO), donor and allocations.
	GetByID(ctx context.Context, id uuid.UUID) (*models.Donation, error)
	// GetByIDForUpdate locks the row until the transaction ends (no associations).
	GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*models.Donation, error)
	GetByOrderID(ctx context.Context, orderID string) (*models.Donation, error)
	Save(ctx context.Context, d *models.Donation) error
	ListByDonor(ctx context.Context, donorID uuid.UUID, page utils.Page) ([]models.Donation, int64, error)
	// ListAll is the admin view: every donation, optionally of one status, newest first.
	ListAll(ctx context.Context, status string, page utils.Page) ([]models.Donation, int64, error)
	// ListRecentByNGO returns the latest successful donations to an NGO's campaigns.
	ListRecentByNGO(ctx context.Context, ngoID uuid.UUID, limit int) ([]models.Donation, error)
	// NextReceiptNo returns the next number of the gap-free-per-year receipt sequence.
	NextReceiptNo(ctx context.Context) (string, error)
}

type GormDonationRepository struct{ db *gorm.DB }

func NewDonationRepository(db *gorm.DB) *GormDonationRepository {
	return &GormDonationRepository{db: db}
}

func (r *GormDonationRepository) Create(ctx context.Context, d *models.Donation) error {
	return wrap(conn(ctx, r.db).Omit(clause.Associations).Create(d).Error)
}

func (r *GormDonationRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Donation, error) {
	var d models.Donation
	err := conn(ctx, r.db).
		Preload("Campaign").Preload("Campaign.NGO").Preload("Donor").
		Preload("Allocations", func(db *gorm.DB) *gorm.DB { return db.Order("created_at ASC, id ASC") }).
		First(&d, "donations.id = ?", id).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &d, nil
}

func (r *GormDonationRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*models.Donation, error) {
	var d models.Donation
	err := conn(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).First(&d, "id = ?", id).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &d, nil
}

func (r *GormDonationRepository) GetByOrderID(ctx context.Context, orderID string) (*models.Donation, error) {
	var d models.Donation
	if err := conn(ctx, r.db).First(&d, "gateway_order_id = ?", orderID).Error; err != nil {
		return nil, wrap(err)
	}
	return &d, nil
}

func (r *GormDonationRepository) Save(ctx context.Context, d *models.Donation) error {
	return wrap(conn(ctx, r.db).Omit(clause.Associations).Save(d).Error)
}

func (r *GormDonationRepository) ListByDonor(ctx context.Context, donorID uuid.UUID, page utils.Page) ([]models.Donation, int64, error) {
	q := conn(ctx, r.db).Model(&models.Donation{}).Where("donor_id = ?", donorID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, wrap(err)
	}
	var out []models.Donation
	err := q.Preload("Campaign").Preload("Campaign.NGO").
		Order("created_at DESC, id DESC").Limit(page.Limit).Offset(page.Offset()).Find(&out).Error
	if err != nil {
		return nil, 0, wrap(err)
	}
	return out, total, nil
}

func (r *GormDonationRepository) NextReceiptNo(ctx context.Context) (string, error) {
	var no string
	if err := conn(ctx, r.db).Raw("SELECT next_receipt_no()").Scan(&no).Error; err != nil {
		return "", wrap(err)
	}
	return no, nil
}

func (r *GormDonationRepository) ListAll(ctx context.Context, status string, page utils.Page) ([]models.Donation, int64, error) {
	q := conn(ctx, r.db).Model(&models.Donation{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, wrap(err)
	}
	var out []models.Donation
	err := q.Preload("Campaign").Preload("Donor").
		Order("created_at DESC, id DESC").Limit(page.Limit).Offset(page.Offset()).Find(&out).Error
	if err != nil {
		return nil, 0, wrap(err)
	}
	return out, total, nil
}

func (r *GormDonationRepository) ListRecentByNGO(ctx context.Context, ngoID uuid.UUID, limit int) ([]models.Donation, error) {
	var out []models.Donation
	err := conn(ctx, r.db).Preload("Campaign").Preload("Donor").
		Joins("JOIN campaigns ON campaigns.id = donations.campaign_id").
		Where("campaigns.ngo_id = ? AND donations.status = ?", ngoID, models.DonationSuccess).
		Order("donations.paid_at DESC, donations.id DESC").Limit(limit).Find(&out).Error
	return out, wrap(err)
}
