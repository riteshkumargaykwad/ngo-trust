package pdf

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sample() ReceiptData {
	return ReceiptData{ReceiptNo: "TN-2026-000042", DonorName: "Asha Patil", NGOName: "Jal Seva Trust",
		CampaignTitle: "Clean Water for 5 Villages", Amount: decimal.RequireFromString("125000.50"),
		PaidAt: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC), PaymentID: "pay_mock_abc", Status: "success",
		VerifyURL: "http://localhost:5173/donations/abc"}
}

func TestReceipt_ContainsEveryField(t *testing.T) {
	b, err := Receipt(sample())
	require.NoError(t, err)
	assert.True(t, bytes.HasPrefix(b, []byte("%PDF-")), "is a PDF")
	assert.True(t, bytes.HasSuffix(bytes.TrimSpace(b), []byte("%%EOF")))
	s := string(b)
	for _, want := range []string{"TN-2026-000042", "Asha Patil", "Jal Seva Trust", "Clean Water for 5 Villages",
		"INR 1,25,000.50", "pay_mock_abc", "09 Dec 2026, 15:30 IST", "Paid"} {
		assert.Contains(t, s, want)
	}
	assert.Contains(t, s, "/Subtype /Image", "QR code image is embedded")
	assert.Contains(t, s, "/ColorSpace /DeviceRGB", "QR code uses standard 8-bit DeviceRGB")
	assert.Contains(t, s, "/BitsPerComponent 8")
}

func TestReceipt_RefundedStatus(t *testing.T) {
	d := sample()
	d.Status = "refunded"
	b, err := Receipt(d)
	require.NoError(t, err)
	assert.Contains(t, string(b), "Refunded")
}

func TestReceipt_NonLatinNameDoesNotFail(t *testing.T) {
	d := sample()
	d.DonorName = "आशा पाटील"
	d.CampaignTitle = strings.Repeat("Long title ", 30)
	b, err := Receipt(d)
	require.NoError(t, err)
	assert.True(t, bytes.HasPrefix(b, []byte("%PDF-")))
}

func TestReceipt_WithoutQR(t *testing.T) {
	d := sample()
	d.VerifyURL = ""
	b, err := Receipt(d)
	require.NoError(t, err)
	assert.NotContains(t, string(b), "/Subtype /Image")
}
