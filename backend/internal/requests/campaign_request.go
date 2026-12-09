package requests

import "github.com/trust-ngo/backend/internal/services"

// ReviewRequest is the body of reject endpoints. The reason is mandatory (FR-2.5).
type ReviewRequest struct {
	Reason string `json:"reason"`
}

// CategoryRequest is the body of POST /admin/categories.
type CategoryRequest struct {
	Name string `json:"name"`
}

// TierRequest is one donation tier in a campaign request.
type TierRequest struct {
	Label      string `json:"label"`
	Amount     string `json:"amount"`
	ImpactText string `json:"impact_text"`
}

// CampaignRequest is the body of POST /campaigns and PATCH /campaigns/{id} (FR-3.1, FR-3.3).
// Money values are strings so no precision is lost.
type CampaignRequest struct {
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	CategoryID   string        `json:"category_id"`
	TargetAmount string        `json:"target_amount"`
	MinDonation  string        `json:"min_donation"`
	EndDate      string        `json:"end_date"`
	Tiers        []TierRequest `json:"tiers"`
}

// ToInput converts it to the service input (the service validates the fields).
func (r CampaignRequest) ToInput() services.CampaignInput {
	in := services.CampaignInput{Title: r.Title, Description: r.Description, CategoryID: r.CategoryID,
		Target: r.TargetAmount, MinDonation: r.MinDonation, EndDate: r.EndDate}
	for _, t := range r.Tiers {
		in.Tiers = append(in.Tiers, services.TierInput{Label: t.Label, Amount: t.Amount, ImpactText: t.ImpactText})
	}
	return in
}
