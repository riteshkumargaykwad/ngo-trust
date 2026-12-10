package services_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/app"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/providers/payment"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/testutil"
	"github.com/trust-ngo/backend/internal/utils"
)

// ---------------------------------------------------------------- fixtures

type donationEnv struct {
	a     *app.App
	owner *services.AuthResult
	donor *services.AuthResult
	camp  *models.Campaign // with tiers: "Screening" 500.00 and "Surgery" 5000.00; min donation 100.00
}

func newDonationEnv(t *testing.T) *donationEnv {
	t.Helper()
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	testutil.VerifiedNGO(t, a, owner)
	cat := testutil.Category(t, a)
	camp := testutil.PublishedCampaign(t, a, owner, cat.ID, "Eye camp "+testutil.Token())
	full, err := a.Campaign.Get(ctx, nil, camp.ID)
	require.NoError(t, err)
	return &donationEnv{a: a, owner: owner, donor: testutil.Donor(t, a), camp: full}
}

func (e *donationEnv) actor() models.Actor { return testutil.ActorOf(e.donor) }

func (e *donationEnv) tier(label string) models.DonationTier {
	for _, tr := range e.camp.Tiers {
		if tr.Label == label {
			return tr
		}
	}
	panic("no tier " + label)
}

func (e *donationEnv) donate(t *testing.T, amount string) *services.DonationResult {
	t.Helper()
	res, err := e.a.Donations.Donate(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: amount})
	require.NoError(t, err)
	return res
}

func (e *donationEnv) raised(t *testing.T) decimal.Decimal { return raisedOf(t, e.camp.ID) }

func raisedOf(t *testing.T, id uuid.UUID) decimal.Decimal {
	t.Helper()
	var d decimal.Decimal
	require.NoError(t, testutil.DB(t).Raw("SELECT raised_amount FROM campaigns WHERE id = ?", id).Scan(&d).Error)
	return d
}

func dbCount(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, testutil.DB(t).Raw(query, args...).Scan(&n).Error)
	return n
}

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func eqMoney(t *testing.T, want string, got decimal.Decimal, msg ...any) {
	t.Helper()
	assert.True(t, dec(want).Equal(got), "want %s got %s %v", want, got, msg)
}

func webhook(t *testing.T, event, orderID, paymentID, reason string) ([]byte, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"event": event, "order_id": orderID, "payment_id": paymentID, "reason": reason})
	require.NoError(t, err)
	return body, payment.SignWebhook(testutil.MockSecret, body)
}

// ---------------------------------------------------------------- creating a donation (FR-4.1, FR-4.2)

func TestDonate_CreatesInitiatedDonationWithOrder(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "750")

	d := res.Donation
	assert.Equal(t, models.DonationInitiated, d.Status)
	assert.Equal(t, models.DonationOneTime, d.Type)
	assert.Equal(t, "INR", d.Currency)
	eqMoney(t, "750", d.Amount)
	assert.Nil(t, d.ReceiptNo)
	require.NotNil(t, res.Checkout)
	assert.Equal(t, "mock", res.Checkout.Provider)
	assert.Equal(t, int64(75000), res.Checkout.AmountPaise)
	assert.Contains(t, res.Checkout.OrderID, "order_mock_")
	eqMoney(t, "0", e.raised(t), "an unpaid donation raises nothing")
	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM allocations WHERE donation_id = ?", d.ID))
}

func TestDonate_ByTier(t *testing.T) {
	e := newDonationEnv(t)
	tr := e.tier("Surgery")
	res, err := e.a.Donations.Donate(ctx, e.actor(), e.camp.ID, services.DonateInput{TierID: tr.ID.String(), Anonymous: true})
	require.NoError(t, err)
	eqMoney(t, "5000", res.Donation.Amount)
	require.NotNil(t, res.Donation.TierID)
	assert.Equal(t, tr.ID, *res.Donation.TierID)
	assert.True(t, res.Donation.IsAnonymous)

	// amount may be repeated if it equals the tier
	_, err = e.a.Donations.Donate(ctx, e.actor(), e.camp.ID, services.DonateInput{TierID: tr.ID.String(), Amount: "5000.00"})
	require.NoError(t, err)
}

func TestDonate_Validation(t *testing.T) {
	e := newDonationEnv(t)
	screening := e.tier("Screening")
	cases := []struct {
		name  string
		in    services.DonateInput
		field string
	}{
		{"no amount", services.DonateInput{}, "amount"},
		{"below minimum", services.DonateInput{Amount: "99.99"}, "amount"},
		{"zero", services.DonateInput{Amount: "0"}, "amount"},
		{"above maximum", services.DonateInput{Amount: "1000000.01"}, "amount"},
		{"not a number", services.DonateInput{Amount: "five hundred"}, "amount"},
		{"negative", services.DonateInput{Amount: "-500"}, "amount"},
		{"float exponent", services.DonateInput{Amount: "1e3"}, "amount"},
		{"three decimals", services.DonateInput{Amount: "500.001"}, "amount"},
		{"tier mismatch", services.DonateInput{TierID: screening.ID.String(), Amount: "400"}, "amount"},
		{"unknown tier", services.DonateInput{TierID: uuid.NewString()}, "tier_id"},
		{"malformed tier", services.DonateInput{TierID: "nope"}, "tier_id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := e.a.Donations.Donate(ctx, e.actor(), e.camp.ID, c.in)
			ae := appErr(t, err)
			assert.Equal(t, 422, ae.Status)
			assert.Equal(t, []string{c.field}, fieldsOf(ae))
		})
	}
	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM donations WHERE campaign_id = ?", e.camp.ID), "nothing was created")

	// the boundaries themselves are accepted
	for _, ok := range []string{"100", "100.00", "1000000"} {
		_, err := e.a.Donations.Donate(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: ok})
		assert.NoError(t, err, ok)
	}
}

func TestDonate_OnlyDonors(t *testing.T) {
	e := newDonationEnv(t)
	for _, who := range []models.Actor{testutil.ActorOf(e.owner), testutil.ActorOf(testutil.Admin(t, e.a))} {
		_, err := e.a.Donations.Donate(ctx, who, e.camp.ID, services.DonateInput{Amount: "500"})
		assert.Equal(t, 403, appErr(t, err).Status, who.Role)
	}
}

func TestDonate_CampaignMustBeActiveAndNotEnded(t *testing.T) {
	e := newDonationEnv(t)

	// unknown campaign
	_, err := e.a.Donations.Donate(ctx, e.actor(), uuid.New(), services.DonateInput{Amount: "500"})
	assert.Equal(t, 404, appErr(t, err).Status)

	// draft
	draft, err := e.a.Campaign.Create(ctx, testutil.ActorOf(e.owner), testutil.CampaignInput(e.camp.CategoryID, "Draft "+testutil.Token()))
	require.NoError(t, err)
	_, err = e.a.Donations.Donate(ctx, e.actor(), draft.ID, services.DonateInput{Amount: "500"})
	assert.Equal(t, 409, appErr(t, err).Status, "draft")

	// closed
	require.NoError(t, testutil.DB(t).Exec("UPDATE campaigns SET status = 'closed', closed_at = now() WHERE id = ?", e.camp.ID).Error)
	_, err = e.a.Donations.Donate(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: "500"})
	ae := appErr(t, err)
	assert.Equal(t, 409, ae.Status, "closed")
	assert.Contains(t, ae.Message, "not accepting")

	// expired: a still-active campaign whose end date has passed
	e2 := newDonationEnv(t)
	e2.a.Donations.SetClock(func() time.Time { return time.Now().UTC().AddDate(0, 0, 31) })
	_, err = e2.a.Donations.Donate(ctx, e2.actor(), e2.camp.ID, services.DonateInput{Amount: "500"})
	ae = appErr(t, err)
	assert.Equal(t, 409, ae.Status, "expired")
	assert.Contains(t, ae.Message, "ended")
	// on the end date itself donations are still accepted
	e2.a.Donations.SetClock(func() time.Time { return time.Now().UTC().AddDate(0, 0, 30) })
	_, err = e2.a.Donations.Donate(ctx, e2.actor(), e2.camp.ID, services.DonateInput{Amount: "500"})
	assert.NoError(t, err)

	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM donations WHERE campaign_id IN (?, ?)", e.camp.ID, draft.ID))
}

// ---------------------------------------------------------------- success (AC4.1)

func TestVerify_SuccessUpdatesEverythingTogether(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "1250.50")
	done := testutil.Pay(t, e.a, e.donor, res.Donation.ID)

	d := done.Donation
	assert.Equal(t, models.DonationSuccess, d.Status)
	require.NotNil(t, d.ReceiptNo)
	assert.Regexp(t, `^TN-\d{4}-\d{6}$`, *d.ReceiptNo)
	require.NotNil(t, d.PaidAt)
	require.NotNil(t, d.GatewayPaymentID)
	assert.Nil(t, done.Checkout, "a paid donation has nothing left to pay")
	eqMoney(t, "1250.50", e.raised(t))

	// no milestones yet: the whole amount sits in the campaign pool
	require.Len(t, d.Allocations, 1)
	assert.Nil(t, d.Allocations[0].MilestoneID)
	assert.Equal(t, models.AllocationReserved, d.Allocations[0].Status)
	eqMoney(t, "1250.50", d.Allocations[0].Amount)

	// audit row with the donor as actor
	var action, role string
	require.NoError(t, testutil.DB(t).Raw("SELECT action, actor_role FROM audit_logs WHERE entity_type = 'donation' AND entity_id = ?", d.ID.String()).
		Row().Scan(&action, &role))
	assert.Equal(t, "donation.success", action)
	assert.Equal(t, "donor", role)

	// receipt email queued for the donor, once
	var payload string
	require.Equal(t, 1, dbCount(t, "SELECT count(*) FROM email_outbox WHERE template = 'receipt' AND to_email = ?", e.donor.User.Email))
	require.NoError(t, testutil.DB(t).Raw("SELECT payload FROM email_outbox WHERE template = 'receipt' AND to_email = ?", e.donor.User.Email).Scan(&payload).Error)
	assert.Contains(t, payload, *d.ReceiptNo)
	assert.Contains(t, payload, "₹1,250.50")
	assert.Contains(t, payload, e.camp.Title)
}

func TestVerify_AllocatesAcrossMilestonesByBudget(t *testing.T) {
	e := newDonationEnv(t)
	ms := testutil.Milestones(t, e.camp.ID, "60000", "30000", "10000")
	done := testutil.Pay(t, e.a, e.donor, e.donate(t, "1000.01").Donation.ID)

	allocs := done.Donation.Allocations
	require.Len(t, allocs, 3)
	sum := decimal.Zero
	got := map[uuid.UUID]decimal.Decimal{}
	for _, a := range allocs {
		require.NotNil(t, a.MilestoneID)
		got[*a.MilestoneID] = a.Amount
		sum = sum.Add(a.Amount)
		assert.Equal(t, models.AllocationReserved, a.Status)
	}
	eqMoney(t, "1000.01", sum, "allocations add up to the donation exactly")
	eqMoney(t, "600.01", got[ms[0].ID])
	eqMoney(t, "300.00", got[ms[1].ID])
	eqMoney(t, "100.00", got[ms[2].ID])
}

func TestVerify_ReceiptNumbersAreUniqueAndIncrease(t *testing.T) {
	e := newDonationEnv(t)
	var prev string
	for i := 0; i < 3; i++ {
		d := testutil.Pay(t, e.a, e.donor, e.donate(t, "200").Donation.ID).Donation
		assert.Greater(t, *d.ReceiptNo, prev)
		prev = *d.ReceiptNo
	}
}

// ---------------------------------------------------------------- invalid signature (AC4.2)

func TestVerify_InvalidSignatureChangesNothing(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "500")
	id := res.Donation.ID
	pay, err := e.a.Donations.MockPay(ctx, e.actor(), id, "success")
	require.NoError(t, err)

	attempts := map[string]services.VerifyInput{
		"wrong signature":              {DonationID: id.String(), OrderID: res.Checkout.OrderID, PaymentID: pay.PaymentID, Signature: strings.Repeat("0", 64)},
		"signature of another payment": {DonationID: id.String(), OrderID: res.Checkout.OrderID, PaymentID: pay.PaymentID + "x", Signature: pay.Signature},
		"order id of another donation": {DonationID: id.String(), OrderID: "order_mock_other", PaymentID: pay.PaymentID, Signature: pay.Signature},
	}
	for name, in := range attempts {
		_, err := e.a.Donations.Verify(ctx, e.actor(), in)
		ae := appErr(t, err)
		assert.Equal(t, 400, ae.Status, name)
	}

	d, err := e.a.Donations.Get(ctx, e.actor(), id)
	require.NoError(t, err)
	assert.Equal(t, models.DonationInitiated, d.Donation.Status)
	assert.Nil(t, d.Donation.ReceiptNo)
	assert.Nil(t, d.Donation.GatewayPaymentID)
	eqMoney(t, "0", e.raised(t))
	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM allocations WHERE donation_id = ?", id))
	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM audit_logs WHERE entity_type = 'donation' AND entity_id = ?", id.String()))
	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM email_outbox WHERE template = 'receipt' AND to_email = ?", e.donor.User.Email))

	// the genuine signature still works afterwards
	_, err = e.a.Donations.Verify(ctx, e.actor(), services.VerifyInput{DonationID: id.String(), OrderID: res.Checkout.OrderID,
		PaymentID: pay.PaymentID, Signature: pay.Signature})
	require.NoError(t, err)
}

func TestVerify_RequiredFieldsAndOwnership(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "500")
	pay, _ := e.a.Donations.MockPay(ctx, e.actor(), res.Donation.ID, "success")
	good := services.VerifyInput{DonationID: res.Donation.ID.String(), OrderID: res.Checkout.OrderID, PaymentID: pay.PaymentID, Signature: pay.Signature}

	bad := good
	bad.Signature = ""
	assert.Equal(t, []string{"signature"}, fieldsOf(appErr(t, errOf(e.a.Donations.Verify(ctx, e.actor(), bad)))))
	bad = good
	bad.DonationID = "nope"
	assert.Equal(t, []string{"donation_id"}, fieldsOf(appErr(t, errOf(e.a.Donations.Verify(ctx, e.actor(), bad)))))

	// somebody else's donation looks like it does not exist
	other := testutil.Donor(t, e.a)
	_, err := e.a.Donations.Verify(ctx, testutil.ActorOf(other), good)
	assert.Equal(t, 404, appErr(t, err).Status)
	_, err = e.a.Donations.MockPay(ctx, testutil.ActorOf(other), res.Donation.ID, "success")
	assert.Equal(t, 404, appErr(t, err).Status)
}

func errOf(_ *services.DonationResult, err error) error { return err }

func TestVerify_IsIdempotent(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "500")
	pay, err := e.a.Donations.MockPay(ctx, e.actor(), res.Donation.ID, "success")
	require.NoError(t, err)
	in := services.VerifyInput{DonationID: res.Donation.ID.String(), OrderID: res.Checkout.OrderID, PaymentID: pay.PaymentID, Signature: pay.Signature}

	first, err := e.a.Donations.Verify(ctx, e.actor(), in)
	require.NoError(t, err)
	second, err := e.a.Donations.Verify(ctx, e.actor(), in)
	require.NoError(t, err)
	assert.Equal(t, *first.Donation.ReceiptNo, *second.Donation.ReceiptNo)
	eqMoney(t, "500", e.raised(t), "counted once")
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM email_outbox WHERE template = 'receipt' AND to_email = ?", e.donor.User.Email))

	// a different (also valid) payment for the same, already paid donation is refused
	other, sig := e.a.Payments.(payment.Simulator).SimulatePayment(res.Checkout.OrderID)
	_, err = e.a.Donations.Verify(ctx, e.actor(), services.VerifyInput{DonationID: in.DonationID, OrderID: in.OrderID, PaymentID: other, Signature: sig})
	assert.Equal(t, 409, appErr(t, err).Status)
	eqMoney(t, "500", e.raised(t))

	// and a paid donation cannot be paid through the mock checkout again
	_, err = e.a.Donations.MockPay(ctx, e.actor(), res.Donation.ID, "success")
	assert.Equal(t, 409, appErr(t, err).Status)
}

func TestVerify_SamePaymentIDCannotPayTwoDonations(t *testing.T) {
	e := newDonationEnv(t)
	a1, a2 := e.donate(t, "500"), e.donate(t, "700")
	sim := e.a.Payments.(payment.Simulator)
	payID, sig1 := sim.SimulatePayment(a1.Checkout.OrderID)
	_, err := e.a.Donations.Verify(ctx, e.actor(), services.VerifyInput{DonationID: a1.Donation.ID.String(), OrderID: a1.Checkout.OrderID, PaymentID: payID, Signature: sig1})
	require.NoError(t, err)

	// the attacker re-uses the payment id of donation 1 for donation 2 (signature made with the mock secret)
	forged := hmacSig(a2.Checkout.OrderID, payID)
	_, err = e.a.Donations.Verify(ctx, e.actor(), services.VerifyInput{DonationID: a2.Donation.ID.String(), OrderID: a2.Checkout.OrderID, PaymentID: payID, Signature: forged})
	assert.Equal(t, 409, appErr(t, err).Status)
	eqMoney(t, "500", e.raised(t))
	got, _ := e.a.Donations.Get(ctx, e.actor(), a2.Donation.ID)
	assert.Equal(t, models.DonationInitiated, got.Donation.Status)
}

// ---------------------------------------------------------------- webhook (AC4.3)

func TestWebhook_CapturedCompletesAndRepeatsAreNoOps(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "900")
	body, sig := webhook(t, "payment.captured", res.Checkout.OrderID, "pay_hook_1", "")

	for i := 0; i < 4; i++ {
		require.NoError(t, e.a.Donations.HandleWebhook(ctx, body, sig), "delivery %d", i+1)
	}
	got, err := e.a.Donations.Get(ctx, e.actor(), res.Donation.ID)
	require.NoError(t, err)
	assert.Equal(t, models.DonationSuccess, got.Donation.Status)
	assert.Equal(t, "pay_hook_1", *got.Donation.GatewayPaymentID)
	eqMoney(t, "900", e.raised(t), "four deliveries, counted once")
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM allocations WHERE donation_id = ?", res.Donation.ID))
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM audit_logs WHERE action = 'donation.success' AND entity_id = ?", res.Donation.ID.String()))
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM email_outbox WHERE template = 'receipt' AND to_email = ?", e.donor.User.Email))

	// the donor's later verify call for the same payment is also a no-op
	var role *string
	require.NoError(t, testutil.DB(t).Raw("SELECT actor_role FROM audit_logs WHERE action = 'donation.success' AND entity_id = ?", res.Donation.ID.String()).Row().Scan(&role))
	assert.Nil(t, role, "a webhook is a system action, not a user action")
}

func TestWebhook_ConcurrentDuplicatesCountOnce(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "400")
	body, sig := webhook(t, "payment.captured", res.Checkout.OrderID, "pay_race", "")

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	start := make(chan struct{})
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs <- e.a.Donations.HandleWebhook(ctx, body, sig)
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		assert.NoError(t, err)
	}
	eqMoney(t, "400", e.raised(t))
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM donations WHERE id = ? AND status = 'success'", res.Donation.ID))
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM allocations WHERE donation_id = ?", res.Donation.ID))
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM email_outbox WHERE template = 'receipt' AND to_email = ?", e.donor.User.Email))
	assert.Equal(t, 1, dbCount(t, "SELECT count(*) FROM audit_logs WHERE action = 'donation.success' AND entity_id = ?", res.Donation.ID.String()))
}

func TestWebhook_RejectsBadSignatureAndIgnoresUnknown(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "500")
	body, _ := webhook(t, "payment.captured", res.Checkout.OrderID, "pay_evil", "")

	for _, sig := range []string{"", "abc", payment.SignWebhook("wrong-secret", body)} {
		assert.Equal(t, 400, appErr(t, e.a.Donations.HandleWebhook(ctx, body, sig)).Status)
	}
	// a body tampered with after signing
	_, goodSig := webhook(t, "payment.captured", res.Checkout.OrderID, "pay_ok", "")
	assert.Equal(t, 400, appErr(t, e.a.Donations.HandleWebhook(ctx, body, goodSig)).Status)

	got, _ := e.a.Donations.Get(ctx, e.actor(), res.Donation.ID)
	assert.Equal(t, models.DonationInitiated, got.Donation.Status)
	eqMoney(t, "0", e.raised(t))

	// valid signature but an order we never created, an event we do not use, and a captured event without payment id
	b1, s1 := webhook(t, "payment.captured", "order_unknown", "pay_x", "")
	assert.NoError(t, e.a.Donations.HandleWebhook(ctx, b1, s1))
	b2, s2 := webhook(t, "refund.created", res.Checkout.OrderID, "pay_x", "")
	assert.NoError(t, e.a.Donations.HandleWebhook(ctx, b2, s2))
	b3, s3 := webhook(t, "payment.captured", res.Checkout.OrderID, "", "")
	assert.Equal(t, 400, appErr(t, e.a.Donations.HandleWebhook(ctx, b3, s3)).Status)
	junk := []byte("{not json")
	assert.Equal(t, 400, appErr(t, e.a.Donations.HandleWebhook(ctx, junk, payment.SignWebhook(testutil.MockSecret, junk))).Status)
}

// ---------------------------------------------------------------- failed payment (AC4.8)

func TestFailedPayment_LeavesTotalsUntouchedAndCanBeRetried(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "800")
	id := res.Donation.ID

	out, err := e.a.Donations.MockPay(ctx, e.actor(), id, "failed")
	require.NoError(t, err)
	assert.Equal(t, "failed", out.Outcome)
	got, _ := e.a.Donations.Get(ctx, e.actor(), id)
	assert.Equal(t, models.DonationFailed, got.Donation.Status)
	require.NotNil(t, got.Donation.FailureReason)
	assert.Contains(t, *got.Donation.FailureReason, "declined")
	assert.Nil(t, got.Donation.ReceiptNo)
	require.NotNil(t, got.Checkout, "a failed donation can be retried with the same order")
	eqMoney(t, "0", e.raised(t))
	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM allocations WHERE donation_id = ?", id))
	assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM email_outbox WHERE template = 'receipt' AND to_email = ?", e.donor.User.Email))

	done := testutil.Pay(t, e.a, e.donor, id)
	assert.Equal(t, models.DonationSuccess, done.Donation.Status)
	assert.Nil(t, done.Donation.FailureReason)
	eqMoney(t, "800", e.raised(t))
}

func TestWebhook_FailedEventOnlyAffectsInitiatedDonations(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "500")
	body, sig := webhook(t, "payment.failed", res.Checkout.OrderID, "pay_f", "Insufficient funds")
	require.NoError(t, e.a.Donations.HandleWebhook(ctx, body, sig))
	got, _ := e.a.Donations.Get(ctx, e.actor(), res.Donation.ID)
	assert.Equal(t, models.DonationFailed, got.Donation.Status)
	assert.Equal(t, "Insufficient funds", *got.Donation.FailureReason)

	// a late "captured" for the same order recovers it
	cb, cs := webhook(t, "payment.captured", res.Checkout.OrderID, "pay_late", "")
	require.NoError(t, e.a.Donations.HandleWebhook(ctx, cb, cs))
	got, _ = e.a.Donations.Get(ctx, e.actor(), res.Donation.ID)
	assert.Equal(t, models.DonationSuccess, got.Donation.Status)
	eqMoney(t, "500", e.raised(t))

	// but a "failed" event arriving after success must not undo it
	require.NoError(t, e.a.Donations.HandleWebhook(ctx, body, sig))
	got, _ = e.a.Donations.Get(ctx, e.actor(), res.Donation.ID)
	assert.Equal(t, models.DonationSuccess, got.Donation.Status)
	eqMoney(t, "500", e.raised(t))
}

// ---------------------------------------------------------------- atomicity (AC4.5)

type failingOutbox struct{ repositories.OutboxRepository }

func (failingOutbox) Create(_ context.Context, _ *models.EmailOutbox) error {
	return errors.New("injected outbox failure")
}

type failingAllocations struct {
	repositories.AllocationRepository
}

func (failingAllocations) CreateMany(_ context.Context, _ []models.Allocation) error {
	return errors.New("injected allocation failure")
}

type failingAudit struct {
	repositories.AuditLogRepository
}

func (failingAudit) Create(_ context.Context, _ *models.AuditLog) error {
	return errors.New("injected audit failure")
}

func TestComplete_RollsBackEverythingWhenAnyStepFails(t *testing.T) {
	faults := map[string]func(*faultWiring){
		"email outbox fails":      func(w *faultWiring) { w.outbox = failingOutbox{w.outbox} },
		"allocation insert fails": func(w *faultWiring) { w.allocations = failingAllocations{w.allocations} },
		"audit insert fails":      func(w *faultWiring) { w.auditRepo = failingAudit{w.auditRepo} },
	}
	for name, inject := range faults {
		t.Run(name, func(t *testing.T) {
			e := newDonationEnv(t)
			db := testutil.DB(t)
			w := &faultWiring{
				allocations: repositories.NewAllocationRepository(db),
				outbox:      repositories.NewOutboxRepository(db),
				auditRepo:   repositories.NewAuditLogRepository(db),
			}
			inject(w)
			svc := services.NewDonationService(repositories.NewDonationRepository(db), w.allocations,
				repositories.NewCampaignRepository(db), repositories.NewMilestoneRepository(db), w.outbox,
				services.NewAuditService(w.auditRepo), repositories.NewTransactor(db), e.a.Payments,
				services.DonationConfig{FrontendURL: "http://localhost:5173"})

			res, err := svc.Donate(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: "1000"})
			require.NoError(t, err)
			pay, err := svc.MockPay(ctx, e.actor(), res.Donation.ID, "success")
			require.NoError(t, err)
			_, err = svc.Verify(ctx, e.actor(), services.VerifyInput{DonationID: res.Donation.ID.String(),
				OrderID: res.Checkout.OrderID, PaymentID: pay.PaymentID, Signature: pay.Signature})
			require.Error(t, err)
			assert.Equal(t, 500, appErr(t, err).Status)

			// nothing at all was committed
			var status string
			var receipt *string
			require.NoError(t, db.Raw("SELECT status, receipt_no FROM donations WHERE id = ?", res.Donation.ID).Row().Scan(&status, &receipt))
			assert.Equal(t, "initiated", status)
			assert.Nil(t, receipt)
			eqMoney(t, "0", e.raised(t))
			assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM allocations WHERE donation_id = ?", res.Donation.ID))
			assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM audit_logs WHERE entity_id = ?", res.Donation.ID.String()))
			assert.Equal(t, 0, dbCount(t, "SELECT count(*) FROM email_outbox WHERE to_email = ?", e.donor.User.Email))

			// and the donor can simply try again with the healthy application
			again := testutil.Pay(t, e.a, e.donor, res.Donation.ID)
			assert.Equal(t, models.DonationSuccess, again.Donation.Status)
			eqMoney(t, "1000", e.raised(t))
		})
	}
}

type faultWiring struct {
	allocations repositories.AllocationRepository
	outbox      repositories.OutboxRepository
	auditRepo   repositories.AuditLogRepository
}

// ---------------------------------------------------------------- consistency under load (AC4.6)

func TestParallelDonations_RaisedAmountEqualsSumExactly(t *testing.T) {
	e := newDonationEnv(t)
	const n = 50
	ms := testutil.Milestones(t, e.camp.ID, "30000", "30000", "40000")
	_ = ms

	type job struct {
		id     uuid.UUID
		amount decimal.Decimal
	}
	jobs := make([]job, n)
	want := decimal.Zero
	for i := range jobs {
		cents := 10000 + int64(i)*137 + int64(i%7)*3 // 100.00 .. ~ 107.xx rupees, odd paise on purpose
		amount := decimal.New(cents, -2)
		jobs[i] = job{id: e.donate(t, amount.StringFixed(2)).Donation.ID, amount: amount}
		want = want.Add(amount)
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make(chan error, n)
	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			<-start
			pay, err := e.a.Donations.MockPay(ctx, e.actor(), j.id, "success")
			if err != nil {
				errs <- err
				return
			}
			cur, err := e.a.Donations.Get(ctx, e.actor(), j.id)
			if err != nil {
				errs <- err
				return
			}
			_, err = e.a.Donations.Verify(ctx, e.actor(), services.VerifyInput{DonationID: j.id.String(),
				OrderID: cur.Checkout.OrderID, PaymentID: pay.PaymentID, Signature: pay.Signature})
			errs <- err
		}(j)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}

	eqMoney(t, want.StringFixed(2), e.raised(t), "raised_amount is exactly the sum of the 50 donations")
	assert.Equal(t, n, dbCount(t, "SELECT count(*) FROM donations WHERE campaign_id = ? AND status = 'success'", e.camp.ID))
	assert.Equal(t, n, dbCount(t, "SELECT count(DISTINCT receipt_no) FROM donations WHERE campaign_id = ?", e.camp.ID), "50 distinct receipt numbers")
	var allocSum decimal.Decimal
	require.NoError(t, testutil.DB(t).Raw("SELECT coalesce(sum(amount), 0) FROM allocations WHERE campaign_id = ? AND status = 'reserved'", e.camp.ID).Scan(&allocSum).Error)
	eqMoney(t, want.StringFixed(2), allocSum, "allocations add up to the donations")
	assert.Equal(t, n, dbCount(t, "SELECT count(*) FROM audit_logs WHERE action = 'donation.success' AND (after_json->>'campaign_id') = ?", e.camp.ID.String()))
}

// ---------------------------------------------------------------- reading

func TestGet_OnlyOwnerAndAdminSeeADonation(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "500")
	id := res.Donation.ID

	got, err := e.a.Donations.Get(ctx, e.actor(), id)
	require.NoError(t, err)
	require.NotNil(t, got.Checkout)
	assert.Equal(t, res.Checkout.OrderID, got.Checkout.OrderID, "the owner can resume payment")
	require.NotNil(t, got.Donation.Campaign)
	assert.Equal(t, e.camp.Title, got.Donation.Campaign.Title)

	admin, err := e.a.Donations.Get(ctx, testutil.ActorOf(testutil.Admin(t, e.a)), id)
	require.NoError(t, err)
	assert.Nil(t, admin.Checkout, "an admin never gets the checkout of someone else's payment")

	for _, who := range []models.Actor{testutil.ActorOf(testutil.Donor(t, e.a)), testutil.ActorOf(e.owner)} {
		_, err := e.a.Donations.Get(ctx, who, id)
		assert.Equal(t, 404, appErr(t, err).Status)
	}
	_, err = e.a.Donations.Get(ctx, e.actor(), uuid.New())
	assert.Equal(t, 404, appErr(t, err).Status)
}

func TestListMine_NewestFirstPagedAndPrivate(t *testing.T) {
	e := newDonationEnv(t)
	var ids []uuid.UUID
	for i := 0; i < 5; i++ {
		ids = append(ids, e.donate(t, fmt.Sprintf("%d00", i+1)).Donation.ID)
		time.Sleep(5 * time.Millisecond)
	}
	other := testutil.Donor(t, e.a)
	_, err := e.a.Donations.Donate(ctx, testutil.ActorOf(other), e.camp.ID, services.DonateInput{Amount: "100"})
	require.NoError(t, err)

	p1, err := e.a.Donations.ListMine(ctx, e.actor(), utils.Page{Page: 1, Limit: 2})
	require.NoError(t, err)
	assert.Equal(t, int64(5), p1.Total, "only my donations")
	require.Len(t, p1.Items, 2)
	assert.Equal(t, ids[4], p1.Items[0].ID)
	assert.Equal(t, ids[3], p1.Items[1].ID)
	require.NotNil(t, p1.Items[0].Campaign)
	require.NotNil(t, p1.Items[0].Campaign.NGO)
	p3, _ := e.a.Donations.ListMine(ctx, e.actor(), utils.Page{Page: 3, Limit: 2})
	require.Len(t, p3.Items, 1)
	assert.Equal(t, ids[0], p3.Items[0].ID)
}

func TestForReceipt_OnlyAfterSuccess(t *testing.T) {
	e := newDonationEnv(t)
	res := e.donate(t, "500")
	_, err := e.a.Donations.ForReceipt(ctx, e.actor(), res.Donation.ID)
	assert.Equal(t, 409, appErr(t, err).Status)

	testutil.Pay(t, e.a, e.donor, res.Donation.ID)
	d, err := e.a.Donations.ForReceipt(ctx, e.actor(), res.Donation.ID)
	require.NoError(t, err)
	require.NotNil(t, d.Donor)
	require.NotNil(t, d.Campaign.NGO)
	assert.NotNil(t, d.ReceiptNo)
}

func TestCampaignEditDoesNotOverwriteRaisedAmount(t *testing.T) {
	e := newDonationEnv(t)
	testutil.Pay(t, e.a, e.donor, e.donate(t, "1500").Donation.ID)

	in := testutil.CampaignInput(e.camp.CategoryID, "Renamed "+testutil.Token())
	_, err := e.a.Campaign.Update(ctx, testutil.ActorOf(e.owner), e.camp.ID, in)
	require.NoError(t, err)
	eqMoney(t, "1500", e.raised(t), "an NGO edit must never touch money raised")
}

func hmacSig(orderID, paymentID string) string {
	m := hmac.New(sha256.New, []byte(testutil.MockSecret))
	m.Write([]byte(orderID + "|" + paymentID))
	return hex.EncodeToString(m.Sum(nil))
}
