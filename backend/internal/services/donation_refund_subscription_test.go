package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/providers/payment"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/testutil"
)

// ---------------------------------------------------------------- refund (AC4.9)

func TestRefund_ReversesEverythingAndIsAudited(t *testing.T) {
	e := newDonationEnv(t)
	testutil.Milestones(t, e.camp.ID, "50000", "50000")
	admin := testutil.ActorOf(testutil.Admin(t, e.a))

	other := testutil.Donor(t, e.a)
	otherRes, err := e.a.Donations.Donate(ctx, testutil.ActorOf(other), e.camp.ID, services.DonateInput{Amount: "300"})
	require.NoError(t, err)
	testutil.Pay(t, e.a, other, otherRes.Donation.ID)
	paid := testutil.Pay(t, e.a, e.donor, e.donate(t, "1000").Donation.ID)
	eqMoney(t, "1300", e.raised(t))

	res, err := e.a.Donations.Refund(ctx, admin, paid.Donation.ID, "Donor asked for a refund within 24h")
	require.NoError(t, err)
	d := res.Donation
	assert.Equal(t, models.DonationRefunded, d.Status)
	require.NotNil(t, d.RefundedAt)
	require.NotNil(t, d.GatewayRefundID)
	assert.Contains(t, *d.GatewayRefundID, "rfnd_mock_")
	require.NotNil(t, d.ReceiptNo, "the receipt number stays")

	eqMoney(t, "300", e.raised(t), "only the refunded amount is removed")
	require.Len(t, d.Allocations, 2)
	for _, a := range d.Allocations {
		assert.Equal(t, models.AllocationReversed, a.Status)
	}
	assert.Equal(t, 2, dbCount(t, "SELECT count(*) FROM allocations WHERE donation_id = ? AND status = 'reserved'", otherRes.Donation.ID), "the other donation is untouched")

	var action, role, after string
	require.NoError(t, testutil.DB(t).Raw("SELECT action, actor_role, after_json::text FROM audit_logs WHERE action = 'donation.refund' AND entity_id = ?", d.ID.String()).
		Row().Scan(&action, &role, &after))
	assert.Equal(t, "platform_admin", role)
	assert.Contains(t, after, "Donor asked for a refund within 24h")
	assert.Contains(t, after, "refunded")

	// the receipt can still be printed, now marked refunded
	r, err := e.a.Donations.ForReceipt(ctx, e.actor(), d.ID)
	require.NoError(t, err)
	assert.Equal(t, models.DonationRefunded, r.Status)

	// a second refund is refused and changes nothing
	_, err = e.a.Donations.Refund(ctx, admin, d.ID, "again")
	assert.Equal(t, 409, appErr(t, err).Status)
	eqMoney(t, "300", e.raised(t))
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM audit_logs WHERE action = 'donation.refund' AND entity_id = ?", d.ID.String()))
}

func TestRefund_GuardRails(t *testing.T) {
	e := newDonationEnv(t)
	admin := testutil.ActorOf(testutil.Admin(t, e.a))
	paid := testutil.Pay(t, e.a, e.donor, e.donate(t, "500").Donation.ID)
	initiated := e.donate(t, "500")

	// only the platform admin
	for _, who := range []models.Actor{e.actor(), testutil.ActorOf(e.owner)} {
		_, err := e.a.Donations.Refund(ctx, who, paid.Donation.ID, "please")
		assert.Equal(t, 403, appErr(t, err).Status, who.Role)
	}
	// reason is mandatory and bounded
	_, err := e.a.Donations.Refund(ctx, admin, paid.Donation.ID, "   ")
	assert.Equal(t, []string{"reason"}, fieldsOf(appErr(t, err)))
	_, err = e.a.Donations.Refund(ctx, admin, paid.Donation.ID, string(make([]rune, 501)))
	assert.Equal(t, 422, appErr(t, err).Status)
	// unpaid and unknown donations
	_, err = e.a.Donations.Refund(ctx, admin, initiated.Donation.ID, "no payment yet")
	assert.Equal(t, 409, appErr(t, err).Status)
	_, err = e.a.Donations.Refund(ctx, admin, uuid.New(), "who?")
	assert.Equal(t, 404, appErr(t, err).Status)

	// money already released to a milestone cannot be pulled back
	require.NoError(t, testutil.DB(t).Exec("UPDATE allocations SET status = 'released', released_at = now() WHERE donation_id = ?", paid.Donation.ID).Error)
	_, err = e.a.Donations.Refund(ctx, admin, paid.Donation.ID, "too late")
	ae := appErr(t, err)
	assert.Equal(t, 409, ae.Status)
	assert.Contains(t, ae.Message, "released")
	eqMoney(t, "500", e.raised(t))
}

type failingRefundProvider struct{ payment.Provider }

func (failingRefundProvider) Refund(context.Context, string, int64) (string, error) {
	return "", errors.New("gateway down")
}

func TestRefund_GatewayFailureChangesNothing(t *testing.T) {
	e := newDonationEnv(t)
	paid := testutil.Pay(t, e.a, e.donor, e.donate(t, "500").Donation.ID)
	db := testutil.DB(t)
	svc := services.NewDonationService(repositories.NewDonationRepository(db), repositories.NewAllocationRepository(db),
		repositories.NewCampaignRepository(db), repositories.NewMilestoneRepository(db), repositories.NewOutboxRepository(db),
		services.NewAuditService(repositories.NewAuditLogRepository(db)), repositories.NewTransactor(db),
		failingRefundProvider{e.a.Payments}, services.DonationConfig{})

	_, err := svc.Refund(ctx, testutil.ActorOf(testutil.Admin(t, e.a)), paid.Donation.ID, "try")
	assert.Equal(t, 503, appErr(t, err).Status)

	got, _ := e.a.Donations.Get(ctx, e.actor(), paid.Donation.ID)
	assert.Equal(t, models.DonationSuccess, got.Donation.Status)
	assert.Nil(t, got.Donation.GatewayRefundID)
	eqMoney(t, "500", e.raised(t))
	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM audit_logs WHERE action = 'donation.refund' AND entity_id = ?", paid.Donation.ID.String()))
	for _, a := range got.Donation.Allocations {
		assert.Equal(t, models.AllocationReserved, a.Status)
	}
}

// ---------------------------------------------------------------- monthly gifts (FR-4.8)

func TestSubscribe_CreatesMonthlyGiftWithFirstPayment(t *testing.T) {
	e := newDonationEnv(t)
	before := time.Now()
	res, err := e.a.Subscriptions.Subscribe(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: "300"})
	require.NoError(t, err)

	sub := res.Subscription
	assert.Equal(t, models.SubscriptionActive, sub.Status)
	assert.Equal(t, models.FrequencyMonthly, sub.Frequency)
	eqMoney(t, "300", sub.Amount)
	assert.WithinDuration(t, before.AddDate(0, 1, 0), sub.NextChargeAt, 5*time.Second)

	first := res.First.Donation
	assert.Equal(t, models.DonationRecurring, first.Type)
	assert.Equal(t, models.DonationInitiated, first.Status)
	require.NotNil(t, first.SubscriptionID)
	assert.Equal(t, sub.ID, *first.SubscriptionID)

	done := testutil.Pay(t, e.a, e.donor, first.ID)
	assert.Equal(t, models.DonationSuccess, done.Donation.Status)
	eqMoney(t, "300", e.raised(t))
}

func TestSubscribe_Validation(t *testing.T) {
	e := newDonationEnv(t)
	_, err := e.a.Subscriptions.Subscribe(ctx, testutil.ActorOf(e.owner), e.camp.ID, services.DonateInput{Amount: "300"})
	assert.Equal(t, 403, appErr(t, err).Status)
	_, err = e.a.Subscriptions.Subscribe(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: "50"})
	assert.Equal(t, []string{"amount"}, fieldsOf(appErr(t, err)))
	_, err = e.a.Subscriptions.Subscribe(ctx, e.actor(), uuid.New(), services.DonateInput{Amount: "300"})
	assert.Equal(t, 404, appErr(t, err).Status)
	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM subscriptions WHERE donor_id = ?", e.donor.User.ID), "a failed request leaves no subscription behind")
}

func makeDue(t *testing.T, subID uuid.UUID) {
	t.Helper()
	require.NoError(t, testutil.DB(t).Exec("UPDATE subscriptions SET next_charge_at = now() - interval '1 hour' WHERE id = ?", subID).Error)
}

func TestRunDue_CreatesOneDonationPerCycleAndEmailsALink(t *testing.T) {
	e := newDonationEnv(t)
	res, err := e.a.Subscriptions.Subscribe(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: "300"})
	require.NoError(t, err)
	subID := res.Subscription.ID
	testutil.Pay(t, e.a, e.donor, res.First.Donation.ID)

	// not due yet: nothing happens
	_, err = e.a.Subscriptions.RunDue(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM donations WHERE subscription_id = ?", subID))

	makeDue(t, subID)
	n, err := e.a.Subscriptions.RunDue(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, n, 1)
	assert.Equal(t, 2, dbCount(t, "SELECT count(*) FROM donations WHERE subscription_id = ?", subID))

	var donationID uuid.UUID
	require.NoError(t, testutil.DB(t).Raw("SELECT id FROM donations WHERE subscription_id = ? AND status = 'initiated'", subID).Row().Scan(&donationID))
	var payload string
	require.NoError(t, testutil.DB(t).Raw("SELECT payload FROM email_outbox WHERE template = 'recurring_payment_link' AND to_email = ?", e.donor.User.Email).Scan(&payload).Error)
	assert.Contains(t, payload, "/pay/"+donationID.String())
	assert.Contains(t, payload, "₹300.00")

	var next time.Time
	require.NoError(t, testutil.DB(t).Raw("SELECT next_charge_at FROM subscriptions WHERE id = ?", subID).Scan(&next).Error)
	assert.True(t, next.After(time.Now().AddDate(0, 0, 25)), "next charge is about a month away: %s", next)

	// running again in the same cycle creates nothing
	_, err = e.a.Subscriptions.RunDue(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, dbCount(t, "SELECT count(*) FROM donations WHERE subscription_id = ?", subID))

	// the donor pays the emailed link like any donation
	got, err := e.a.Donations.Get(ctx, e.actor(), donationID)
	require.NoError(t, err)
	require.NotNil(t, got.Checkout)
	done := testutil.Pay(t, e.a, e.donor, donationID)
	assert.Equal(t, models.DonationSuccess, done.Donation.Status)
	eqMoney(t, "600", e.raised(t))
}

func TestRunDue_ConcurrentRunsBillTheCycleOnce(t *testing.T) {
	e := newDonationEnv(t)
	res, err := e.a.Subscriptions.Subscribe(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: "300"})
	require.NoError(t, err)
	makeDue(t, res.Subscription.ID)

	done := make(chan error, 4)
	for i := 0; i < 4; i++ {
		go func() { _, err := e.a.Subscriptions.RunDue(ctx); done <- err }()
	}
	for i := 0; i < 4; i++ {
		require.NoError(t, <-done)
	}
	assert.Equal(t, 2, dbCount(t, "SELECT count(*) FROM donations WHERE subscription_id = ?", res.Subscription.ID), "first payment + exactly one new cycle")
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM email_outbox WHERE template = 'recurring_payment_link' AND to_email = ?", e.donor.User.Email))
}

func TestRunDue_PausesWhenCampaignCannotReceiveMoney(t *testing.T) {
	e := newDonationEnv(t)
	res, err := e.a.Subscriptions.Subscribe(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: "300"})
	require.NoError(t, err)
	makeDue(t, res.Subscription.ID)
	require.NoError(t, testutil.DB(t).Exec("UPDATE campaigns SET status = 'closed', closed_at = now() WHERE id = ?", e.camp.ID).Error)

	_, err = e.a.Subscriptions.RunDue(ctx)
	require.NoError(t, err)
	var status string
	require.NoError(t, testutil.DB(t).Raw("SELECT status FROM subscriptions WHERE id = ?", res.Subscription.ID).Scan(&status).Error)
	assert.Equal(t, "paused", status)
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM donations WHERE subscription_id = ?", res.Subscription.ID), "no new donation")
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM audit_logs WHERE action = 'subscription.pause' AND entity_id = ?", res.Subscription.ID.String()))
}

func TestCancelSubscription(t *testing.T) {
	e := newDonationEnv(t)
	res, err := e.a.Subscriptions.Subscribe(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: "300"})
	require.NoError(t, err)
	id := res.Subscription.ID

	_, err = e.a.Subscriptions.Cancel(ctx, testutil.ActorOf(testutil.Donor(t, e.a)), id)
	assert.Equal(t, 404, appErr(t, err).Status, "someone else's gift")

	s, err := e.a.Subscriptions.Cancel(ctx, e.actor(), id)
	require.NoError(t, err)
	assert.Equal(t, models.SubscriptionCancelled, s.Status)
	s, err = e.a.Subscriptions.Cancel(ctx, e.actor(), id)
	require.NoError(t, err, "cancelling twice is fine")
	assert.Equal(t, models.SubscriptionCancelled, s.Status)
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM audit_logs WHERE action = 'subscription.cancel' AND entity_id = ?", id.String()))

	makeDue(t, id)
	_, err = e.a.Subscriptions.RunDue(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM donations WHERE subscription_id = ?", id), "a cancelled gift is never billed")

	list, err := e.a.Subscriptions.ListMine(ctx, e.actor())
	require.NoError(t, err)
	require.Len(t, list, 1)
	other, _ := e.a.Subscriptions.ListMine(ctx, testutil.ActorOf(testutil.Donor(t, e.a)))
	assert.Empty(t, other)
}
