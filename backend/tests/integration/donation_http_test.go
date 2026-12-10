//go:build integration

package integration

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/providers/payment"
	"github.com/trust-ngo/backend/internal/testutil"
)

var ctx = context.Background()

type donationFixture struct {
	c        *client
	donor    string // access token
	otherDon string
	ngo      string
	admin    string
	campaign string
	tier500  string
}

func newDonationFixture(t *testing.T) *donationFixture {
	t.Helper()
	c := newClient(t)
	owner := testutil.Register(t, c.app, models.RoleNGOAdmin)
	testutil.VerifiedNGO(t, c.app, owner)
	cat := testutil.Category(t, c.app)
	camp := testutil.PublishedCampaign(t, c.app, owner, cat.ID, "HTTP eye camp "+testutil.Token())
	full, err := c.app.Campaign.Get(ctx, nil, camp.ID)
	require.NoError(t, err)
	f := &donationFixture{c: c, ngo: owner.AccessToken, admin: adminToken(c), campaign: camp.ID.String()}
	for _, tr := range full.Tiers {
		if tr.Label == "Screening" {
			f.tier500 = tr.ID.String()
		}
	}
	_, f.donor, _ = register(c, models.RoleDonor)
	_, f.otherDon, _ = register(c, models.RoleDonor)
	return f
}

func (f *donationFixture) donate(t *testing.T, body map[string]any) *resp {
	t.Helper()
	return f.c.do("POST", "/api/v1/campaigns/"+f.campaign+"/donate", body, f.donor)
}

// pay runs the test checkout: mock pay, then verify.
func (f *donationFixture) pay(t *testing.T, donationID, orderID string) *resp {
	t.Helper()
	mp := f.c.do("POST", "/api/v1/payments/mock/pay", map[string]string{"donation_id": donationID, "outcome": "success"}, f.donor)
	require.Equal(t, 200, mp.Code, string(mp.Body))
	return f.c.do("POST", "/api/v1/payments/verify", map[string]string{"donation_id": donationID, "order_id": orderID,
		"payment_id": mp.Str("data.payment_id"), "signature": mp.Str("data.signature")}, f.donor)
}

func (f *donationFixture) campaignRaised(t *testing.T) string {
	t.Helper()
	r := f.c.do("GET", "/api/v1/campaigns/"+f.campaign, nil, "")
	require.Equal(t, 200, r.Code)
	return r.Str("data.raised_amount")
}

func TestDonationHappyPathOverHTTP(t *testing.T) { // AC4.1, AC4.7, AC4.9, AC4.11
	f := newDonationFixture(t)
	c := f.c

	// donate
	r := f.donate(t, map[string]any{"amount": "750", "is_anonymous": true})
	require.Equal(t, 201, r.Code, string(r.Body))
	assert.Equal(t, true, r.Get("success"))
	assert.Equal(t, "initiated", r.Str("data.status"))
	assert.Equal(t, "750.00", r.Str("data.amount"))
	assert.Equal(t, "INR", r.Str("data.currency"))
	assert.Equal(t, true, r.Get("data.is_anonymous"))
	assert.Equal(t, "mock", r.Str("data.checkout.provider"))
	assert.Equal(t, float64(75000), r.Get("data.checkout.amount_paise"))
	id, order := r.Str("data.id"), r.Str("data.checkout.order_id")
	assert.Equal(t, "0.00", f.campaignRaised(t))

	// resume: GET shows the same order
	g := c.do("GET", "/api/v1/donations/"+id, nil, f.donor)
	require.Equal(t, 200, g.Code)
	assert.Equal(t, order, g.Str("data.checkout.order_id"))

	// receipt is not available before payment
	rc := c.do("GET", "/api/v1/donations/"+id+"/receipt", nil, f.donor)
	assert.Equal(t, 409, rc.Code)

	// pay + verify
	v := f.pay(t, id, order)
	require.Equal(t, 200, v.Code, string(v.Body))
	assert.Equal(t, "success", v.Str("data.status"))
	receiptNo := v.Str("data.receipt_no")
	assert.Regexp(t, `^TN-\d{4}-\d{6}$`, receiptNo)
	assert.Equal(t, 1, v.Len("data.allocations"))
	assert.Equal(t, "750.00", v.Str("data.allocations.0.amount"))
	assert.Nil(t, v.Get("data.checkout"), "nothing left to pay")

	// AC4.11: the public campaign page shows the new total on the next fetch
	assert.Equal(t, "750.00", f.campaignRaised(t))
	camp := c.do("GET", "/api/v1/campaigns/"+f.campaign, nil, "")
	pct, _ := camp.Get("data.progress_percent").(float64)
	assert.InDelta(t, 0.75, pct, 0.06, "750 of 1,00,000 is 0.75%%")

	// receipt PDF
	rc = c.do("GET", "/api/v1/donations/"+id+"/receipt", nil, f.donor)
	require.Equal(t, 200, rc.Code)
	assert.Equal(t, "application/pdf", rc.Header.Get("Content-Type"))
	assert.Contains(t, rc.Header.Get("Content-Disposition"), "receipt-"+receiptNo+".pdf")
	assert.Equal(t, "private, no-store", rc.Header.Get("Cache-Control"))
	assert.True(t, bytes.HasPrefix(rc.Body, []byte("%PDF-")))
	for _, want := range []string{receiptNo, "INR 750.00", "Paid", "pay_mock_"} {
		assert.Contains(t, string(rc.Body), want)
	}

	// my donations
	list := c.do("GET", "/api/v1/me/donations?limit=1", nil, f.donor)
	require.Equal(t, 200, list.Code)
	assert.Equal(t, 1, list.Len("data"))
	assert.Equal(t, id, list.Str("data.0.id"))
	assert.Equal(t, float64(1), list.Get("meta.total"))
	assert.NotEmpty(t, list.Str("data.0.campaign.title"))
	assert.Empty(t, c.do("GET", "/api/v1/me/donations", nil, f.otherDon).Get("data"), "another donor sees none of it")

	// refund (admin) and the totals come back down
	rf := c.do("POST", "/api/v1/admin/donations/"+id+"/refund", map[string]string{"reason": "Duplicate payment"}, f.admin)
	require.Equal(t, 200, rf.Code, string(rf.Body))
	assert.Equal(t, "refunded", rf.Str("data.status"))
	assert.Equal(t, "reversed", rf.Str("data.allocations.0.status"))
	assert.Equal(t, "0.00", f.campaignRaised(t))
	rc = c.do("GET", "/api/v1/donations/"+id+"/receipt", nil, f.donor)
	require.Equal(t, 200, rc.Code)
	assert.Contains(t, string(rc.Body), "Refunded")
}

func TestDonateValidationOverHTTP(t *testing.T) {
	f := newDonationFixture(t)
	cases := []struct {
		name  string
		body  any
		code  int
		field string
	}{
		{"amount missing", map[string]any{}, 422, "amount"},
		{"amount not a string-number", map[string]any{"amount": "abc"}, 422, "amount"},
		{"below minimum", map[string]any{"amount": "99"}, 422, "amount"},
		{"above maximum", map[string]any{"amount": "1000001"}, 422, "amount"},
		{"unknown tier", map[string]any{"tier_id": uuid.NewString()}, 422, "tier_id"},
		{"tier and other amount", map[string]any{"tier_id": f.tier500, "amount": "600"}, 422, "amount"},
		{"empty body", "", 400, ""},
		{"not json", "{oops", 400, ""},
		{"amount sent as number", `{"amount": 500}`, 400, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var r *resp
			switch b := tc.body.(type) {
			case string:
				r = f.c.do("POST", "/api/v1/campaigns/"+f.campaign+"/donate", b, f.donor)
			default:
				r = f.donate(t, tc.body.(map[string]any))
			}
			assert.Equal(t, tc.code, r.Code, string(r.Body))
			assert.Equal(t, false, r.Get("success"))
			if tc.field != "" {
				assert.Equal(t, []string{tc.field}, r.Fields())
			}
		})
	}
	// a tier alone is enough
	r := f.donate(t, map[string]any{"tier_id": f.tier500})
	require.Equal(t, 201, r.Code, string(r.Body))
	assert.Equal(t, "500.00", r.Str("data.amount"))

	// unknown campaign
	r = f.c.do("POST", "/api/v1/campaigns/"+uuid.NewString()+"/donate", map[string]any{"amount": "500"}, f.donor)
	assert.Equal(t, 404, r.Code)
}

func TestCannotDonateToClosedCampaignOverHTTP(t *testing.T) { // AC4.7
	f := newDonationFixture(t)
	require.NoError(t, testutil.DB(t).Exec("UPDATE campaigns SET status = 'closed', closed_at = now() WHERE id = ?", f.campaign).Error)
	r := f.donate(t, map[string]any{"amount": "500"})
	assert.Equal(t, 409, r.Code)
	assert.Equal(t, "CONFLICT", r.Code2())
}

func TestVerifyRejectsBadSignatureOverHTTP(t *testing.T) { // AC4.2
	f := newDonationFixture(t)
	d := f.donate(t, map[string]any{"amount": "500"})
	id, order := d.Str("data.id"), d.Str("data.checkout.order_id")

	r := f.c.do("POST", "/api/v1/payments/verify", map[string]string{"donation_id": id, "order_id": order,
		"payment_id": "pay_forged", "signature": strings.Repeat("a", 64)}, f.donor)
	assert.Equal(t, 400, r.Code)
	assert.Equal(t, "BAD_REQUEST", r.Code2())
	assert.Equal(t, "initiated", f.c.do("GET", "/api/v1/donations/"+id, nil, f.donor).Str("data.status"))
	assert.Equal(t, "0.00", f.campaignRaised(t))

	// missing fields are field errors
	r = f.c.do("POST", "/api/v1/payments/verify", map[string]string{"donation_id": id}, f.donor)
	assert.Equal(t, 422, r.Code)
	assert.Equal(t, []string{"order_id"}, r.Fields())

	// another donor cannot verify (or even see) my donation
	mp := f.c.do("POST", "/api/v1/payments/mock/pay", map[string]string{"donation_id": id, "outcome": "success"}, f.donor)
	require.Equal(t, 200, mp.Code)
	r = f.c.do("POST", "/api/v1/payments/verify", map[string]string{"donation_id": id, "order_id": order,
		"payment_id": mp.Str("data.payment_id"), "signature": mp.Str("data.signature")}, f.otherDon)
	assert.Equal(t, 404, r.Code)
	assert.Equal(t, 404, f.c.do("GET", "/api/v1/donations/"+id, nil, f.otherDon).Code)
	assert.Equal(t, 403, f.c.do("GET", "/api/v1/donations/"+id, nil, f.ngo).Code)
	assert.Equal(t, 200, f.c.do("GET", "/api/v1/donations/"+id, nil, f.admin).Code)
}

func (f *donationFixture) webhook(t *testing.T, body, sig string) *resp {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/webhook", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if sig != "" {
		req.Header.Set("X-Razorpay-Signature", sig)
	}
	return f.c.send(req)
}

func TestWebhookOverHTTPIsAuthenticatedAndIdempotent(t *testing.T) { // AC4.3
	f := newDonationFixture(t)
	d := f.donate(t, map[string]any{"amount": "1000"})
	id, order := d.Str("data.id"), d.Str("data.checkout.order_id")
	body := `{"event":"payment.captured","order_id":"` + order + `","payment_id":"pay_http_1"}`

	// no signature, wrong signature
	assert.Equal(t, 400, f.webhook(t, body, "").Code)
	assert.Equal(t, 400, f.webhook(t, body, payment.SignWebhook("wrong", []byte(body))).Code)
	assert.Equal(t, "initiated", f.c.do("GET", "/api/v1/donations/"+id, nil, f.donor).Str("data.status"))

	sig := payment.SignWebhook(testutil.MockSecret, []byte(body))
	for i := 0; i < 3; i++ {
		r := f.webhook(t, body, sig)
		require.Equal(t, 200, r.Code, string(r.Body))
		assert.Equal(t, true, r.Get("data.received"))
	}
	got := f.c.do("GET", "/api/v1/donations/"+id, nil, f.donor)
	assert.Equal(t, "success", got.Str("data.status"))
	assert.Equal(t, "1000.00", f.campaignRaised(t), "three deliveries counted once")

	// extra whitespace changes the bytes, so the old signature no longer matches
	assert.Equal(t, 400, f.webhook(t, body+" ", sig).Code)
	// oversize bodies are refused before parsing
	assert.Equal(t, 413, f.webhook(t, strings.Repeat("x", 2<<20), sig).Code)
}

func TestFailedPaymentOverHTTP(t *testing.T) { // AC4.8
	f := newDonationFixture(t)
	d := f.donate(t, map[string]any{"amount": "500"})
	id := d.Str("data.id")
	mp := f.c.do("POST", "/api/v1/payments/mock/pay", map[string]string{"donation_id": id, "outcome": "failed"}, f.donor)
	require.Equal(t, 200, mp.Code)
	assert.Equal(t, "failed", mp.Str("data.outcome"))
	got := f.c.do("GET", "/api/v1/donations/"+id, nil, f.donor)
	assert.Equal(t, "failed", got.Str("data.status"))
	assert.NotEmpty(t, got.Str("data.failure_reason"))
	assert.NotEmpty(t, got.Str("data.checkout.order_id"), "the donor can retry")
	assert.Equal(t, "0.00", f.campaignRaised(t))

	bad := f.c.do("POST", "/api/v1/payments/mock/pay", map[string]string{"donation_id": id, "outcome": "maybe"}, f.donor)
	assert.Equal(t, 422, bad.Code)
	assert.Equal(t, []string{"outcome"}, bad.Fields())
}

func TestRefundOverHTTPNeedsAdminAndReason(t *testing.T) {
	f := newDonationFixture(t)
	d := f.donate(t, map[string]any{"amount": "500"})
	id := d.Str("data.id")
	require.Equal(t, 200, f.pay(t, id, d.Str("data.checkout.order_id")).Code)

	path := "/api/v1/admin/donations/" + id + "/refund"
	assert.Equal(t, 403, f.c.do("POST", path, map[string]string{"reason": "x"}, f.donor).Code)
	assert.Equal(t, 403, f.c.do("POST", path, map[string]string{"reason": "x"}, f.ngo).Code)
	r := f.c.do("POST", path, map[string]string{"reason": ""}, f.admin)
	assert.Equal(t, 422, r.Code)
	assert.Equal(t, []string{"reason"}, r.Fields())
	assert.Equal(t, "500.00", f.campaignRaised(t))
	assert.Equal(t, 200, f.c.do("POST", path, map[string]string{"reason": "Requested by donor"}, f.admin).Code)
	assert.Equal(t, 409, f.c.do("POST", path, map[string]string{"reason": "again"}, f.admin).Code)
}

func TestMonthlyGiftsOverHTTP(t *testing.T) { // FR-4.8
	f := newDonationFixture(t)
	c := f.c

	r := c.do("POST", "/api/v1/subscriptions", map[string]any{"campaign_id": f.campaign, "amount": "300"}, f.donor)
	require.Equal(t, 201, r.Code, string(r.Body))
	assert.Equal(t, "active", r.Str("data.subscription.status"))
	assert.Equal(t, "monthly", r.Str("data.subscription.frequency"))
	assert.Equal(t, "300.00", r.Str("data.subscription.amount"))
	assert.Equal(t, "recurring", r.Str("data.donation.type"))
	assert.NotEmpty(t, r.Str("data.donation.checkout.order_id"))
	subID := r.Str("data.subscription.id")
	require.Equal(t, 200, f.pay(t, r.Str("data.donation.id"), r.Str("data.donation.checkout.order_id")).Code)

	list := c.do("GET", "/api/v1/subscriptions", nil, f.donor)
	require.Equal(t, 200, list.Code)
	assert.Equal(t, 1, list.Len("data"))
	assert.Equal(t, subID, list.Str("data.0.id"))
	assert.Equal(t, 0, c.do("GET", "/api/v1/subscriptions", nil, f.otherDon).Len("data"))

	bad := c.do("POST", "/api/v1/subscriptions", map[string]any{"amount": "300"}, f.donor)
	assert.Equal(t, 422, bad.Code)
	assert.Equal(t, []string{"campaign_id"}, bad.Fields())

	assert.Equal(t, 404, c.do("POST", "/api/v1/subscriptions/"+subID+"/cancel", nil, f.otherDon).Code)
	cancel := c.do("POST", "/api/v1/subscriptions/"+subID+"/cancel", nil, f.donor)
	require.Equal(t, 200, cancel.Code)
	assert.Equal(t, "cancelled", cancel.Str("data.status"))
	assert.Equal(t, 200, c.do("POST", "/api/v1/subscriptions/"+subID+"/cancel", nil, f.donor).Code, "idempotent")
}

func TestMockCheckoutIsNotRoutedWithARealGateway(t *testing.T) {
	c := newClient(t, func(cfg *config.Config) {
		cfg.PaymentProvider = "razorpay"
		cfg.RazorpayKeyID, cfg.RazorpayKeySecret, cfg.RazorpayWebhookKey = "rzp_test_x", "secret", "whsec"
	})
	_, donor, _ := register(c, models.RoleDonor)
	r := c.do("POST", "/api/v1/payments/mock/pay", map[string]string{"donation_id": uuid.NewString(), "outcome": "success"}, donor)
	assert.Equal(t, 404, r.Code, "the test checkout must not exist next to a real gateway")
	assert.Equal(t, "NOT_FOUND", r.Code2())

	// the webhook still exists and rejects anything not signed with the Razorpay webhook secret
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/webhook", strings.NewReader(`{"event":"payment.captured"}`))
	req.Header.Set("X-Razorpay-Signature", payment.SignWebhook(testutil.MockSecret, []byte(`{"event":"payment.captured"}`)))
	assert.Equal(t, 400, c.send(req).Code)
}
