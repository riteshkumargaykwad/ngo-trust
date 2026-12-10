package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultRazorpayBase is the live API host (test-mode keys talk to the same host).
const DefaultRazorpayBase = "https://api.razorpay.com"

// Razorpay talks to the Razorpay REST API with HTTP basic auth (key id and key secret).
type Razorpay struct {
	keyID, keySecret, webhookSecret string
	base                            string
	http                            *http.Client
}

// NewRazorpay builds the client. base may be empty (default host) or a fake server in tests.
func NewRazorpay(keyID, keySecret, webhookSecret, base string) *Razorpay {
	if base == "" {
		base = DefaultRazorpayBase
	}
	return &Razorpay{keyID: keyID, keySecret: keySecret, webhookSecret: webhookSecret,
		base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 15 * time.Second}}
}

func (r *Razorpay) Name() string { return "razorpay" }

func (r *Razorpay) do(ctx context.Context, path string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.base+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.SetBasicAuth(r.keyID, r.keySecret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.http.Do(req)
	if err != nil {
		return fmt.Errorf("razorpay: %w", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var e struct {
			Error struct {
				Description string `json:"description"`
			} `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		return fmt.Errorf("razorpay: %s: %s", resp.Status, e.Error.Description)
	}
	return json.Unmarshal(data, out)
}

func (r *Razorpay) CreateOrder(ctx context.Context, amountPaise int64, currency, receipt string) (Order, error) {
	var out struct {
		ID       string `json:"id"`
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
	}
	err := r.do(ctx, "/v1/orders", map[string]any{"amount": amountPaise, "currency": currency, "receipt": receipt}, &out)
	if err != nil {
		return Order{}, err
	}
	if out.ID == "" {
		return Order{}, fmt.Errorf("razorpay: order response had no id")
	}
	return Order{ID: out.ID, AmountPaise: out.Amount, Currency: out.Currency}, nil
}

// VerifyPayment checks HMAC-SHA256(order_id|payment_id) with the key secret (checkout signature).
func (r *Razorpay) VerifyPayment(orderID, paymentID, signature string) bool {
	if orderID == "" || paymentID == "" || signature == "" {
		return false
	}
	return equalHex(hmacHex(r.keySecret, []byte(orderID+"|"+paymentID)), signature)
}

// razorpayEvent is the part of a Razorpay webhook body the application needs.
type razorpayEvent struct {
	Event   string `json:"event"`
	Payload struct {
		Payment struct {
			Entity struct {
				ID               string `json:"id"`
				OrderID          string `json:"order_id"`
				ErrorDescription string `json:"error_description"`
			} `json:"entity"`
		} `json:"payment"`
	} `json:"payload"`
}

// ParseWebhook verifies X-Razorpay-Signature (HMAC-SHA256 of the raw body with the webhook secret).
func (r *Razorpay) ParseWebhook(body []byte, signature string) (WebhookEvent, error) {
	if r.webhookSecret == "" || !equalHex(hmacHex(r.webhookSecret, body), signature) {
		return WebhookEvent{}, ErrInvalidSignature
	}
	var ev razorpayEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("payment: malformed webhook: %w", err)
	}
	e := ev.Payload.Payment.Entity
	switch ev.Event {
	case "payment.captured":
		return WebhookEvent{Type: EventCaptured, OrderID: e.OrderID, PaymentID: e.ID}, nil
	case "payment.failed":
		return WebhookEvent{Type: EventFailed, OrderID: e.OrderID, PaymentID: e.ID, Reason: e.ErrorDescription}, nil
	}
	return WebhookEvent{}, ErrIgnoredEvent
}

func (r *Razorpay) Refund(ctx context.Context, paymentID string, amountPaise int64) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	if err := r.do(ctx, "/v1/payments/"+paymentID+"/refund", map[string]any{"amount": amountPaise}, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("razorpay: refund response had no id")
	}
	return out.ID, nil
}
