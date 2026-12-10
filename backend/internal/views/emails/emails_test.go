package emails

import (
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAllTemplatesRender(t *testing.T) {
	data := map[string]string{
		"name": "Asha", "receipt_no": "TN-2026-000042", "amount": "₹1,500.00", "campaign": "Clean Water",
		"ngo": "Jal Seva", "date": "09 Dec 2026", "donations_url": "http://x/donations",
		"reset_url": "http://x/reset-password?token=abc", "dashboard_url": "http://x/ngo",
		"reason": "Registration number unreadable", "pay_url": "http://x/pay/1",
	}
	names := Names()
	sort.Strings(names)
	assert.Equal(t, []string{"ngo_approved", "ngo_rejected", "password_reset", "receipt", "recurring_payment_link"}, names)
	for _, n := range names {
		r, err := Render(n, data)
		require.NoError(t, err, n)
		assert.NotEmpty(t, r.Subject, n)
		assert.NotContains(t, r.Subject, "\n", n)
		assert.Contains(t, r.HTML, "<html", n)
		assert.Contains(t, r.HTML, "Trust-NGO", n)
		assert.Contains(t, r.Text, "Trust-NGO", n)
		assert.NotContains(t, r.HTML, "{{", n)
		assert.NotContains(t, r.HTML, "<no value>", n)
		assert.NotContains(t, r.Text, "<no value>", n)
	}
}

func TestReceiptContent(t *testing.T) {
	r, err := Render("receipt", map[string]string{"name": "Asha", "receipt_no": "TN-2026-000042", "amount": "₹1,500.00",
		"campaign": "Clean Water", "ngo": "Jal Seva", "date": "09 Dec 2026", "donations_url": "http://x/donations"})
	require.NoError(t, err)
	assert.Equal(t, "Your donation receipt TN-2026-000042", r.Subject)
	for _, want := range []string{"TN-2026-000042", "₹1,500.00", "Clean Water", "Jal Seva", "Asha", "http://x/donations"} {
		assert.Contains(t, r.HTML, want)
		assert.Contains(t, r.Text, want)
	}
}

func TestHTMLIsEscaped(t *testing.T) {
	r, err := Render("receipt", map[string]string{"name": `<script>alert(1)</script>`, "campaign": `"><img src=x onerror=1>`})
	require.NoError(t, err)
	assert.NotContains(t, r.HTML, "<script>")
	assert.NotContains(t, r.HTML, "<img src=x")
	assert.Contains(t, r.HTML, "&lt;script&gt;")
}

func TestSubjectCannotContainNewlines(t *testing.T) {
	r, err := Render("ngo_approved", map[string]string{"name": "Evil\r\nBcc: x@y.z"})
	require.NoError(t, err)
	assert.False(t, strings.ContainsAny(r.Subject, "\r\n"))
}

func TestUnknownTemplate(t *testing.T) {
	_, err := Render("nope", nil)
	assert.Error(t, err)
	assert.False(t, Has("nope"))
	assert.True(t, Has("receipt"))
}

func TestMissingKeysDoNotPrintNoValue(t *testing.T) {
	r, err := Render("password_reset", nil)
	require.NoError(t, err)
	assert.NotContains(t, r.Text, "<no value>")
}
