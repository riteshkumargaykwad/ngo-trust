//go:build integration

package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDashboardsOverHTTP(t *testing.T) {
	f := newDonationFixture(t)
	c := f.c
	d := f.donate(t, map[string]any{"amount": "1500"})
	require.Equal(t, 200, f.pay(t, d.Str("data.id"), d.Str("data.checkout.order_id")).Code)

	// donor
	r := c.do("GET", "/api/v1/me/dashboard", nil, f.donor)
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.Equal(t, "1500.00", r.Str("data.stats.total_donated"))
	assert.Equal(t, float64(1), r.Get("data.stats.donation_count"))
	assert.Equal(t, float64(1), r.Get("data.stats.campaigns_supported"))
	assert.Equal(t, 6, r.Len("data.monthly"))
	assert.Equal(t, "1500.00", r.Str("data.monthly.5.amount"))
	assert.Equal(t, 1, r.Len("data.by_category"))
	assert.Equal(t, 1, r.Len("data.recent"))
	assert.Equal(t, 403, c.do("GET", "/api/v1/me/dashboard", nil, f.ngo).Code)

	// NGO
	r = c.do("GET", "/api/v1/me/ngo/dashboard", nil, f.ngo)
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.Equal(t, "1500.00", r.Str("data.stats.total_raised"))
	assert.Equal(t, float64(1), r.Get("data.stats.donor_count"))
	assert.Equal(t, true, r.Get("data.ngo.verified"))
	assert.Equal(t, 30, r.Len("data.daily"))
	assert.Equal(t, 1, r.Len("data.recent"))
	assert.NotEmpty(t, r.Str("data.recent.0.donor_name"))
	assert.Equal(t, f.campaign, r.Str("data.recent.0.campaign_id"), "supporters link to their campaign")
	assert.Equal(t, 403, c.do("GET", "/api/v1/me/ngo/dashboard", nil, f.donor).Code)

	// admin
	r = c.do("GET", "/api/v1/admin/dashboard", nil, f.admin)
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.Equal(t, 30, r.Len("data.daily"))
	assert.NotEmpty(t, r.Str("data.stats.total_raised"))
	assert.NotEmpty(t, r.Get("data.categories"))
	assert.NotEmpty(t, r.Get("data.recent_donations"))
	assert.NotEmpty(t, r.Str("data.recent_donations.0.donor.email"))
	assert.Equal(t, 403, c.do("GET", "/api/v1/admin/dashboard", nil, f.donor).Code)

	r = c.do("GET", "/api/v1/admin/donations?status=success&limit=3", nil, f.admin)
	require.Equal(t, 200, r.Code)
	assert.LessOrEqual(t, r.Len("data"), 3)
	assert.Equal(t, "success", r.Str("data.0.status"))
	assert.Equal(t, 422, c.do("GET", "/api/v1/admin/donations?status=nope", nil, f.admin).Code)

	r = c.do("GET", "/api/v1/admin/campaigns?q=HTTP+eye+camp&limit=5", nil, f.admin)
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.GreaterOrEqual(t, r.Len("data"), 1)
	assert.Equal(t, 403, c.do("GET", "/api/v1/admin/campaigns", nil, f.ngo).Code)

	// public home-page numbers need no sign-in
	r = c.do("GET", "/api/v1/stats", nil, "")
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.NotEmpty(t, r.Str("data.total_raised"))
	assert.GreaterOrEqual(t, r.Get("data.verified_ngos"), float64(1))
	assert.GreaterOrEqual(t, r.Get("data.active_campaigns"), float64(1))
}
