// Package payment hides the payment gateway behind one interface (ADR-3). The application
// talks only to Provider; Razorpay (test mode) and a built-in Mock implement it, so the whole
// donation flow can be developed, tested and demonstrated without a gateway account.
package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// Order is a payment order created at the gateway for one donation.
type Order struct {
	ID          string // gateway order id (unique)
	AmountPaise int64
	Currency    string
}

// Webhook event types the application understands.
const (
	EventCaptured = "captured"
	EventFailed   = "failed"
)

// WebhookEvent is a verified, normalised gateway notification.
type WebhookEvent struct {
	Type      string // EventCaptured | EventFailed
	OrderID   string
	PaymentID string
	Reason    string // failure description
}

// ErrInvalidSignature is returned when a webhook signature does not match.
var ErrInvalidSignature = errors.New("payment: invalid signature")

// ErrIgnoredEvent is returned by ParseWebhook for valid events the application does not use.
var ErrIgnoredEvent = errors.New("payment: event ignored")

// Provider is a payment gateway.
type Provider interface {
	// Name is stored in donations.gateway.
	Name() string
	// CreateOrder opens a payment order. receipt is our own reference (the donation id).
	CreateOrder(ctx context.Context, amountPaise int64, currency, receipt string) (Order, error)
	// VerifyPayment checks the signature the checkout returned for (order, payment).
	VerifyPayment(orderID, paymentID, signature string) bool
	// ParseWebhook verifies the signature over the raw body and decodes the event.
	ParseWebhook(body []byte, signature string) (WebhookEvent, error)
	// Refund returns the money of a captured payment and gives the gateway's refund id.
	Refund(ctx context.Context, paymentID string, amountPaise int64) (string, error)
}

// Simulator is implemented by providers that can fake a customer paying (the mock).
type Simulator interface {
	// SimulatePayment returns the payment id and signature the checkout would produce.
	SimulatePayment(orderID string) (paymentID, signature string)
}

// hmacHex returns the hex HMAC-SHA256 of data.
func hmacHex(secret string, data []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(data)
	return hex.EncodeToString(m.Sum(nil))
}

// equalHex compares two hex signatures in constant time.
func equalHex(a, b string) bool {
	return hmac.Equal([]byte(a), []byte(b))
}

// SignWebhook computes the webhook signature of a body (shared by Mock and tests).
func SignWebhook(secret string, body []byte) string { return hmacHex(secret, body) }
