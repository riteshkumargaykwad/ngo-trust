package presenters

import (
	"time"

	"github.com/shopspring/decimal"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/utils"
)

// TierView is a donation tier.
type TierView struct {
	ID         string  `json:"id"`
	Label      string  `json:"label"`
	Amount     string  `json:"amount"`
	ImpactText *string `json:"impact_text"`
}

// NGOSummaryView is the NGO information shown on a campaign.
type NGOSummaryView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Verified bool   `json:"verified"`
}

// CampaignView is the JSON shape of a campaign. Money values are strings with 2 decimals.
type CampaignView struct {
	ID              string          `json:"id"`
	Title           string          `json:"title"`
	Description     string          `json:"description"`
	CoverURL        *string         `json:"cover_url"`
	Category        *CategoryView   `json:"category"`
	NGO             *NGOSummaryView `json:"ngo"`
	TargetAmount    string          `json:"target_amount"`
	RaisedAmount    string          `json:"raised_amount"`
	MinDonation     string          `json:"min_donation"`
	ProgressPercent float64         `json:"progress_percent"`
	DaysLeft        int             `json:"days_left"`
	StartDate       string          `json:"start_date"`
	EndDate         string          `json:"end_date"`
	Status          string          `json:"status"`
	PublishedAt     *time.Time      `json:"published_at"`
	Tiers           []TierView      `json:"tiers,omitempty"`
}

// ProgressPercent is raised divided by target as a percentage rounded to one decimal.
// It is not capped, so an over-funded campaign shows more than 100.
func ProgressPercent(raised, target decimal.Decimal) float64 {
	if !target.IsPositive() {
		return 0
	}
	f, _ := raised.Mul(decimal.NewFromInt(100)).Div(target).Round(1).Float64()
	return f
}

// DaysLeft is the number of whole days from today until the end date. It is 0 on the end date
// and after it. Both dates are compared as UTC calendar dates.
func DaysLeft(end, now time.Time) int {
	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	endDay := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	if !endDay.After(today) {
		return 0
	}
	return int(endDay.Sub(today).Hours() / 24)
}

// Campaign builds the view. withTiers includes the donation tiers (detail page).
func Campaign(c *models.Campaign, now time.Time, withTiers bool) CampaignView {
	v := CampaignView{
		ID: c.ID.String(), Title: c.Title, Description: c.Description, CoverURL: c.CoverURL,
		TargetAmount: utils.FormatMoney(c.TargetAmount), RaisedAmount: utils.FormatMoney(c.RaisedAmount),
		MinDonation: utils.FormatMoney(c.MinDonation), ProgressPercent: ProgressPercent(c.RaisedAmount, c.TargetAmount),
		DaysLeft: DaysLeft(c.EndDate, now), StartDate: c.StartDate.Format("2006-01-02"),
		EndDate: c.EndDate.Format("2006-01-02"), Status: c.Status, PublishedAt: c.PublishedAt,
	}
	if c.Category != nil {
		cv := CategoryView{ID: c.Category.ID.String(), Name: c.Category.Name, Slug: c.Category.Slug}
		v.Category = &cv
	}
	if c.NGO != nil {
		v.NGO = &NGOSummaryView{ID: c.NGO.ID.String(), Name: c.NGO.Name, Verified: c.NGO.Status == models.NGOVerified}
	}
	if withTiers {
		v.Tiers = make([]TierView, 0, len(c.Tiers))
		for _, t := range c.Tiers {
			v.Tiers = append(v.Tiers, TierView{ID: t.ID.String(), Label: t.Label, Amount: utils.FormatMoney(t.Amount), ImpactText: t.ImpactText})
		}
	}
	return v
}

// Campaigns builds list views (no tiers).
func Campaigns(list []models.Campaign, now time.Time) []CampaignView {
	out := make([]CampaignView, 0, len(list))
	for i := range list {
		out = append(out, Campaign(&list[i], now, false))
	}
	return out
}
