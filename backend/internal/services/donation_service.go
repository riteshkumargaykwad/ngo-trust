package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/providers/payment"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

// MaxDonation is the largest single donation accepted: INR 10,00,000 (also a database CHECK).
var MaxDonation = decimal.NewFromInt(1000000)

// Currency is the only currency supported.
const Currency = "INR"

// istZone is the time zone used for dates shown to donors.
var istZone = time.FixedZone("IST", 5*3600+1800)

// DonationConfig holds the settings the donation service needs.
type DonationConfig struct {
	FrontendURL string // used in emailed links
	CheckoutKey string // public key the browser checkout needs (Razorpay key id); empty for the mock
}

// DonateInput is a donor's request to give to a campaign. Money is a string (ADR-7).
type DonateInput struct {
	TierID    string
	Amount    string
	Anonymous bool
}

// CheckoutInfo is what the browser needs to take the payment.
type CheckoutInfo struct {
	Provider    string
	OrderID     string
	KeyID       string
	Currency    string
	AmountPaise int64
}

// DonationResult is a donation together with its checkout details (present while it can still be paid).
type DonationResult struct {
	Donation *models.Donation
	Checkout *CheckoutInfo
}

// DonationService creates, completes, lists and refunds donations (M4).
type DonationService struct {
	donations   repositories.DonationRepository
	allocations repositories.AllocationRepository
	campaigns   repositories.CampaignRepository
	milestones  repositories.MilestoneRepository
	outbox      repositories.OutboxRepository
	audit       *AuditService
	tx          repositories.Transactor
	provider    payment.Provider
	cfg         DonationConfig
	now         func() time.Time
}

func NewDonationService(donations repositories.DonationRepository, allocations repositories.AllocationRepository,
	campaigns repositories.CampaignRepository, milestones repositories.MilestoneRepository,
	outbox repositories.OutboxRepository, audit *AuditService, tx repositories.Transactor,
	provider payment.Provider, cfg DonationConfig) *DonationService {
	return &DonationService{donations: donations, allocations: allocations, campaigns: campaigns, milestones: milestones,
		outbox: outbox, audit: audit, tx: tx, provider: provider, cfg: cfg, now: time.Now}
}

// SetClock replaces the clock (tests).
func (s *DonationService) SetClock(now func() time.Time) { s.now = now }

// Provider returns the payment provider (the controller needs it to offer the mock checkout).
func (s *DonationService) Provider() payment.Provider { return s.provider }

// ---------------------------------------------------------------- creating a donation

// Donate opens a payment order for a donor (FR-4.1, FR-4.2, FR-4.10). The donation starts as
// "initiated"; it becomes "success" only when the payment is verified.
func (s *DonationService) Donate(ctx context.Context, actor models.Actor, campaignID uuid.UUID, in DonateInput) (*DonationResult, error) {
	if actor.Role != models.RoleDonor {
		return nil, utils.Forbidden("Only donor accounts can donate.")
	}
	camp, err := s.openCampaign(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	amount, tierID, err := s.resolveAmount(camp, in)
	if err != nil {
		return nil, err
	}
	return s.open(ctx, openParams{donorID: actor.ID, campaign: camp, tierID: tierID, amount: amount,
		anonymous: in.Anonymous, kind: models.DonationOneTime})
}

// openCampaign loads a campaign and checks it can receive donations right now (FR-4.10).
func (s *DonationService) openCampaign(ctx context.Context, id uuid.UUID) (*models.Campaign, error) {
	camp, err := s.campaigns.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("That campaign does not exist.")
		}
		return nil, utils.Internal(err)
	}
	if camp.Status != models.CampaignActive {
		return nil, utils.Conflict("This campaign is not accepting donations.")
	}
	if s.today().After(camp.EndDate) {
		return nil, utils.Conflict("This campaign has ended and is no longer accepting donations.")
	}
	return camp, nil
}

func (s *DonationService) today() time.Time {
	n := s.now().UTC()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// resolveAmount works out the amount (and tier) of a donation request and validates it.
func (s *DonationService) resolveAmount(camp *models.Campaign, in DonateInput) (decimal.Decimal, *uuid.UUID, error) {
	var tierID *uuid.UUID
	var tierAmount *decimal.Decimal
	if strings.TrimSpace(in.TierID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(in.TierID))
		if err != nil {
			return decimal.Zero, nil, utils.FieldValidation("tier_id", "is invalid")
		}
		found := false
		for i := range camp.Tiers {
			if camp.Tiers[i].ID == id {
				found = true
				a := camp.Tiers[i].Amount
				tierAmount = &a
			}
		}
		if !found {
			return decimal.Zero, nil, utils.FieldValidation("tier_id", "does not exist on this campaign")
		}
		tierID = &id
	}

	raw := strings.TrimSpace(in.Amount)
	if raw == "" {
		if tierAmount == nil {
			return decimal.Zero, nil, utils.FieldValidation("amount", "is required")
		}
		return *tierAmount, tierID, nil
	}
	amount, err := utils.ParseMoney(raw)
	if err != nil {
		return decimal.Zero, nil, utils.FieldValidation("amount", "must be a valid amount such as 500 or 500.00")
	}
	if tierAmount != nil {
		if !amount.Equal(*tierAmount) {
			return decimal.Zero, nil, utils.FieldValidation("amount", "must match the selected tier ("+utils.FormatMoney(*tierAmount)+")")
		}
		return amount, tierID, nil
	}
	if !amount.IsPositive() {
		return decimal.Zero, nil, utils.FieldValidation("amount", "must be greater than zero")
	}
	if amount.LessThan(camp.MinDonation) {
		return decimal.Zero, nil, utils.FieldValidation("amount", "must be at least "+utils.FormatINR(camp.MinDonation))
	}
	if amount.GreaterThan(MaxDonation) {
		return decimal.Zero, nil, utils.FieldValidation("amount", "must be at most "+utils.FormatINR(MaxDonation))
	}
	return amount, nil, nil
}

type openParams struct {
	donorID   uuid.UUID
	campaign  *models.Campaign
	tierID    *uuid.UUID
	amount    decimal.Decimal
	anonymous bool
	kind      string
	sub       *uuid.UUID
	// inTx runs in the same transaction as the donation insert (used to create the subscription).
	inTx func(ctx context.Context, donationID uuid.UUID) error
}

// open creates the gateway order and then the initiated donation.
func (s *DonationService) open(ctx context.Context, p openParams) (*DonationResult, error) {
	id := uuid.New()
	order, err := s.provider.CreateOrder(ctx, toPaise(p.amount), Currency, id.String())
	if err != nil {
		return nil, utils.Unavailable("Payments are temporarily unavailable. Please try again in a moment.", err)
	}
	orderID := order.ID
	d := &models.Donation{
		ID: id, DonorID: p.donorID, CampaignID: p.campaign.ID, TierID: p.tierID, SubscriptionID: p.sub,
		Amount: p.amount, Currency: Currency, Type: p.kind, IsAnonymous: p.anonymous,
		Gateway: s.provider.Name(), GatewayOrderID: &orderID, Status: models.DonationInitiated,
	}
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		if p.inTx != nil {
			if err := p.inTx(ctx, id); err != nil {
				return err
			}
		}
		return s.donations.Create(ctx, d)
	})
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	d.Campaign = p.campaign
	return &DonationResult{Donation: d, Checkout: s.checkoutFor(d)}, nil
}

// toPaise converts rupees (at most 2 decimals) to whole paise.
func toPaise(a decimal.Decimal) int64 { return a.Shift(2).IntPart() }

func (s *DonationService) checkoutFor(d *models.Donation) *CheckoutInfo {
	if (d.Status != models.DonationInitiated && d.Status != models.DonationFailed) || d.GatewayOrderID == nil {
		return nil
	}
	return &CheckoutInfo{Provider: d.Gateway, OrderID: *d.GatewayOrderID, KeyID: s.cfg.CheckoutKey,
		Currency: d.Currency, AmountPaise: toPaise(d.Amount)}
}

// ---------------------------------------------------------------- reading

// Get returns a donation to its donor or to a platform admin. Anyone else gets "not found",
// so donation ids cannot be probed.
func (s *DonationService) Get(ctx context.Context, actor models.Actor, id uuid.UUID) (*DonationResult, error) {
	d, err := s.donations.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("That donation does not exist.")
		}
		return nil, utils.Internal(err)
	}
	if d.DonorID != actor.ID && !actor.IsAdmin() {
		return nil, utils.NotFound("That donation does not exist.")
	}
	res := &DonationResult{Donation: d}
	if d.DonorID == actor.ID {
		res.Checkout = s.checkoutFor(d)
	}
	return res, nil
}

// DonationPage is one page of a donor's donations.
type DonationPage struct {
	Items []models.Donation
	Total int64
}

// ListMine returns the signed-in donor's donations, newest first (FR-4.7).
func (s *DonationService) ListMine(ctx context.Context, actor models.Actor, page utils.Page) (*DonationPage, error) {
	items, total, err := s.donations.ListByDonor(ctx, actor.ID, page)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &DonationPage{Items: items, Total: total}, nil
}

// ForReceipt returns a donation whose receipt can be printed (success or refunded).
func (s *DonationService) ForReceipt(ctx context.Context, actor models.Actor, id uuid.UUID) (*models.Donation, error) {
	res, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	d := res.Donation
	if d.Status != models.DonationSuccess && d.Status != models.DonationRefunded {
		return nil, utils.Conflict("A receipt is available only after the payment succeeds.")
	}
	return d, nil
}

// ---------------------------------------------------------------- refund

// Refund returns a successful donation to the donor (FR-4.9). The gateway refund, the status
// change, the reduction of the raised amount, the reversal of the allocations and the audit
// row all happen in one transaction; if any part fails, nothing is recorded.
func (s *DonationService) Refund(ctx context.Context, actor models.Actor, id uuid.UUID, reason string) (*DonationResult, error) {
	if !actor.IsAdmin() {
		return nil, utils.Forbidden("")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, utils.FieldValidation("reason", "is required")
	}
	if len([]rune(reason)) > 500 {
		return nil, utils.FieldValidation("reason", "must be at most 500 characters")
	}
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		d, err := s.donations.GetByIDForUpdate(ctx, id)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return utils.NotFound("That donation does not exist.")
			}
			return err
		}
		if d.Status != models.DonationSuccess || d.GatewayPaymentID == nil {
			return utils.Conflict("Only a successful donation can be refunded.")
		}
		allocs, err := s.allocations.ListByDonation(ctx, d.ID)
		if err != nil {
			return err
		}
		for _, a := range allocs {
			if a.Status == models.AllocationReleased {
				return utils.Conflict("Part of this donation was already released to a milestone, so it can no longer be refunded.")
			}
		}
		refundID, err := s.provider.Refund(ctx, *d.GatewayPaymentID, toPaise(d.Amount))
		if err != nil {
			return utils.Unavailable("The payment gateway could not process the refund. Nothing was changed; please try again.", err)
		}
		now := s.now()
		before := map[string]any{"status": d.Status, "amount": utils.FormatMoney(d.Amount)}
		d.Status, d.GatewayRefundID, d.RefundedAt = models.DonationRefunded, &refundID, &now
		if err := s.donations.Save(ctx, d); err != nil {
			return err
		}
		if err := s.campaigns.AddRaised(ctx, d.CampaignID, d.Amount.Neg()); err != nil {
			return err
		}
		if _, err := s.allocations.Reverse(ctx, d.ID); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "donation.refund", EntityType: "donation",
			EntityID: d.ID.String(), Before: before,
			After: map[string]any{"status": models.DonationRefunded, "reason": reason, "refund_id": refundID,
				"campaign_id": d.CampaignID.String()}})
	})
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	return s.Get(ctx, actor, id)
}

// ---------------------------------------------------------------- shared helpers

// enqueue queues an email in the same transaction as the change that caused it (ADR-6).
func (s *DonationService) enqueue(ctx context.Context, to, template string, payload map[string]string) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("email payload: %w", err)
	}
	return s.outbox.Create(ctx, &models.EmailOutbox{ToEmail: to, Template: template, Payload: string(raw),
		Status: "pending", NextAttemptAt: s.now()})
}
