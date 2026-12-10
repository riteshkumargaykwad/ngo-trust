package payment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Mock is an in-process gateway for development, tests and demos. It follows the same
// signature rules as Razorpay (HMAC-SHA256), so the verification code is exercised for real.
type Mock struct {
	secret string
}

// NewMock builds a Mock. An empty secret becomes a random one for this process.
func NewMock(secret string) *Mock {
	if secret == "" {
		secret = randomHex(16)
	}
	return &Mock{secret: secret}
}

func (m *Mock) Name() string { return "mock" }

func (m *Mock) CreateOrder(_ context.Context, amountPaise int64, currency, _ string) (Order, error) {
	if amountPaise <= 0 {
		return Order{}, errors.New("payment: amount must be positive")
	}
	return Order{ID: "order_mock_" + randomHex(8), AmountPaise: amountPaise, Currency: currency}, nil
}

func (m *Mock) VerifyPayment(orderID, paymentID, signature string) bool {
	if orderID == "" || paymentID == "" || signature == "" {
		return false
	}
	return equalHex(hmacHex(m.secret, []byte(orderID+"|"+paymentID)), signature)
}

// SimulatePayment produces what the checkout returns after a successful payment.
func (m *Mock) SimulatePayment(orderID string) (string, string) {
	paymentID := "pay_mock_" + randomHex(8)
	return paymentID, hmacHex(m.secret, []byte(orderID+"|"+paymentID))
}

// mockEvent is the webhook body of the mock gateway.
type mockEvent struct {
	Event     string `json:"event"` // payment.captured | payment.failed
	OrderID   string `json:"order_id"`
	PaymentID string `json:"payment_id"`
	Reason    string `json:"reason"`
}

func (m *Mock) ParseWebhook(body []byte, signature string) (WebhookEvent, error) {
	if !equalHex(hmacHex(m.secret, body), signature) {
		return WebhookEvent{}, ErrInvalidSignature
	}
	var ev mockEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("payment: malformed webhook: %w", err)
	}
	return normaliseMockEvent(ev)
}

func normaliseMockEvent(ev mockEvent) (WebhookEvent, error) {
	switch strings.ToLower(ev.Event) {
	case "payment.captured":
		return WebhookEvent{Type: EventCaptured, OrderID: ev.OrderID, PaymentID: ev.PaymentID}, nil
	case "payment.failed":
		return WebhookEvent{Type: EventFailed, OrderID: ev.OrderID, PaymentID: ev.PaymentID, Reason: ev.Reason}, nil
	}
	return WebhookEvent{}, ErrIgnoredEvent
}

func (m *Mock) Refund(_ context.Context, paymentID string, amountPaise int64) (string, error) {
	if paymentID == "" || amountPaise <= 0 {
		return "", errors.New("payment: refund needs a payment and a positive amount")
	}
	return "rfnd_mock_" + randomHex(8), nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("payment: no randomness available: " + err.Error())
	}
	return hex.EncodeToString(b)
}
