package presenters

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
)

func dec(s string) decimal.Decimal { d, _ := decimal.NewFromString(s); return d }

func TestProgressPercent(t *testing.T) { // AC3.10
	cases := []struct {
		raised, target string
		want           float64
	}{
		{"0", "100000", 0},
		{"25000", "100000", 25},
		{"33333.33", "100000", 33.3},
		{"1", "3", 33.3},
		{"2", "3", 66.7},
		{"100000", "100000", 100},
		{"150000", "100000", 150}, // over-funded is not capped
		{"10", "0", 0},            // never divides by zero
	}
	for _, c := range cases {
		assert.Equal(t, c.want, ProgressPercent(dec(c.raised), dec(c.target)), "%s of %s", c.raised, c.target)
	}
}

func TestDaysLeft(t *testing.T) { // AC3.10
	now := time.Date(2026, 5, 10, 18, 45, 0, 0, time.UTC)
	date := func(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }
	assert.Equal(t, 0, DaysLeft(date("2026-05-10"), now), "ends today")
	assert.Equal(t, 1, DaysLeft(date("2026-05-11"), now))
	assert.Equal(t, 30, DaysLeft(date("2026-06-09"), now))
	assert.Equal(t, 0, DaysLeft(date("2026-05-01"), now), "past dates are 0, never negative")
	// the time of day does not matter
	assert.Equal(t, 1, DaysLeft(date("2026-05-11"), time.Date(2026, 5, 10, 0, 0, 1, 0, time.UTC)))
	assert.Equal(t, 1, DaysLeft(date("2026-05-11"), time.Date(2026, 5, 10, 23, 59, 59, 0, time.UTC)))
}

func TestCampaignView(t *testing.T) {
	cid, nid := uuid.New(), uuid.New()
	impact := "Screens one person"
	c := &models.Campaign{
		ID: uuid.New(), Title: "Eye camp", TargetAmount: dec("100000"), RaisedAmount: dec("25000.5"), MinDonation: dec("100"),
		StartDate: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 6, 9, 0, 0, 0, 0, time.UTC),
		Status:   models.CampaignActive,
		Category: &models.Category{ID: cid, Name: "Eye-care", Slug: "eye-care"},
		NGO:      &models.NGO{ID: nid, Name: "Helping Hands", Status: models.NGOVerified},
		Tiers:    []models.DonationTier{{ID: uuid.New(), Label: "Screening", Amount: dec("500"), ImpactText: &impact}},
	}
	now := time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC)

	v := Campaign(c, now, true)
	assert.Equal(t, "100000.00", v.TargetAmount, "money is a string with 2 decimals")
	assert.Equal(t, "25000.50", v.RaisedAmount)
	assert.Equal(t, "100.00", v.MinDonation)
	assert.Equal(t, 25.0, v.ProgressPercent)
	assert.Equal(t, 30, v.DaysLeft)
	assert.Equal(t, "2026-06-09", v.EndDate)
	require.NotNil(t, v.NGO)
	assert.True(t, v.NGO.Verified)
	assert.Equal(t, "eye-care", v.Category.Slug)
	require.Len(t, v.Tiers, 1)
	assert.Equal(t, "500.00", v.Tiers[0].Amount)

	assert.Empty(t, Campaign(c, now, false).Tiers, "list view has no tiers")
	assert.Len(t, Campaigns([]models.Campaign{*c, *c}, now), 2)
	assert.NotNil(t, Campaigns(nil, now), "empty list is [] not null")
}

func TestNGOView_HidesPrivateFieldsFromThePublic(t *testing.T) {
	note, reg := "Documents unclear", "REG-1"
	n := &models.NGO{ID: uuid.New(), Name: "Helping Hands", RegistrationNo: reg, Status: models.NGORejected, ReviewNote: &note,
		Documents: []models.NGODocument{{ID: uuid.New(), DocType: "pan_card", FileName: "pan.pdf", FileURL: "ngo-documents/secret-key.pdf", SHA256: "abc"}},
		Owner:     &models.User{Name: "Owner", Email: "o@example.org"}}

	pub := NGO(n, false)
	assert.Nil(t, pub.RegistrationNo)
	assert.Nil(t, pub.ReviewNote)
	assert.Empty(t, pub.Documents)
	assert.Nil(t, pub.Owner)
	assert.False(t, pub.Verified)

	priv := NGO(n, true)
	require.NotNil(t, priv.RegistrationNo)
	assert.Equal(t, "REG-1", *priv.RegistrationNo)
	assert.Equal(t, note, *priv.ReviewNote)
	require.Len(t, priv.Documents, 1)
	assert.Equal(t, "/api/v1/documents/"+n.Documents[0].ID.String()+"/file", priv.Documents[0].DownloadURL)
	assert.NotContains(t, priv.Documents[0].DownloadURL, "secret-key", "the storage key never leaks")
	require.NotNil(t, priv.Owner)
	assert.Equal(t, "o@example.org", priv.Owner.Email)
	assert.True(t, NGO(&models.NGO{Status: models.NGOVerified}, false).Verified)
}

func TestUserViewNeverContainsThePasswordHash(t *testing.T) {
	u := &models.User{ID: uuid.New(), Name: "A", Email: "a@b.co", PasswordHash: "$2a$12$secrethash", Role: models.RoleDonor}
	v := User(u)
	assert.NotContains(t, v.ID+v.Name+v.Email+v.Role, "secrethash")
}
