package services

import (
	"context"
	"errors"
	"time"

	"github.com/shopspring/decimal"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

// PublicStats are the numbers shown on the home page. They are public and aggregate only.
type PublicStats struct {
	VerifiedNGOs, ActiveCampaigns, Donors, Donations int
	TotalRaised                                      decimal.Decimal
}

// Window sizes of the dashboards.
const (
	DashboardDays   = 30
	DashboardMonths = 6
)

// DonorDashboard is what a donor sees on their home page (FR-6.1).
type DonorDashboard struct {
	Stats         repositories.DonorStats
	ByCategory    []repositories.NamedAmount
	Monthly       []repositories.DayAmount // last 6 months, zero months included
	Recent        []models.Donation
	Subscriptions []models.Subscription
}

// AdminDashboard is the platform administrator's overview (FR-6.5).
type AdminDashboard struct {
	Stats           repositories.AdminStats
	Daily           []repositories.DayAmount // last 30 days, zero days included
	TopCampaigns    []repositories.NamedAmount
	Categories      []repositories.NamedAmount
	PendingNGOs     []models.NGO
	PendingTotal    int64
	RecentDonations []models.Donation
	Activity        []models.AuditLog
}

// NGODashboard is the overview of one NGO's fundraising (FR-6.3).
type NGODashboard struct {
	NGO       *models.NGO
	Stats     repositories.NGOStats
	Daily     []repositories.DayAmount
	Campaigns []repositories.NamedAmount
	Recent    []models.Donation
}

// DashboardService assembles the three dashboards from aggregate queries.
type DashboardService struct {
	repo      repositories.DashboardRepository
	donations repositories.DonationRepository
	subs      repositories.SubscriptionRepository
	ngos      repositories.NGORepository
	audit     repositories.AuditLogRepository
	now       func() time.Time
}

func NewDashboardService(repo repositories.DashboardRepository, donations repositories.DonationRepository,
	subs repositories.SubscriptionRepository, ngos repositories.NGORepository, audit repositories.AuditLogRepository) *DashboardService {
	return &DashboardService{repo: repo, donations: donations, subs: subs, ngos: ngos, audit: audit, now: time.Now}
}

// SetClock replaces the clock (tests).
func (s *DashboardService) SetClock(now func() time.Time) { s.now = now }

func startOfDay(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// fillDays returns exactly n daily points ending today, with zero for quiet days.
func fillDays(rows []repositories.DayAmount, today time.Time, n int) []repositories.DayAmount {
	byDay := map[time.Time]repositories.DayAmount{}
	for _, r := range rows {
		byDay[startOfDay(r.Day)] = r
	}
	out := make([]repositories.DayAmount, 0, n)
	for i := n - 1; i >= 0; i-- {
		d := today.AddDate(0, 0, -i)
		p := byDay[d]
		p.Day = d
		out = append(out, p)
	}
	return out
}

// fillMonths returns exactly n monthly points ending this month.
func fillMonths(rows []repositories.DayAmount, now time.Time, n int) []repositories.DayAmount {
	first := time.Date(now.UTC().Year(), now.UTC().Month(), 1, 0, 0, 0, 0, time.UTC)
	byMonth := map[time.Time]repositories.DayAmount{}
	for _, r := range rows {
		u := r.Day.UTC()
		byMonth[time.Date(u.Year(), u.Month(), 1, 0, 0, 0, 0, time.UTC)] = r
	}
	out := make([]repositories.DayAmount, 0, n)
	for i := n - 1; i >= 0; i-- {
		m := first.AddDate(0, -i, 0)
		p := byMonth[m]
		p.Day = m
		out = append(out, p)
	}
	return out
}

// Donor builds the signed-in donor's dashboard.
func (s *DashboardService) Donor(ctx context.Context, actor models.Actor) (*DonorDashboard, error) {
	if actor.Role != models.RoleDonor {
		return nil, utils.Forbidden("Only donors have a donor dashboard.")
	}
	now := s.now()
	stats, err := s.repo.DonorStats(ctx, actor.ID)
	if err != nil {
		return nil, utils.Internal(err)
	}
	byCat, err := s.repo.DonorByCategory(ctx, actor.ID)
	if err != nil {
		return nil, utils.Internal(err)
	}
	since := time.Date(now.UTC().Year(), now.UTC().Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -(DashboardMonths - 1), 0)
	monthly, err := s.repo.DonorMonthly(ctx, actor.ID, since)
	if err != nil {
		return nil, utils.Internal(err)
	}
	recent, _, err := s.donations.ListByDonor(ctx, actor.ID, utils.Page{Page: 1, Limit: 5})
	if err != nil {
		return nil, utils.Internal(err)
	}
	subs, err := s.subs.ListByDonor(ctx, actor.ID)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &DonorDashboard{Stats: stats, ByCategory: byCat, Monthly: fillMonths(monthly, now, DashboardMonths), Recent: recent, Subscriptions: subs}, nil
}

// Admin builds the platform overview.
func (s *DashboardService) Admin(ctx context.Context, actor models.Actor) (*AdminDashboard, error) {
	if !actor.IsAdmin() {
		return nil, utils.Forbidden("")
	}
	now := s.now()
	today := startOfDay(now)
	since := today.AddDate(0, 0, -(DashboardDays - 1))
	stats, err := s.repo.AdminStats(ctx, since)
	if err != nil {
		return nil, utils.Internal(err)
	}
	daily, err := s.repo.PlatformDaily(ctx, since)
	if err != nil {
		return nil, utils.Internal(err)
	}
	top, err := s.repo.TopCampaigns(ctx, 5)
	if err != nil {
		return nil, utils.Internal(err)
	}
	cats, err := s.repo.CategoryTotals(ctx)
	if err != nil {
		return nil, utils.Internal(err)
	}
	pending, total, err := s.ngos.List(ctx, models.NGOPending, utils.Page{Page: 1, Limit: 5})
	if err != nil {
		return nil, utils.Internal(err)
	}
	recent, _, err := s.donations.ListAll(ctx, "", utils.Page{Page: 1, Limit: 8})
	if err != nil {
		return nil, utils.Internal(err)
	}
	activity, err := s.audit.Recent(ctx, 10)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &AdminDashboard{Stats: stats, Daily: fillDays(daily, today, DashboardDays), TopCampaigns: top, Categories: cats,
		PendingNGOs: pending, PendingTotal: total, RecentDonations: recent, Activity: activity}, nil
}

// NGO builds the dashboard of the actor's NGO.
func (s *DashboardService) NGO(ctx context.Context, actor models.Actor) (*NGODashboard, error) {
	if !actor.IsNGOAdmin() {
		return nil, utils.Forbidden("Only NGO administrators have an NGO dashboard.")
	}
	ngo, err := s.ngos.GetByOwner(ctx, actor.ID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("Register your NGO first.")
		}
		return nil, utils.Internal(err)
	}
	now := s.now()
	today := startOfDay(now)
	since := today.AddDate(0, 0, -(DashboardDays - 1))
	stats, err := s.repo.NGOStats(ctx, ngo.ID, since)
	if err != nil {
		return nil, utils.Internal(err)
	}
	daily, err := s.repo.NGODaily(ctx, ngo.ID, since)
	if err != nil {
		return nil, utils.Internal(err)
	}
	camps, err := s.repo.NGOCampaignTotals(ctx, ngo.ID)
	if err != nil {
		return nil, utils.Internal(err)
	}
	recent, err := s.donations.ListRecentByNGO(ctx, ngo.ID, 8)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &NGODashboard{NGO: ngo, Stats: stats, Daily: fillDays(daily, today, DashboardDays), Campaigns: camps, Recent: recent}, nil
}

// DonationPage is defined in donation_service.go; AdminDonations lists every donation (FR-4.9 UI).
func (s *DashboardService) AdminDonations(ctx context.Context, actor models.Actor, status string, page utils.Page) (*DonationPage, error) {
	if !actor.IsAdmin() {
		return nil, utils.Forbidden("")
	}
	switch status {
	case "", models.DonationInitiated, models.DonationSuccess, models.DonationFailed, models.DonationRefunded:
	default:
		return nil, utils.FieldValidation("status", "must be initiated, success, failed or refunded")
	}
	items, total, err := s.donations.ListAll(ctx, status, page)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &DonationPage{Items: items, Total: total}, nil
}

// Public returns the headline numbers of the platform for the home page.
func (s *DashboardService) Public(ctx context.Context) (*PublicStats, error) {
	st, err := s.repo.AdminStats(ctx, s.now().AddDate(0, 0, -DashboardDays))
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &PublicStats{VerifiedNGOs: st.NGOVerified, ActiveCampaigns: st.CampaignsActive, Donors: st.Donors,
		Donations: st.DonationCount, TotalRaised: st.TotalRaised}, nil
}
