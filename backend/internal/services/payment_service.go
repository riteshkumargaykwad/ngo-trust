package services

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/providers/payment"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/utils"
)

// errPaymentMismatch means a donation was already paid with a different payment.
var errPaymentMismatch = utils.Conflict("This donation was already paid with a different payment.")

// VerifyInput is what the browser checkout returns after the donor pays (FR-4.3).
type VerifyInput struct {
	DonationID string
	OrderID    string
	PaymentID  string
	Signature  string
}

// Verify checks the checkout signature and, only if it is valid, records the donation as
// successful (AC4.1, AC4.2). A bad signature changes nothing.
func (s *DonationService) Verify(ctx context.Context, actor models.Actor, in VerifyInput) (*DonationResult, error) {
	id, err := uuid.Parse(strings.TrimSpace(in.DonationID))
	if err != nil {
		return nil, utils.FieldValidation("donation_id", "is invalid")
	}
	for _, f := range []struct{ field, value string }{{"order_id", in.OrderID}, {"payment_id", in.PaymentID}, {"signature", in.Signature}} {
		if strings.TrimSpace(f.value) == "" {
			return nil, utils.FieldValidation(f.field, "is required")
		}
	}
	d, err := s.donations.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("That donation does not exist.")
		}
		return nil, utils.Internal(err)
	}
	if d.DonorID != actor.ID {
		return nil, utils.NotFound("That donation does not exist.")
	}
	if d.GatewayOrderID == nil || *d.GatewayOrderID != in.OrderID ||
		!s.provider.VerifyPayment(in.OrderID, in.PaymentID, in.Signature) {
		return nil, utils.BadRequest("We could not verify this payment, so the donation was not recorded. " +
			"If money left your account, contact support with your donation reference.")
	}
	if _, err := s.complete(ctx, d.ID, in.PaymentID, &actor); err != nil {
		return nil, err
	}
	return s.Get(ctx, actor, id)
}

// HandleWebhook processes a gateway notification (FR-4.4). It is safe to call any number of
// times with the same event, also concurrently: the donation is locked and a repeat is a no-op.
// Events for unknown orders and event types we do not use are acknowledged and ignored.
func (s *DonationService) HandleWebhook(ctx context.Context, body []byte, signature string) error {
	ev, err := s.provider.ParseWebhook(body, signature)
	switch {
	case errors.Is(err, payment.ErrInvalidSignature):
		return utils.BadRequest("Invalid webhook signature.")
	case errors.Is(err, payment.ErrIgnoredEvent):
		return nil
	case err != nil:
		return utils.BadRequest("The webhook body could not be read.")
	}
	d, err := s.donations.GetByOrderID(ctx, ev.OrderID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil
		}
		return utils.Internal(err)
	}
	switch ev.Type {
	case payment.EventCaptured:
		if ev.PaymentID == "" {
			return utils.BadRequest("The webhook has no payment id.")
		}
		_, err = s.complete(ctx, d.ID, ev.PaymentID, nil)
		if err != nil && errors.Is(err, errPaymentMismatch) {
			return nil // already settled by another payment; nothing to retry
		}
		return err
	case payment.EventFailed:
		return s.markFailed(ctx, d.ID, ev.Reason)
	}
	return nil
}

// complete turns an initiated (or previously failed) donation into a successful one. Everything
// happens in one transaction (FR-4.5, AC4.1/AC4.5): status and receipt, the raised amount, the
// allocations, the audit row and the receipt email are committed together or not at all.
// It reports whether this call did the work (false = it had already been done).
func (s *DonationService) complete(ctx context.Context, donationID uuid.UUID, paymentID string, actor *models.Actor) (bool, error) {
	changed := false
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		d, err := s.donations.GetByIDForUpdate(ctx, donationID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return utils.NotFound("That donation does not exist.")
			}
			return err
		}
		switch d.Status {
		case models.DonationSuccess, models.DonationRefunded:
			if d.GatewayPaymentID != nil && *d.GatewayPaymentID == paymentID {
				return nil // repeat of an event we already processed
			}
			return errPaymentMismatch
		}

		receipt, err := s.donations.NextReceiptNo(ctx)
		if err != nil {
			return err
		}
		now := s.now()
		prev := d.Status
		d.Status, d.GatewayPaymentID, d.ReceiptNo, d.PaidAt, d.FailureReason = models.DonationSuccess, &paymentID, &receipt, &now, nil
		if err := s.donations.Save(ctx, d); err != nil {
			var dup *repositories.DuplicateError
			if errors.As(err, &dup) {
				return utils.Conflict("That payment is already linked to another donation.")
			}
			return err
		}
		if err := s.campaigns.AddRaised(ctx, d.CampaignID, d.Amount); err != nil {
			return err
		}

		open, err := s.milestones.ListOpenByCampaign(ctx, d.CampaignID)
		if err != nil {
			return err
		}
		parts := SplitDonation(d.Amount, open)
		rows := make([]models.Allocation, len(parts))
		for i, p := range parts {
			rows[i] = models.Allocation{DonationID: d.ID, CampaignID: d.CampaignID, MilestoneID: p.MilestoneID,
				Amount: p.Amount, Status: models.AllocationReserved}
		}
		if err := s.allocations.CreateMany(ctx, rows); err != nil {
			return err
		}

		full, err := s.donations.GetByID(ctx, d.ID) // donor, campaign and NGO for the email
		if err != nil {
			return err
		}
		if err := s.audit.Record(ctx, AuditEntry{Actor: actor, Action: "donation.success", EntityType: "donation",
			EntityID: d.ID.String(), Before: map[string]any{"status": prev},
			After: map[string]any{"status": models.DonationSuccess, "amount": utils.FormatMoney(d.Amount),
				"campaign_id": d.CampaignID.String(), "receipt_no": receipt, "payment_id": paymentID,
				"allocations": len(rows)}}); err != nil {
			return err
		}
		if err := s.enqueue(ctx, full.Donor.Email, "receipt", map[string]string{
			"name": full.Donor.Name, "receipt_no": receipt, "amount": utils.FormatINR(d.Amount),
			"campaign": full.Campaign.Title, "ngo": full.Campaign.NGO.Name,
			"date": now.In(istZone).Format("02 Jan 2006"), "donations_url": s.cfg.FrontendURL + "/donations",
		}); err != nil {
			return err
		}
		changed = true
		return nil
	})
	if err != nil {
		return false, utils.AsAppError(err)
	}
	return changed, nil
}

// markFailed records a failed payment attempt. Only an initiated donation can fail; the
// campaign totals and allocations are untouched (AC4.8).
func (s *DonationService) markFailed(ctx context.Context, donationID uuid.UUID, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "The payment was not completed."
	}
	if len([]rune(reason)) > 300 {
		reason = string([]rune(reason)[:300])
	}
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		d, err := s.donations.GetByIDForUpdate(ctx, donationID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil
			}
			return err
		}
		if d.Status != models.DonationInitiated {
			return nil
		}
		d.Status, d.FailureReason = models.DonationFailed, &reason
		if err := s.donations.Save(ctx, d); err != nil {
			return err
		}
		return s.audit.Record(ctx, AuditEntry{Action: "donation.failed", EntityType: "donation", EntityID: d.ID.String(),
			Before: map[string]any{"status": models.DonationInitiated},
			After:  map[string]any{"status": models.DonationFailed, "reason": reason}})
	})
	if err != nil {
		return utils.AsAppError(err)
	}
	return nil
}

// MockPayment is the result of the test checkout of the mock gateway.
type MockPayment struct {
	Outcome   string // success | failed
	PaymentID string
	Signature string
}

// MockPay lets the built-in test checkout "pay" or "fail" a donation. For a success it only
// returns the payment id and signature the real checkout would produce; the browser then calls
// Verify like it does with Razorpay, so the same verification code runs.
func (s *DonationService) MockPay(ctx context.Context, actor models.Actor, donationID uuid.UUID, outcome string) (*MockPayment, error) {
	sim, ok := s.provider.(payment.Simulator)
	if !ok {
		return nil, utils.NotFound("")
	}
	if outcome != "success" && outcome != "failed" {
		return nil, utils.FieldValidation("outcome", "must be success or failed")
	}
	d, err := s.donations.GetByID(ctx, donationID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.NotFound("That donation does not exist.")
		}
		return nil, utils.Internal(err)
	}
	if d.DonorID != actor.ID {
		return nil, utils.NotFound("That donation does not exist.")
	}
	if d.Status != models.DonationInitiated && d.Status != models.DonationFailed {
		return nil, utils.Conflict("This donation has already been paid.")
	}
	if d.GatewayOrderID == nil {
		return nil, utils.Conflict("This donation has no open payment order.")
	}
	if outcome == "failed" {
		if err := s.markFailed(ctx, d.ID, "Payment declined (simulated test failure)."); err != nil {
			return nil, err
		}
		return &MockPayment{Outcome: "failed"}, nil
	}
	paymentID, sig := sim.SimulatePayment(*d.GatewayOrderID)
	return &MockPayment{Outcome: "success", PaymentID: paymentID, Signature: sig}, nil
}
