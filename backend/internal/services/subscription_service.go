package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

// SubscriptionService manages monthly gifts (FR-4.8). Recurring gifts are semi-automated: each
// month the job creates a payment order and emails the donor a link to pay it. (Charging a
// saved card automatically needs gateway mandates, which are out of scope for this project.)
type SubscriptionService struct {
	subs      repositories.SubscriptionRepository
	users     repositories.UserRepository
	campaigns repositories.CampaignRepository
	outbox    repositories.OutboxRepository
	donations *DonationService
	tx        repositories.Transactor
	audit     *AuditService
	frontend  string
	log       *slog.Logger
	now       func() time.Time
}

func NewSubscriptionService(subs repositories.SubscriptionRepository, users repositories.UserRepository,
	campaigns repositories.CampaignRepository, outbox repositories.OutboxRepository, donations *DonationService,
	audit *AuditService, tx repositories.Transactor, frontendURL string, log *slog.Logger) *SubscriptionService {
	if log == nil {
		log = slog.Default()
	}
	return &SubscriptionService{subs: subs, users: users, campaigns: campaigns, outbox: outbox, donations: donations,
		audit: audit, tx: tx, frontend: frontendURL, log: log, now: time.Now}
}

// SetClock replaces the clock (tests).
func (s *SubscriptionService) SetClock(now func() time.Time) { s.now = now }

// SubscribeResult is a new subscription with its first payment to complete.
type SubscribeResult struct {
	Subscription *models.Subscription
	First        *DonationResult
}

// Subscribe starts a monthly gift. The first month is paid right away through the normal
// checkout; the next charge date is one month later.
func (s *SubscriptionService) Subscribe(ctx context.Context, actor models.Actor, campaignID uuid.UUID, in DonateInput) (*SubscribeResult, error) {
	if actor.Role != models.RoleDonor {
		return nil, utils.Forbidden("Only donor accounts can give monthly.")
	}
	camp, err := s.donations.openCampaign(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	amount, tierID, err := s.donations.resolveAmount(camp, in)
	if err != nil {
		return nil, err
	}
	sub := &models.Subscription{ID: uuid.New(), DonorID: actor.ID, CampaignID: camp.ID, TierID: tierID, Amount: amount,
		Frequency: models.FrequencyMonthly, Status: models.SubscriptionActive, NextChargeAt: s.now().AddDate(0, 1, 0)}
	res, err := s.donations.open(ctx, openParams{donorID: actor.ID, campaign: camp, tierID: tierID, amount: amount,
		anonymous: in.Anonymous, kind: models.DonationRecurring, sub: &sub.ID,
		inTx: func(ctx context.Context, _ uuid.UUID) error { return s.subs.Create(ctx, sub) }})
	if err != nil {
		return nil, err
	}
	sub.Campaign = camp
	return &SubscribeResult{Subscription: sub, First: res}, nil
}

// ListMine returns the donor's monthly gifts.
func (s *SubscriptionService) ListMine(ctx context.Context, actor models.Actor) ([]models.Subscription, error) {
	out, err := s.subs.ListByDonor(ctx, actor.ID)
	if err != nil {
		return nil, utils.Internal(err)
	}
	return out, nil
}

// Cancel stops a monthly gift. It is idempotent.
func (s *SubscriptionService) Cancel(ctx context.Context, actor models.Actor, id uuid.UUID) (*models.Subscription, error) {
	sub, err := s.subs.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("That monthly gift does not exist.")
		}
		return nil, utils.Internal(err)
	}
	if sub.DonorID != actor.ID {
		return nil, utils.NotFound("That monthly gift does not exist.")
	}
	if sub.Status == models.SubscriptionCancelled {
		return sub, nil
	}
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		before := sub.Status
		sub.Status = models.SubscriptionCancelled
		if err := s.subs.Save(ctx, sub); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Actor: &actor, Action: "subscription.cancel", EntityType: "subscription",
			EntityID: sub.ID.String(), Before: map[string]any{"status": before}, After: map[string]any{"status": sub.Status}})
	})
	if err != nil {
		return nil, utils.AsAppError(err)
	}
	return sub, nil
}

// RunDue creates this month's donation for every subscription that is due and emails the donor
// the payment link. It can run any number of times: a conditional update of next_charge_at
// guarantees one donation per cycle. It returns how many donations it created.
func (s *SubscriptionService) RunDue(ctx context.Context) (int, error) {
	now := s.now()
	due, err := s.subs.ListDue(ctx, now, 200)
	if err != nil {
		return 0, err
	}
	created := 0
	for i := range due {
		ok, err := s.processOne(ctx, &due[i], now)
		if err != nil {
			s.log.Error("recurring donation failed", "subscription", due[i].ID.String(), "error", err)
			continue
		}
		if ok {
			created++
		}
	}
	return created, nil
}

func (s *SubscriptionService) processOne(ctx context.Context, sub *models.Subscription, now time.Time) (bool, error) {
	camp := sub.Campaign
	if camp == nil || camp.Status != models.CampaignActive || now.UTC().After(camp.EndDate.AddDate(0, 0, 1)) {
		// The campaign can no longer receive money: pause the gift instead of failing every run.
		sub.Status = models.SubscriptionPaused
		err := s.tx.Do(ctx, func(ctx context.Context) error {
			if err := s.subs.Save(ctx, sub); err != nil {
				return err
			}
			return s.audit.Record(ctx, AuditEntry{Action: "subscription.pause", EntityType: "subscription",
				EntityID: sub.ID.String(), Before: map[string]any{"status": models.SubscriptionActive},
				After: map[string]any{"status": models.SubscriptionPaused, "reason": "campaign no longer accepting donations"}})
		})
		return false, err
	}
	donor, err := s.users.GetByID(ctx, sub.DonorID)
	if err != nil {
		return false, err
	}
	next := sub.NextChargeAt.AddDate(0, 1, 0)
	if !next.After(now) {
		next = now.AddDate(0, 1, 0) // catch up after downtime without billing several months at once
	}
	ds := s.donations
	order, err := ds.provider.CreateOrder(ctx, toPaise(sub.Amount), Currency, sub.ID.String())
	if err != nil {
		return false, err
	}
	orderID := order.ID
	d := &models.Donation{ID: uuid.New(), DonorID: sub.DonorID, CampaignID: sub.CampaignID, TierID: sub.TierID,
		SubscriptionID: &sub.ID, Amount: sub.Amount, Currency: Currency, Type: models.DonationRecurring,
		Gateway: ds.provider.Name(), GatewayOrderID: &orderID, Status: models.DonationInitiated}
	moved := false
	err = s.tx.Do(ctx, func(ctx context.Context) error {
		ok, err := s.subs.Advance(ctx, sub.ID, sub.NextChargeAt, next)
		if err != nil || !ok {
			return err // !ok: another run already handled this cycle
		}
		moved = true
		if err := ds.donations.Create(ctx, d); err != nil {
			return err
		}
		return ds.enqueue(ctx, donor.Email, "recurring_payment_link", map[string]string{
			"name": donor.Name, "campaign": camp.Title, "amount": utils.FormatINR(sub.Amount),
			"pay_url": s.frontend + "/pay/" + d.ID.String(),
		})
	})
	if err != nil {
		return false, err
	}
	return moved, nil
}
