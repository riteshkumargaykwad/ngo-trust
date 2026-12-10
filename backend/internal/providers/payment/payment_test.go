package payment

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMock_OrderAndSignature(t *testing.T) {
	m := NewMock("secret-1")
	o, err := m.CreateOrder(context.Background(), 12500, "INR", "d1")
	require.NoError(t, err)
	assert.Contains(t, o.ID, "order_mock_")
	o2, _ := m.CreateOrder(context.Background(), 12500, "INR", "d1")
	assert.NotEqual(t, o.ID, o2.ID, "order ids are unique")

	payID, sig := m.SimulatePayment(o.ID)
	assert.True(t, m.VerifyPayment(o.ID, payID, sig))
	assert.False(t, m.VerifyPayment(o.ID, payID, sig+"0"), "tampered signature")
	assert.False(t, m.VerifyPayment(o2.ID, payID, sig), "signature is bound to the order")
	assert.False(t, m.VerifyPayment(o.ID, payID+"x", sig), "signature is bound to the payment")
	assert.False(t, m.VerifyPayment(o.ID, payID, ""), "empty signature")
	assert.False(t, NewMock("other").VerifyPayment(o.ID, payID, sig), "different secret")

	_, err = m.CreateOrder(context.Background(), 0, "INR", "d1")
	assert.Error(t, err)
}

func TestMock_Webhook(t *testing.T) {
	m := NewMock("whsec")
	body, _ := json.Marshal(map[string]string{"event": "payment.captured", "order_id": "o1", "payment_id": "p1"})
	ev, err := m.ParseWebhook(body, SignWebhook("whsec", body))
	require.NoError(t, err)
	assert.Equal(t, WebhookEvent{Type: EventCaptured, OrderID: "o1", PaymentID: "p1"}, ev)

	_, err = m.ParseWebhook(body, SignWebhook("wrong", body))
	assert.ErrorIs(t, err, ErrInvalidSignature)
	_, err = m.ParseWebhook(append(body, ' '), SignWebhook("whsec", body))
	assert.ErrorIs(t, err, ErrInvalidSignature, "a body changed after signing is rejected")

	failed, _ := json.Marshal(map[string]string{"event": "payment.failed", "order_id": "o1", "reason": "card declined"})
	ev, err = m.ParseWebhook(failed, SignWebhook("whsec", failed))
	require.NoError(t, err)
	assert.Equal(t, EventFailed, ev.Type)
	assert.Equal(t, "card declined", ev.Reason)

	other, _ := json.Marshal(map[string]string{"event": "refund.created"})
	_, err = m.ParseWebhook(other, SignWebhook("whsec", other))
	assert.ErrorIs(t, err, ErrIgnoredEvent)

	junk := []byte("not json")
	_, err = m.ParseWebhook(junk, SignWebhook("whsec", junk))
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrInvalidSignature)
}

func TestMock_Refund(t *testing.T) {
	m := NewMock("")
	id, err := m.Refund(context.Background(), "pay_1", 100)
	require.NoError(t, err)
	assert.Contains(t, id, "rfnd_mock_")
	_, err = m.Refund(context.Background(), "", 100)
	assert.Error(t, err)
}

func TestMock_RandomSecretWhenEmpty(t *testing.T) {
	a, b := NewMock(""), NewMock("")
	id, sig := a.SimulatePayment("o")
	assert.True(t, a.VerifyPayment("o", id, sig))
	assert.False(t, b.VerifyPayment("o", id, sig))
}

func TestRazorpay_Signatures(t *testing.T) {
	r := NewRazorpay("key", "keysecret", "whsecret", "")
	sig := hmacHex("keysecret", []byte("order_1|pay_1"))
	assert.True(t, r.VerifyPayment("order_1", "pay_1", sig))
	assert.False(t, r.VerifyPayment("order_1", "pay_2", sig))
	assert.False(t, r.VerifyPayment("order_1", "pay_1", ""))

	body := []byte(`{"event":"payment.captured","payload":{"payment":{"entity":{"id":"pay_1","order_id":"order_1"}}}}`)
	ev, err := r.ParseWebhook(body, hmacHex("whsecret", body))
	require.NoError(t, err)
	assert.Equal(t, WebhookEvent{Type: EventCaptured, OrderID: "order_1", PaymentID: "pay_1"}, ev)

	_, err = r.ParseWebhook(body, hmacHex("keysecret", body))
	assert.ErrorIs(t, err, ErrInvalidSignature, "webhooks use the webhook secret, not the key secret")
	_, err = NewRazorpay("k", "s", "", "").ParseWebhook(body, hmacHex("", body))
	assert.ErrorIs(t, err, ErrInvalidSignature, "no webhook secret configured: always reject")

	failed := []byte(`{"event":"payment.failed","payload":{"payment":{"entity":{"id":"pay_9","order_id":"order_9","error_description":"Insufficient funds"}}}}`)
	ev, err = r.ParseWebhook(failed, hmacHex("whsecret", failed))
	require.NoError(t, err)
	assert.Equal(t, WebhookEvent{Type: EventFailed, OrderID: "order_9", PaymentID: "pay_9", Reason: "Insufficient funds"}, ev)

	other := []byte(`{"event":"order.paid"}`)
	_, err = r.ParseWebhook(other, hmacHex("whsecret", other))
	assert.ErrorIs(t, err, ErrIgnoredEvent)
}

func TestRazorpay_APICalls(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, r.Method+" "+r.URL.Path+" "+string(body))
		if !ok || u != "key" || p != "keysecret" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"description":"Authentication failed"}}`))
			return
		}
		switch r.URL.Path {
		case "/v1/orders":
			_, _ = w.Write([]byte(`{"id":"order_X","amount":12500,"currency":"INR"}`))
		case "/v1/payments/pay_1/refund":
			_, _ = w.Write([]byte(`{"id":"rfnd_X"}`))
		case "/v1/payments/pay_bad/refund":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"description":"The payment has not been captured"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	r := NewRazorpay("key", "keysecret", "wh", srv.URL+"/")
	o, err := r.CreateOrder(context.Background(), 12500, "INR", "donation-1")
	require.NoError(t, err)
	assert.Equal(t, Order{ID: "order_X", AmountPaise: 12500, Currency: "INR"}, o)
	assert.Contains(t, seen[0], `"amount":12500`)
	assert.Contains(t, seen[0], `"receipt":"donation-1"`)

	id, err := r.Refund(context.Background(), "pay_1", 12500)
	require.NoError(t, err)
	assert.Equal(t, "rfnd_X", id)

	_, err = r.Refund(context.Background(), "pay_bad", 100)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "has not been captured")

	_, err = NewRazorpay("key", "wrong", "wh", srv.URL).CreateOrder(context.Background(), 100, "INR", "x")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Authentication failed")
}

func TestRazorpay_Unreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	_, err := NewRazorpay("k", "s", "w", url).CreateOrder(context.Background(), 100, "INR", "x")
	assert.Error(t, err)
}

func TestInterfaces(t *testing.T) {
	var _ Provider = (*Mock)(nil)
	var _ Provider = (*Razorpay)(nil)
	var _ Simulator = (*Mock)(nil)
}
