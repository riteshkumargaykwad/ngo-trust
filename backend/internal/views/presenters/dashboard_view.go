package presenters

import (
	"time"

	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/utils"
)

// SeriesPoint is one point of a daily or monthly series. Day is "2026-12-10"; for monthly series "2026-12-01".
type SeriesPoint struct {
	Day    string `json:"day"`
	Amount string `json:"amount"`
	Count  int    `json:"count"`
}

// NamedTotal is a labelled total (a category or a campaign).
type NamedTotal struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Amount string `json:"amount"`
	Count  int    `json:"count"`
}

func series(rows []repositories.DayAmount) []SeriesPoint {
	out := make([]SeriesPoint, len(rows))
	for i, r := range rows {
		out[i] = SeriesPoint{Day: r.Day.UTC().Format("2006-01-02"), Amount: utils.FormatMoney(r.Amount), Count: r.Count}
	}
	return out
}

func totals(rows []repositories.NamedAmount) []NamedTotal {
	out := make([]NamedTotal, len(rows))
	for i, r := range rows {
		out[i] = NamedTotal{ID: r.ID, Name: r.Name, Amount: utils.FormatMoney(r.Amount), Count: r.Count}
	}
	return out
}

// ---------------------------------------------------------------- donor

// DonorDashboardView is the donor's home page data.
type DonorDashboardView struct {
	Stats struct {
		TotalDonated       string `json:"total_donated"`
		DonationCount      int    `json:"donation_count"`
		CampaignsSupported int    `json:"campaigns_supported"`
		ActiveMonthlyGifts int    `json:"active_monthly_gifts"`
		MonthlyCommitment  string `json:"monthly_commitment"`
	} `json:"stats"`
	ByCategory    []NamedTotal       `json:"by_category"`
	Monthly       []SeriesPoint      `json:"monthly"`
	Recent        []DonationView     `json:"recent"`
	Subscriptions []SubscriptionView `json:"subscriptions"`
}

func DonorDashboard(d *services.DonorDashboard) DonorDashboardView {
	var v DonorDashboardView
	v.Stats.TotalDonated = utils.FormatMoney(d.Stats.TotalDonated)
	v.Stats.DonationCount = d.Stats.DonationCount
	v.Stats.CampaignsSupported = d.Stats.CampaignsSupported
	v.Stats.ActiveMonthlyGifts = d.Stats.ActiveMonthly
	v.Stats.MonthlyCommitment = utils.FormatMoney(d.Stats.MonthlyCommitment)
	v.ByCategory = totals(d.ByCategory)
	v.Monthly = series(d.Monthly)
	v.Recent = Donations(d.Recent)
	v.Subscriptions = Subscriptions(d.Subscriptions)
	return v
}

// ---------------------------------------------------------------- admin

// AdminDonationView is a donation as the platform admin sees it, with the donor's identity.
type AdminDonationView struct {
	DonationView
	Donor *OwnerView `json:"donor"`
}

func adminDonation(d *models.Donation) AdminDonationView {
	v := AdminDonationView{DonationView: donationView(d)}
	if d.Donor != nil {
		v.Donor = &OwnerView{Name: d.Donor.Name, Email: d.Donor.Email}
	}
	return v
}

// AdminDonations renders the admin donation list.
func AdminDonations(items []models.Donation) []AdminDonationView {
	out := make([]AdminDonationView, len(items))
	for i := range items {
		out[i] = adminDonation(&items[i])
	}
	return out
}

// ActivityView is one audit row, reduced to what the dashboard shows.
type ActivityView struct {
	ID         int64     `json:"id"`
	Action     string    `json:"action"`
	EntityType string    `json:"entity_type"`
	EntityID   *string   `json:"entity_id"`
	ActorRole  *string   `json:"actor_role"`
	CreatedAt  time.Time `json:"created_at"`
}

// PendingNGOView is a row of the "waiting for review" list.
type PendingNGOView struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	City      string     `json:"city"`
	Owner     *OwnerView `json:"owner"`
	CreatedAt time.Time  `json:"created_at"`
}

// AdminDashboardView is the platform overview.
type AdminDashboardView struct {
	Stats struct {
		Donors             int    `json:"donors"`
		NGOAdmins          int    `json:"ngo_admins"`
		NGOPending         int    `json:"ngos_pending"`
		NGOVerified        int    `json:"ngos_verified"`
		NGORejected        int    `json:"ngos_rejected"`
		CampaignsDraft     int    `json:"campaigns_draft"`
		CampaignsActive    int    `json:"campaigns_active"`
		CampaignsCompleted int    `json:"campaigns_completed"`
		CampaignsClosed    int    `json:"campaigns_closed"`
		TotalRaised        string `json:"total_raised"`
		TotalRefunded      string `json:"total_refunded"`
		DonationCount      int    `json:"donation_count"`
		DonationCount30d   int    `json:"donation_count_30d"`
		Donated30d         string `json:"donated_30d"`
		ActiveMonthlyGifts int    `json:"active_monthly_gifts"`
	} `json:"stats"`
	Daily           []SeriesPoint       `json:"daily"`
	TopCampaigns    []NamedTotal        `json:"top_campaigns"`
	Categories      []NamedTotal        `json:"categories"`
	PendingNGOs     []PendingNGOView    `json:"pending_ngos"`
	PendingTotal    int64               `json:"pending_total"`
	RecentDonations []AdminDonationView `json:"recent_donations"`
	Activity        []ActivityView      `json:"activity"`
}

func AdminDashboard(d *services.AdminDashboard) AdminDashboardView {
	var v AdminDashboardView
	s := d.Stats
	v.Stats.Donors, v.Stats.NGOAdmins = s.Donors, s.NGOAdmins
	v.Stats.NGOPending, v.Stats.NGOVerified, v.Stats.NGORejected = s.NGOPending, s.NGOVerified, s.NGORejected
	v.Stats.CampaignsDraft, v.Stats.CampaignsActive = s.CampaignsDraft, s.CampaignsActive
	v.Stats.CampaignsCompleted, v.Stats.CampaignsClosed = s.CampaignsCompleted, s.CampaignsClosed
	v.Stats.TotalRaised, v.Stats.TotalRefunded = utils.FormatMoney(s.TotalRaised), utils.FormatMoney(s.TotalRefunded)
	v.Stats.DonationCount, v.Stats.DonationCount30d = s.DonationCount, s.DonationCount30d
	v.Stats.Donated30d = utils.FormatMoney(s.Donated30d)
	v.Stats.ActiveMonthlyGifts = s.ActiveMonthlyGifts
	v.Daily = series(d.Daily)
	v.TopCampaigns = totals(d.TopCampaigns)
	v.Categories = totals(d.Categories)
	v.PendingTotal = d.PendingTotal
	v.PendingNGOs = make([]PendingNGOView, len(d.PendingNGOs))
	for i, n := range d.PendingNGOs {
		p := PendingNGOView{ID: n.ID.String(), Name: n.Name, CreatedAt: n.CreatedAt}
		if n.City != nil {
			p.City = *n.City
		}
		if n.Owner != nil {
			p.Owner = &OwnerView{Name: n.Owner.Name, Email: n.Owner.Email}
		}
		v.PendingNGOs[i] = p
	}
	v.RecentDonations = AdminDonations(d.RecentDonations)
	v.Activity = make([]ActivityView, len(d.Activity))
	for i, a := range d.Activity {
		v.Activity[i] = ActivityView{ID: a.ID, Action: a.Action, EntityType: a.EntityType, EntityID: a.EntityID, ActorRole: a.ActorRole, CreatedAt: a.CreatedAt}
	}
	return v
}

// ---------------------------------------------------------------- NGO

// NGORecentDonation is a donation to an NGO's campaign; anonymous donors stay anonymous.
type NGORecentDonation struct {
	ID            string     `json:"id"`
	DonorName     string     `json:"donor_name"`
	CampaignID    string     `json:"campaign_id"`
	CampaignTitle string     `json:"campaign_title"`
	Amount        string     `json:"amount"`
	PaidAt        *time.Time `json:"paid_at"`
}

// NGODashboardView is the NGO's fundraising overview.
type NGODashboardView struct {
	NGO struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Status   string `json:"status"`
		Verified bool   `json:"verified"`
	} `json:"ngo"`
	Stats struct {
		CampaignsDraft     int    `json:"campaigns_draft"`
		CampaignsActive    int    `json:"campaigns_active"`
		CampaignsCompleted int    `json:"campaigns_completed"`
		CampaignsClosed    int    `json:"campaigns_closed"`
		TotalRaised        string `json:"total_raised"`
		TotalTarget        string `json:"total_target"`
		DonationCount      int    `json:"donation_count"`
		DonorCount         int    `json:"donor_count"`
		Raised30d          string `json:"raised_30d"`
	} `json:"stats"`
	Daily     []SeriesPoint       `json:"daily"`
	Campaigns []NamedTotal        `json:"campaigns"`
	Recent    []NGORecentDonation `json:"recent"`
}

func NGODashboard(d *services.NGODashboard) NGODashboardView {
	var v NGODashboardView
	v.NGO.ID, v.NGO.Name, v.NGO.Status, v.NGO.Verified = d.NGO.ID.String(), d.NGO.Name, d.NGO.Status, d.NGO.Status == models.NGOVerified
	s := d.Stats
	v.Stats.CampaignsDraft, v.Stats.CampaignsActive = s.CampaignsDraft, s.CampaignsActive
	v.Stats.CampaignsCompleted, v.Stats.CampaignsClosed = s.CampaignsCompleted, s.CampaignsClosed
	v.Stats.TotalRaised, v.Stats.TotalTarget = utils.FormatMoney(s.TotalRaised), utils.FormatMoney(s.TotalTarget)
	v.Stats.DonationCount, v.Stats.DonorCount = s.DonationCount, s.DonorCount
	v.Stats.Raised30d = utils.FormatMoney(s.Raised30d)
	v.Daily = series(d.Daily)
	v.Campaigns = totals(d.Campaigns)
	v.Recent = make([]NGORecentDonation, len(d.Recent))
	for i, r := range d.Recent {
		item := NGORecentDonation{ID: r.ID.String(), DonorName: "Anonymous", Amount: utils.FormatMoney(r.Amount), PaidAt: r.PaidAt}
		if !r.IsAnonymous && r.Donor != nil {
			item.DonorName = r.Donor.Name
		}
		item.CampaignID = r.CampaignID.String()
		if r.Campaign != nil {
			item.CampaignTitle = r.Campaign.Title
		}
		v.Recent[i] = item
	}
	return v
}

// PublicStatsView is the JSON of GET /stats.
type PublicStatsView struct {
	VerifiedNGOs    int    `json:"verified_ngos"`
	ActiveCampaigns int    `json:"active_campaigns"`
	Donors          int    `json:"donors"`
	Donations       int    `json:"donations"`
	TotalRaised     string `json:"total_raised"`
}

func PublicStats(s *services.PublicStats) PublicStatsView {
	return PublicStatsView{VerifiedNGOs: s.VerifiedNGOs, ActiveCampaigns: s.ActiveCampaigns, Donors: s.Donors,
		Donations: s.Donations, TotalRaised: utils.FormatMoney(s.TotalRaised)}
}
