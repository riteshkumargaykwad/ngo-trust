package requests

import "github.com/trust-ngo/backend/internal/services"

// DonateRequest is the body of POST /campaigns/{id}/donate and POST /subscriptions' donation part.
// Either tier_id or amount is needed; with both, the amount must equal the tier's amount.
type DonateRequest struct {
	TierID      string `json:"tier_id"`
	Amount      string `json:"amount"`
	IsAnonymous bool   `json:"is_anonymous"`
}

// ToInput converts it to the service input (the service validates the fields).
func (r DonateRequest) ToInput() services.DonateInput {
	return services.DonateInput{TierID: r.TierID, Amount: r.Amount, Anonymous: r.IsAnonymous}
}

// SubscribeRequest is the body of POST /subscriptions.
type SubscribeRequest struct {
	CampaignID string `json:"campaign_id"`
	DonateRequest
}
