package requests

import "github.com/trust-ngo/backend/internal/services"

// VerifyPaymentRequest is the body of POST /payments/verify: what the checkout returned.
type VerifyPaymentRequest struct {
	DonationID string `json:"donation_id"`
	OrderID    string `json:"order_id"`
	PaymentID  string `json:"payment_id"`
	Signature  string `json:"signature"`
}

// ToInput converts it to the service input.
func (r VerifyPaymentRequest) ToInput() services.VerifyInput {
	return services.VerifyInput{DonationID: r.DonationID, OrderID: r.OrderID, PaymentID: r.PaymentID, Signature: r.Signature}
}

// MockPayRequest is the body of POST /payments/mock/pay (mock gateway only).
type MockPayRequest struct {
	DonationID string `json:"donation_id"`
	Outcome    string `json:"outcome"` // success | failed
}

// RefundRequest is the body of POST /admin/donations/{id}/refund. The reason is mandatory.
type RefundRequest struct {
	Reason string `json:"reason"`
}
