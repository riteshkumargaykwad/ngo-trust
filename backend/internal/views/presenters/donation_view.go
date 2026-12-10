package presenters

import (
	"time"

	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/utils"
)

// DonationCampaignView is the campaign summary shown on a donation.
type DonationCampaignView struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	NGOName string `json:"ngo_name"`
}

// AllocationView is the part of a donation assigned to a milestone (nil = general pool).
type AllocationView struct {
	ID          string  `json:"id"`
	MilestoneID *string `json:"milestone_id"`
	Amount      string  `json:"amount"`
	Status      string  `json:"status"`
}

// CheckoutView is what the browser needs to complete a payment.
type CheckoutView struct {
	Provider    string `json:"provider"`
	OrderID     string `json:"order_id"`
	KeyID       string `json:"key_id,omitempty"`
	Currency    string `json:"currency"`
	AmountPaise int64  `json:"amount_paise"`
}

// DonationView is the JSON shape of a donation. Money values are strings with 2 decimals.
type DonationView struct {
	ID             string                `json:"id"`
	Campaign       *DonationCampaignView `json:"campaign"`
	Amount         string                `json:"amount"`
	Currency       string                `json:"currency"`
	Type           string                `json:"type"`
	Status         string                `json:"status"`
	IsAnonymous    bool                  `json:"is_anonymous"`
	ReceiptNo      *string               `json:"receipt_no"`
	FailureReason  *string               `json:"failure_reason"`
	SubscriptionID *string               `json:"subscription_id"`
	PaidAt         *time.Time            `json:"paid_at"`
	RefundedAt     *time.Time            `json:"refunded_at"`
	CreatedAt      time.Time             `json:"created_at"`
	Allocations    []AllocationView      `json:"allocations,omitempty"`
	Checkout       *CheckoutView         `json:"checkout,omitempty"`
}

func donationView(d *models.Donation) DonationView {
	v := DonationView{ID: d.ID.String(), Amount: utils.FormatMoney(d.Amount), Currency: d.Currency, Type: d.Type,
		Status: d.Status, IsAnonymous: d.IsAnonymous, ReceiptNo: d.ReceiptNo, FailureReason: d.FailureReason,
		PaidAt: d.PaidAt, RefundedAt: d.RefundedAt, CreatedAt: d.CreatedAt}
	if d.SubscriptionID != nil {
		s := d.SubscriptionID.String()
		v.SubscriptionID = &s
	}
	if d.Campaign != nil {
		v.Campaign = &DonationCampaignView{ID: d.Campaign.ID.String(), Title: d.Campaign.Title}
		if d.Campaign.NGO != nil {
			v.Campaign.NGOName = d.Campaign.NGO.Name
		}
	}
	for _, a := range d.Allocations {
		av := AllocationView{ID: a.ID.String(), Amount: utils.FormatMoney(a.Amount), Status: a.Status}
		if a.MilestoneID != nil {
			m := a.MilestoneID.String()
			av.MilestoneID = &m
		}
		v.Allocations = append(v.Allocations, av)
	}
	return v
}

func checkoutView(c *services.CheckoutInfo) *CheckoutView {
	if c == nil {
		return nil
	}
	return &CheckoutView{Provider: c.Provider, OrderID: c.OrderID, KeyID: c.KeyID, Currency: c.Currency, AmountPaise: c.AmountPaise}
}

// Donation renders a donation with its checkout details (when it can still be paid).
func Donation(r *services.DonationResult) DonationView {
	v := donationView(r.Donation)
	v.Checkout = checkoutView(r.Checkout)
	return v
}

// Donations renders a list page.
func Donations(items []models.Donation) []DonationView {
	out := make([]DonationView, len(items))
	for i := range items {
		out[i] = donationView(&items[i])
	}
	return out
}

// SubscriptionView is the JSON shape of a monthly gift.
type SubscriptionView struct {
	ID           string                `json:"id"`
	Campaign     *DonationCampaignView `json:"campaign"`
	Amount       string                `json:"amount"`
	Frequency    string                `json:"frequency"`
	Status       string                `json:"status"`
	NextChargeAt time.Time             `json:"next_charge_at"`
	CreatedAt    time.Time             `json:"created_at"`
}

func subscriptionView(s *models.Subscription) SubscriptionView {
	v := SubscriptionView{ID: s.ID.String(), Amount: utils.FormatMoney(s.Amount), Frequency: s.Frequency,
		Status: s.Status, NextChargeAt: s.NextChargeAt, CreatedAt: s.CreatedAt}
	if s.Campaign != nil {
		v.Campaign = &DonationCampaignView{ID: s.Campaign.ID.String(), Title: s.Campaign.Title}
	}
	return v
}

// Subscription renders one monthly gift.
func Subscription(s *models.Subscription) SubscriptionView { return subscriptionView(s) }

// Subscriptions renders the donor's monthly gifts.
func Subscriptions(items []models.Subscription) []SubscriptionView {
	out := make([]SubscriptionView, len(items))
	for i := range items {
		out[i] = subscriptionView(&items[i])
	}
	return out
}

// SubscribeView is the response of POST /subscriptions.
type SubscribeView struct {
	Subscription SubscriptionView `json:"subscription"`
	Donation     DonationView     `json:"donation"`
}

// Subscribed renders a new subscription with its first payment.
func Subscribed(r *services.SubscribeResult) SubscribeView {
	return SubscribeView{Subscription: subscriptionView(r.Subscription), Donation: Donation(r.First)}
}
