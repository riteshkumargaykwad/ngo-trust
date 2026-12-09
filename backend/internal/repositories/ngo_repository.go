package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// NGORepository is the data access contract for NGOs and their documents.
type NGORepository interface {
	Create(ctx context.Context, n *models.NGO) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.NGO, error) // with documents
	GetByOwner(ctx context.Context, ownerID uuid.UUID) (*models.NGO, error)
	Save(ctx context.Context, n *models.NGO) error
	// List returns NGOs with the given status (with documents), newest first.
	List(ctx context.Context, status string, page utils.Page) ([]models.NGO, int64, error)

	AddDocument(ctx context.Context, d *models.NGODocument) error
	CountDocuments(ctx context.Context, ngoID uuid.UUID) (int64, error)
	GetDocument(ctx context.Context, docID uuid.UUID) (*models.NGODocument, error)
}

type GormNGORepository struct{ db *gorm.DB }

func NewNGORepository(db *gorm.DB) *GormNGORepository { return &GormNGORepository{db: db} }

func (r *GormNGORepository) Create(ctx context.Context, n *models.NGO) error {
	return wrap(conn(ctx, r.db).Omit(clause.Associations).Create(n).Error)
}

func (r *GormNGORepository) GetByID(ctx context.Context, id uuid.UUID) (*models.NGO, error) {
	var n models.NGO
	err := conn(ctx, r.db).Preload("Documents", func(db *gorm.DB) *gorm.DB { return db.Order("uploaded_at ASC") }).
		First(&n, "id = ?", id).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &n, nil
}

func (r *GormNGORepository) GetByOwner(ctx context.Context, ownerID uuid.UUID) (*models.NGO, error) {
	var n models.NGO
	err := conn(ctx, r.db).Preload("Documents", func(db *gorm.DB) *gorm.DB { return db.Order("uploaded_at ASC") }).
		First(&n, "owner_user_id = ?", ownerID).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &n, nil
}

func (r *GormNGORepository) Save(ctx context.Context, n *models.NGO) error {
	return wrap(conn(ctx, r.db).Omit(clause.Associations).Save(n).Error)
}

func (r *GormNGORepository) List(ctx context.Context, status string, page utils.Page) ([]models.NGO, int64, error) {
	q := conn(ctx, r.db).Model(&models.NGO{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, wrap(err)
	}
	var out []models.NGO
	err := q.Preload("Documents", func(db *gorm.DB) *gorm.DB { return db.Order("uploaded_at ASC") }).
		Preload("Owner").
		Order("created_at ASC").Limit(page.Limit).Offset(page.Offset()).Find(&out).Error
	if err != nil {
		return nil, 0, wrap(err)
	}
	return out, total, nil
}

func (r *GormNGORepository) AddDocument(ctx context.Context, d *models.NGODocument) error {
	return wrap(conn(ctx, r.db).Create(d).Error)
}

func (r *GormNGORepository) CountDocuments(ctx context.Context, ngoID uuid.UUID) (int64, error) {
	var n int64
	err := conn(ctx, r.db).Model(&models.NGODocument{}).Where("ngo_id = ?", ngoID).Count(&n).Error
	return n, wrap(err)
}

func (r *GormNGORepository) GetDocument(ctx context.Context, docID uuid.UUID) (*models.NGODocument, error) {
	var d models.NGODocument
	if err := conn(ctx, r.db).First(&d, "id = ?", docID).Error; err != nil {
		return nil, wrap(err)
	}
	return &d, nil
}
