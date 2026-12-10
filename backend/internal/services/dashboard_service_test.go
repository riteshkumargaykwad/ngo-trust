package services_test

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/testutil"
	"github.com/trust-ngo/backend/internal/utils"
)

// ---------------------------------------------------------------- donor dashboard

func TestDonorDashboard_CountsOnlySuccessfulDonations(t *testing.T) {
	e := newDonationEnv(t)
	other := testutil.PublishedCampaign(t, e.a, e.owner, e.camp.CategoryID, "Second "+testutil.Token())

	testutil.Pay(t, e.a, e.donor, e.donate(t, "1000").Donation.ID)
	testutil.Pay(t, e.a, e.donor, e.donate(t, "250.50").Donation.ID)
	res, err := e.a.Donations.Donate(ctx, e.actor(), other.ID, services.DonateInput{Amount: "500"})
	require.NoError(t, err)
	testutil.Pay(t, e.a, e.donor, res.Donation.ID)
	e.donate(t, "700")           // initiated: not counted
	failed := e.donate(t, "800") // failed: not counted
	_, err = e.a.Donations.MockPay(ctx, e.actor(), failed.Donation.ID, "failed")
	require.NoError(t, err)
	_, err = e.a.Subscriptions.Subscribe(ctx, e.actor(), e.camp.ID, services.DonateInput{Amount: "300"})
	require.NoError(t, err)

	d, err := e.a.Dashboard.Donor(ctx, e.actor())
	require.NoError(t, err)
	eqMoney(t, "1750.50", d.Stats.TotalDonated)
	assert.Equal(t, 3, d.Stats.DonationCount)
	assert.Equal(t, 2, d.Stats.CampaignsSupported)
	assert.Equal(t, 1, d.Stats.ActiveMonthly)
	eqMoney(t, "300", d.Stats.MonthlyCommitment)

	require.Len(t, d.ByCategory, 1, "both campaigns are in the same category")
	eqMoney(t, "1750.50", d.ByCategory[0].Amount)
	require.Len(t, d.Monthly, services.DashboardMonths)
	eqMoney(t, "1750.50", d.Monthly[len(d.Monthly)-1].Amount)
	eqMoney(t, "0", d.Monthly[0].Amount)
	assert.Len(t, d.Recent, 5)
	require.Len(t, d.Subscriptions, 1)
}

func TestDonorDashboard_EmptyForANewDonorAndDonorsOnly(t *testing.T) {
	e := newDonationEnv(t)
	d, err := e.a.Dashboard.Donor(ctx, e.actor())
	require.NoError(t, err)
	eqMoney(t, "0", d.Stats.TotalDonated)
	assert.Empty(t, d.ByCategory)
	assert.Empty(t, d.Recent)
	assert.Len(t, d.Monthly, services.DashboardMonths)

	for _, who := range []models.Actor{testutil.ActorOf(e.owner), testutil.ActorOf(testutil.Admin(t, e.a))} {
		_, err := e.a.Dashboard.Donor(ctx, who)
		assert.Equal(t, 403, appErr(t, err).Status)
	}
}

// ---------------------------------------------------------------- NGO dashboard

func TestNGODashboard_ScopedToItsOwnCampaigns(t *testing.T) {
	e := newDonationEnv(t)
	second := testutil.PublishedCampaign(t, e.a, e.owner, e.camp.CategoryID, "Another "+testutil.Token())
	// a different NGO's money must never show up here
	rival := testutil.Register(t, e.a, models.RoleNGOAdmin)
	testutil.VerifiedNGO(t, e.a, rival)
	rivalCamp := testutil.PublishedCampaign(t, e.a, rival, e.camp.CategoryID, "Rival "+testutil.Token())
	rivalRes, err := e.a.Donations.Donate(ctx, e.actor(), rivalCamp.ID, services.DonateInput{Amount: "9999"})
	require.NoError(t, err)
	testutil.Pay(t, e.a, e.donor, rivalRes.Donation.ID)

	anon := testutil.Donor(t, e.a)
	r1, err := e.a.Donations.Donate(ctx, testutil.ActorOf(anon), e.camp.ID, services.DonateInput{Amount: "2000", Anonymous: true})
	require.NoError(t, err)
	testutil.Pay(t, e.a, anon, r1.Donation.ID)
	testutil.Pay(t, e.a, e.donor, e.donate(t, "1500").Donation.ID)
	r3, err := e.a.Donations.Donate(ctx, e.actor(), second.ID, services.DonateInput{Amount: "500"})
	require.NoError(t, err)
	testutil.Pay(t, e.a, e.donor, r3.Donation.ID)

	d, err := e.a.Dashboard.NGO(ctx, testutil.ActorOf(e.owner))
	require.NoError(t, err)
	assert.Equal(t, models.NGOVerified, d.NGO.Status)
	assert.Equal(t, 2, d.Stats.CampaignsActive)
	assert.Equal(t, 0, d.Stats.CampaignsDraft)
	eqMoney(t, "4000", d.Stats.TotalRaised)
	eqMoney(t, "200000", d.Stats.TotalTarget)
	assert.Equal(t, 3, d.Stats.DonationCount)
	assert.Equal(t, 2, d.Stats.DonorCount, "two different donors")
	eqMoney(t, "4000", d.Stats.Raised30d)

	require.Len(t, d.Daily, services.DashboardDays)
	eqMoney(t, "4000", d.Daily[len(d.Daily)-1].Amount)
	eqMoney(t, "0", d.Daily[0].Amount)
	require.Len(t, d.Campaigns, 2)
	eqMoney(t, "3500", d.Campaigns[0].Amount)
	require.Len(t, d.Recent, 3)
	anonymous := 0
	for _, r := range d.Recent {
		if r.IsAnonymous {
			anonymous++
		}
	}
	assert.Equal(t, 1, anonymous)
}

func TestNGODashboard_Guards(t *testing.T) {
	e := newDonationEnv(t)
	_, err := e.a.Dashboard.NGO(ctx, e.actor())
	assert.Equal(t, 403, appErr(t, err).Status, "donor")
	fresh := testutil.Register(t, e.a, models.RoleNGOAdmin)
	_, err = e.a.Dashboard.NGO(ctx, testutil.ActorOf(fresh))
	assert.Equal(t, 404, appErr(t, err).Status, "no NGO registered yet")
}

// ---------------------------------------------------------------- admin dashboard and lists

func TestAdminDashboard_ReflectsNewActivity(t *testing.T) {
	e := newDonationEnv(t)
	admin := testutil.ActorOf(testutil.Admin(t, e.a))
	before, err := e.a.Dashboard.Admin(ctx, admin)
	require.NoError(t, err)

	pending := testutil.Register(t, e.a, models.RoleNGOAdmin)
	_, err = e.a.NGOs.Create(ctx, testutil.ActorOf(pending), testutil.NGOInput())
	require.NoError(t, err)
	paid := testutil.Pay(t, e.a, e.donor, e.donate(t, "1234.50").Donation.ID)
	_, err = e.a.Donations.Refund(ctx, admin, testutil.Pay(t, e.a, e.donor, e.donate(t, "100").Donation.ID).Donation.ID, "test refund")
	require.NoError(t, err)

	after, err := e.a.Dashboard.Admin(ctx, admin)
	require.NoError(t, err)
	assert.Equal(t, before.Stats.NGOPending+1, after.Stats.NGOPending)
	assert.Equal(t, before.PendingTotal+1, after.PendingTotal)
	assert.Equal(t, before.Stats.DonationCount+1, after.Stats.DonationCount, "the refunded one no longer counts")
	assert.True(t, after.Stats.TotalRaised.Sub(before.Stats.TotalRaised).Equal(decimal.RequireFromString("1234.50")))
	assert.True(t, after.Stats.TotalRefunded.Sub(before.Stats.TotalRefunded).Equal(decimal.RequireFromString("100")))
	assert.GreaterOrEqual(t, after.Stats.Donors, before.Stats.Donors)

	require.Len(t, after.Daily, services.DashboardDays)
	assert.True(t, after.Daily[len(after.Daily)-1].Amount.GreaterThanOrEqual(decimal.RequireFromString("1234.50")))
	for i := 1; i < len(after.Daily); i++ {
		assert.Equal(t, after.Daily[i-1].Day.AddDate(0, 0, 1), after.Daily[i].Day, "consecutive days")
	}
	assert.LessOrEqual(t, len(after.PendingNGOs), 5)
	require.NotEmpty(t, after.RecentDonations)
	assert.NotNil(t, after.RecentDonations[0].Donor, "admin sees who donated")
	require.NotEmpty(t, after.Activity)
	for i := 1; i < len(after.Activity); i++ {
		assert.Greater(t, after.Activity[i-1].ID, after.Activity[i].ID, "newest first")
	}
	for i := 1; i < len(after.TopCampaigns); i++ {
		assert.True(t, after.TopCampaigns[i-1].Amount.GreaterThanOrEqual(after.TopCampaigns[i].Amount))
	}
	assert.NotEmpty(t, after.Categories)
	_ = paid

	for _, who := range []models.Actor{e.actor(), testutil.ActorOf(e.owner)} {
		_, err := e.a.Dashboard.Admin(ctx, who)
		assert.Equal(t, 403, appErr(t, err).Status)
	}
}

func TestAdminDonationsList(t *testing.T) {
	e := newDonationEnv(t)
	admin := testutil.ActorOf(testutil.Admin(t, e.a))
	testutil.Pay(t, e.a, e.donor, e.donate(t, "300").Donation.ID)
	e.donate(t, "400")

	all, err := e.a.Dashboard.AdminDonations(ctx, admin, "", utils.Page{Page: 1, Limit: 5})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, all.Total, int64(2))
	require.NotEmpty(t, all.Items)
	assert.NotNil(t, all.Items[0].Donor)
	assert.NotNil(t, all.Items[0].Campaign)

	ok, err := e.a.Dashboard.AdminDonations(ctx, admin, models.DonationSuccess, utils.Page{Page: 1, Limit: 50})
	require.NoError(t, err)
	for _, d := range ok.Items {
		assert.Equal(t, models.DonationSuccess, d.Status)
	}
	_, err = e.a.Dashboard.AdminDonations(ctx, admin, "bogus", utils.Page{Page: 1, Limit: 5})
	assert.Equal(t, []string{"status"}, fieldsOf(appErr(t, err)))
	_, err = e.a.Dashboard.AdminDonations(ctx, e.actor(), "", utils.Page{Page: 1, Limit: 5})
	assert.Equal(t, 403, appErr(t, err).Status)
}

func TestAdminCampaignsListIncludesDrafts(t *testing.T) {
	e := newDonationEnv(t)
	admin := testutil.ActorOf(testutil.Admin(t, e.a))
	draft, err := e.a.Campaign.Create(ctx, testutil.ActorOf(e.owner), testutil.CampaignInput(e.camp.CategoryID, "Hidden draft "+testutil.Token()))
	require.NoError(t, err)

	page, err := e.a.Campaign.AdminList(ctx, admin, services.ListQuery{Status: models.CampaignDraft, Query: draft.Title, Page: utils.Page{Page: 1, Limit: 10}})
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, draft.ID, page.Items[0].ID)
	all, err := e.a.Campaign.AdminList(ctx, admin, services.ListQuery{Query: "Hidden draft", Page: utils.Page{Page: 1, Limit: 50}})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, all.Total, int64(1))

	_, err = e.a.Campaign.AdminList(ctx, admin, services.ListQuery{Status: "weird", Page: utils.Page{Page: 1, Limit: 10}})
	assert.Equal(t, []string{"status"}, fieldsOf(appErr(t, err)))
	_, err = e.a.Campaign.AdminList(ctx, testutil.ActorOf(e.owner), services.ListQuery{Page: utils.Page{Page: 1, Limit: 10}})
	assert.Equal(t, 403, appErr(t, err).Status)
}

func TestDashboardSeriesAreFilledWithZeroDays(t *testing.T) {
	e := newDonationEnv(t)
	// a donation "paid" 3 days ago appears on that day, other days are zero
	d := testutil.Pay(t, e.a, e.donor, e.donate(t, "640").Donation.ID).Donation
	require.NoError(t, testutil.DB(t).Exec("UPDATE donations SET paid_at = now() - interval '3 days' WHERE id = ?", d.ID).Error)

	dash, err := e.a.Dashboard.NGO(ctx, testutil.ActorOf(e.owner))
	require.NoError(t, err)
	require.Len(t, dash.Daily, services.DashboardDays)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	threeAgo := dash.Daily[len(dash.Daily)-1-3]
	assert.Equal(t, today.AddDate(0, 0, -3), threeAgo.Day)
	eqMoney(t, "640", threeAgo.Amount)
	eqMoney(t, "0", dash.Daily[len(dash.Daily)-1].Amount)
}
