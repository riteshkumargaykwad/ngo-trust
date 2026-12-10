package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// DayAmount is one day of a time series.
type DayAmount struct {
	Day    time.Time
	Amount decimal.Decimal
	Count  int
}

// NamedAmount is a labelled amount (a category, a campaign).
type NamedAmount struct {
	ID     string
	Name   string
	Amount decimal.Decimal
	Count  int
}

// DonorStats are the headline numbers of a donor.
type DonorStats struct {
	TotalDonated       decimal.Decimal
	DonationCount      int
	CampaignsSupported int
	ActiveMonthly      int
	MonthlyCommitment  decimal.Decimal
}

// AdminStats are the headline numbers of the platform.
type AdminStats struct {
	Donors, NGOAdmins                    int
	NGOPending, NGOVerified, NGORejected int
	CampaignsDraft, CampaignsActive      int
	CampaignsCompleted, CampaignsClosed  int
	TotalRaised, TotalRefunded           decimal.Decimal
	DonationCount, DonationCount30d      int
	Donated30d                           decimal.Decimal
	ActiveMonthlyGifts                   int
}

// NGOStats are the headline numbers of one NGO.
type NGOStats struct {
	CampaignsDraft, CampaignsActive, CampaignsCompleted, CampaignsClosed int
	TotalRaised, TotalTarget                                             decimal.Decimal
	DonationCount, DonorCount                                            int
	Raised30d                                                            decimal.Decimal
}

// DashboardRepository reads the aggregates behind the three dashboards. Only successful
// donations count as money raised; refunded ones are reported separately.
type DashboardRepository interface {
	DonorStats(ctx context.Context, donorID uuid.UUID) (DonorStats, error)
	DonorByCategory(ctx context.Context, donorID uuid.UUID) ([]NamedAmount, error)
	DonorMonthly(ctx context.Context, donorID uuid.UUID, since time.Time) ([]DayAmount, error)

	AdminStats(ctx context.Context, since time.Time) (AdminStats, error)
	PlatformDaily(ctx context.Context, since time.Time) ([]DayAmount, error)
	TopCampaigns(ctx context.Context, limit int) ([]NamedAmount, error)
	CategoryTotals(ctx context.Context) ([]NamedAmount, error)

	NGOStats(ctx context.Context, ngoID uuid.UUID, since time.Time) (NGOStats, error)
	NGODaily(ctx context.Context, ngoID uuid.UUID, since time.Time) ([]DayAmount, error)
	NGOCampaignTotals(ctx context.Context, ngoID uuid.UUID) ([]NamedAmount, error)
}

type GormDashboardRepository struct{ db *gorm.DB }

func NewDashboardRepository(db *gorm.DB) *GormDashboardRepository {
	return &GormDashboardRepository{db: db}
}

func (r *GormDashboardRepository) DonorStats(ctx context.Context, donorID uuid.UUID) (DonorStats, error) {
	var s DonorStats
	row := conn(ctx, r.db).Raw(`
		SELECT coalesce(sum(amount) FILTER (WHERE status = 'success'), 0),
		       count(*) FILTER (WHERE status = 'success'),
		       count(DISTINCT campaign_id) FILTER (WHERE status = 'success')
		FROM donations WHERE donor_id = ?`, donorID).Row()
	if err := row.Scan(&s.TotalDonated, &s.DonationCount, &s.CampaignsSupported); err != nil {
		return s, wrap(err)
	}
	row = conn(ctx, r.db).Raw(`SELECT count(*), coalesce(sum(amount), 0) FROM subscriptions WHERE donor_id = ? AND status = 'active'`, donorID).Row()
	return s, wrap(row.Scan(&s.ActiveMonthly, &s.MonthlyCommitment))
}

func (r *GormDashboardRepository) namedAmounts(ctx context.Context, query string, args ...any) ([]NamedAmount, error) {
	rows, err := conn(ctx, r.db).Raw(query, args...).Rows()
	if err != nil {
		return nil, wrap(err)
	}
	defer rows.Close()
	var out []NamedAmount
	for rows.Next() {
		var n NamedAmount
		if err := rows.Scan(&n.ID, &n.Name, &n.Amount, &n.Count); err != nil {
			return nil, wrap(err)
		}
		out = append(out, n)
	}
	return out, wrap(rows.Err())
}

func (r *GormDashboardRepository) dayAmounts(ctx context.Context, query string, args ...any) ([]DayAmount, error) {
	rows, err := conn(ctx, r.db).Raw(query, args...).Rows()
	if err != nil {
		return nil, wrap(err)
	}
	defer rows.Close()
	var out []DayAmount
	for rows.Next() {
		var d DayAmount
		if err := rows.Scan(&d.Day, &d.Amount, &d.Count); err != nil {
			return nil, wrap(err)
		}
		out = append(out, d)
	}
	return out, wrap(rows.Err())
}

func (r *GormDashboardRepository) DonorByCategory(ctx context.Context, donorID uuid.UUID) ([]NamedAmount, error) {
	return r.namedAmounts(ctx, `
		SELECT cat.id::text, cat.name, sum(d.amount), count(*)
		FROM donations d JOIN campaigns c ON c.id = d.campaign_id JOIN categories cat ON cat.id = c.category_id
		WHERE d.donor_id = ? AND d.status = 'success'
		GROUP BY cat.id, cat.name ORDER BY sum(d.amount) DESC`, donorID)
}

func (r *GormDashboardRepository) DonorMonthly(ctx context.Context, donorID uuid.UUID, since time.Time) ([]DayAmount, error) {
	return r.dayAmounts(ctx, `
		SELECT (date_trunc('month', paid_at AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'), sum(amount), count(*)
		FROM donations WHERE donor_id = ? AND status = 'success' AND paid_at >= ?
		GROUP BY 1 ORDER BY 1`, donorID, since)
}

func (r *GormDashboardRepository) AdminStats(ctx context.Context, since time.Time) (AdminStats, error) {
	var s AdminStats
	err := conn(ctx, r.db).Raw(`
		SELECT
		  (SELECT count(*) FROM users WHERE role = 'donor'),
		  (SELECT count(*) FROM users WHERE role = 'ngo_admin'),
		  (SELECT count(*) FROM ngos WHERE status = 'pending'),
		  (SELECT count(*) FROM ngos WHERE status = 'verified'),
		  (SELECT count(*) FROM ngos WHERE status = 'rejected'),
		  (SELECT count(*) FROM campaigns WHERE status = 'draft'),
		  (SELECT count(*) FROM campaigns WHERE status = 'active'),
		  (SELECT count(*) FROM campaigns WHERE status = 'completed'),
		  (SELECT count(*) FROM campaigns WHERE status = 'closed'),
		  (SELECT coalesce(sum(amount), 0) FROM donations WHERE status = 'success'),
		  (SELECT coalesce(sum(amount), 0) FROM donations WHERE status = 'refunded'),
		  (SELECT count(*) FROM donations WHERE status = 'success'),
		  (SELECT count(*) FROM donations WHERE status = 'success' AND paid_at >= ?),
		  (SELECT coalesce(sum(amount), 0) FROM donations WHERE status = 'success' AND paid_at >= ?),
		  (SELECT count(*) FROM subscriptions WHERE status = 'active')`, since, since).Row().
		Scan(&s.Donors, &s.NGOAdmins, &s.NGOPending, &s.NGOVerified, &s.NGORejected,
			&s.CampaignsDraft, &s.CampaignsActive, &s.CampaignsCompleted, &s.CampaignsClosed,
			&s.TotalRaised, &s.TotalRefunded, &s.DonationCount, &s.DonationCount30d, &s.Donated30d, &s.ActiveMonthlyGifts)
	return s, wrap(err)
}

func (r *GormDashboardRepository) PlatformDaily(ctx context.Context, since time.Time) ([]DayAmount, error) {
	return r.dayAmounts(ctx, `
		SELECT (date_trunc('day', paid_at AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'), sum(amount), count(*)
		FROM donations WHERE status = 'success' AND paid_at >= ?
		GROUP BY 1 ORDER BY 1`, since)
}

func (r *GormDashboardRepository) TopCampaigns(ctx context.Context, limit int) ([]NamedAmount, error) {
	return r.namedAmounts(ctx, `
		SELECT c.id::text, c.title, c.raised_amount, (SELECT count(*) FROM donations d WHERE d.campaign_id = c.id AND d.status = 'success')
		FROM campaigns c WHERE c.status IN ('active', 'completed') ORDER BY c.raised_amount DESC, c.created_at DESC LIMIT ?`, limit)
}

func (r *GormDashboardRepository) CategoryTotals(ctx context.Context) ([]NamedAmount, error) {
	return r.namedAmounts(ctx, `
		SELECT cat.id::text, cat.name, coalesce(sum(c.raised_amount), 0), count(c.id)
		FROM categories cat LEFT JOIN campaigns c ON c.category_id = cat.id AND c.status IN ('active', 'completed')
		GROUP BY cat.id, cat.name ORDER BY coalesce(sum(c.raised_amount), 0) DESC, cat.name`)
}

func (r *GormDashboardRepository) NGOStats(ctx context.Context, ngoID uuid.UUID, since time.Time) (NGOStats, error) {
	var s NGOStats
	err := conn(ctx, r.db).Raw(`
		SELECT
		  count(*) FILTER (WHERE c.status = 'draft'),
		  count(*) FILTER (WHERE c.status = 'active'),
		  count(*) FILTER (WHERE c.status = 'completed'),
		  count(*) FILTER (WHERE c.status = 'closed'),
		  coalesce(sum(c.raised_amount), 0),
		  coalesce(sum(c.target_amount) FILTER (WHERE c.status <> 'draft'), 0),
		  (SELECT count(*) FROM donations d JOIN campaigns cc ON cc.id = d.campaign_id WHERE cc.ngo_id = ? AND d.status = 'success'),
		  (SELECT count(DISTINCT d.donor_id) FROM donations d JOIN campaigns cc ON cc.id = d.campaign_id WHERE cc.ngo_id = ? AND d.status = 'success'),
		  (SELECT coalesce(sum(d.amount), 0) FROM donations d JOIN campaigns cc ON cc.id = d.campaign_id WHERE cc.ngo_id = ? AND d.status = 'success' AND d.paid_at >= ?)
		FROM campaigns c WHERE c.ngo_id = ?`, ngoID, ngoID, ngoID, since, ngoID).Row().
		Scan(&s.CampaignsDraft, &s.CampaignsActive, &s.CampaignsCompleted, &s.CampaignsClosed,
			&s.TotalRaised, &s.TotalTarget, &s.DonationCount, &s.DonorCount, &s.Raised30d)
	return s, wrap(err)
}

func (r *GormDashboardRepository) NGODaily(ctx context.Context, ngoID uuid.UUID, since time.Time) ([]DayAmount, error) {
	return r.dayAmounts(ctx, `
		SELECT (date_trunc('day', d.paid_at AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'), sum(d.amount), count(*)
		FROM donations d JOIN campaigns c ON c.id = d.campaign_id
		WHERE c.ngo_id = ? AND d.status = 'success' AND d.paid_at >= ?
		GROUP BY 1 ORDER BY 1`, ngoID, since)
}

func (r *GormDashboardRepository) NGOCampaignTotals(ctx context.Context, ngoID uuid.UUID) ([]NamedAmount, error) {
	return r.namedAmounts(ctx, `
		SELECT c.id::text, c.title, c.raised_amount, (SELECT count(*) FROM donations d WHERE d.campaign_id = c.id AND d.status = 'success')
		FROM campaigns c WHERE c.ngo_id = ? AND c.status <> 'draft' ORDER BY c.raised_amount DESC LIMIT 8`, ngoID)
}
