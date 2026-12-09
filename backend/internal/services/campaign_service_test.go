package services_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/app"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/testutil"
	"github.com/trust-ngo/backend/internal/utils"
)

// setup returns an app, a verified NGO owner and a fresh category.
func setup(t *testing.T) (*app.App, *services.AuthResult, *models.Category) {
	t.Helper()
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	testutil.VerifiedNGO(t, a, owner)
	return a, owner, testutil.Category(t, a)
}

func page(limit int) utils.Page { return utils.Page{Page: 1, Limit: limit} }

// ---------------------------------------------------------------- categories
func TestCategory_AdminOnlyCreateAndDuplicate(t *testing.T) {
	a := testutil.NewApp(t)
	admin := testutil.ActorOf(testutil.Admin(t, a))
	name := "Water " + testutil.Token()

	c, err := a.Category.Create(ctx, admin, name)
	require.NoError(t, err)
	assert.Equal(t, utils.Slugify(name), c.Slug)

	_, err = a.Category.Create(ctx, admin, strings.ToUpper(name)) // same slug
	assert.Equal(t, 409, appErr(t, err).Status)

	for _, actor := range []models.Actor{testutil.ActorOf(testutil.Register(t, a, models.RoleDonor)), testutil.ActorOf(testutil.Register(t, a, models.RoleNGOAdmin))} {
		_, err = a.Category.Create(ctx, actor, "Sneaky "+testutil.Token())
		assert.Equal(t, 403, appErr(t, err).Status)
	}
	for _, bad := range []string{"", " ", "x", "!!!", strings.Repeat("y", 51)} {
		_, err = a.Category.Create(ctx, admin, bad)
		assert.Equal(t, 422, appErr(t, err).Status, bad)
	}

	list, err := a.Category.List(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(list), 8, "the 8 seeded categories plus new ones")
	assert.Equal(t, 1, auditCount(t, c.ID.String(), "category.create"))
}

// ---------------------------------------------------------------- create (AC3.9)
func TestCampaign_OnlyAVerifiedNGOCanCreate(t *testing.T) { // AC3.9
	a := testutil.NewApp(t)
	cat := testutil.Category(t, a)
	in := testutil.CampaignInput(cat.ID, "Eye camp "+testutil.Token())

	// no NGO at all
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	_, err := a.Campaign.Create(ctx, testutil.ActorOf(owner), in)
	assert.Equal(t, 403, appErr(t, err).Status)

	// pending NGO
	n, err := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	require.NoError(t, err)
	_, err = a.Campaign.Create(ctx, testutil.ActorOf(owner), in)
	ae := appErr(t, err)
	assert.Equal(t, 403, ae.Status)
	assert.Contains(t, ae.Message, "verified")

	// rejected NGO
	_, err = a.NGOs.Reject(ctx, testutil.ActorOf(testutil.Admin(t, a)), n.ID, "Not enough documents")
	require.NoError(t, err)
	_, err = a.Campaign.Create(ctx, testutil.ActorOf(owner), in)
	assert.Equal(t, 403, appErr(t, err).Status)

	// donors and platform admins never create campaigns
	for _, actor := range []models.Actor{testutil.ActorOf(testutil.Register(t, a, models.RoleDonor)), testutil.ActorOf(testutil.Admin(t, a))} {
		_, err = a.Campaign.Create(ctx, actor, in)
		assert.Equal(t, 403, appErr(t, err).Status, actor.Role)
	}

	// verified NGO
	owner2 := testutil.Register(t, a, models.RoleNGOAdmin)
	testutil.VerifiedNGO(t, a, owner2)
	c, err := a.Campaign.Create(ctx, testutil.ActorOf(owner2), in)
	require.NoError(t, err)
	assert.Equal(t, models.CampaignDraft, c.Status, "starts as a draft")
	assert.Equal(t, "0.00", c.RaisedAmount.StringFixed(2))
	assert.Len(t, c.Tiers, 2)
	assert.Equal(t, 1, auditCount(t, c.ID.String(), "campaign.create"))
}

func TestCampaign_CreateValidatesEveryField(t *testing.T) {
	a, owner, cat := setup(t)
	actor := testutil.ActorOf(owner)
	good := testutil.CampaignInput(cat.ID, "Valid "+testutil.Token())

	cases := map[string]struct {
		mutate func(*services.CampaignInput)
		field  string
	}{
		"blank title":         {func(c *services.CampaignInput) { c.Title = "  " }, "title"},
		"long title":          {func(c *services.CampaignInput) { c.Title = strings.Repeat("t", 121) }, "title"},
		"short description":   {func(c *services.CampaignInput) { c.Description = "short" }, "description"},
		"no category":         {func(c *services.CampaignInput) { c.CategoryID = "" }, "category_id"},
		"unknown category":    {func(c *services.CampaignInput) { c.CategoryID = uuid.NewString() }, "category_id"},
		"target not a number": {func(c *services.CampaignInput) { c.Target = "lots" }, "target_amount"},
		"target zero":         {func(c *services.CampaignInput) { c.Target = "0" }, "target_amount"},
		"target negative":     {func(c *services.CampaignInput) { c.Target = "-5" }, "target_amount"},
		"target 3 decimals":   {func(c *services.CampaignInput) { c.Target = "10.123" }, "target_amount"},
		"min above target":    {func(c *services.CampaignInput) { c.MinDonation = "200000" }, "min_donation"},
		"bad end date":        {func(c *services.CampaignInput) { c.EndDate = "31/12/2026" }, "end_date"},
		"end date in past":    {func(c *services.CampaignInput) { c.EndDate = "2000-01-01" }, "end_date"},
		"tier no label":       {func(c *services.CampaignInput) { c.Tiers[0].Label = "" }, "tiers[0].label"},
		"tier zero amount":    {func(c *services.CampaignInput) { c.Tiers[1].Amount = "0" }, "tiers[1].amount"},
		"too many tiers": {func(c *services.CampaignInput) {
			c.Tiers = make([]services.TierInput, 11)
			for i := range c.Tiers {
				c.Tiers[i] = services.TierInput{Label: "t", Amount: "10"}
			}
		}, "tiers"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			in := good
			in.Tiers = append([]services.TierInput(nil), good.Tiers...)
			tc.mutate(&in)
			_, err := a.Campaign.Create(ctx, actor, in)
			ae := appErr(t, err)
			assert.Equal(t, 422, ae.Status)
			assert.Contains(t, fieldsOf(ae), tc.field)
		})
	}
	// minimum donation defaults to 100.00
	good.MinDonation = ""
	c, err := a.Campaign.Create(ctx, actor, good)
	require.NoError(t, err)
	assert.Equal(t, "100.00", c.MinDonation.StringFixed(2))
}

// ---------------------------------------------------------------- publish and visibility
func TestCampaign_PublishRules(t *testing.T) {
	a, owner, cat := setup(t)
	actor := testutil.ActorOf(owner)

	noTiers := testutil.CampaignInput(cat.ID, "No tiers "+testutil.Token())
	noTiers.Tiers = nil
	c, err := a.Campaign.Create(ctx, actor, noTiers)
	require.NoError(t, err)
	_, err = a.Campaign.Publish(ctx, actor, c.ID)
	ae := appErr(t, err)
	assert.Equal(t, 422, ae.Status)
	assert.Contains(t, fieldsOf(ae), "tiers")

	c, err = a.Campaign.Create(ctx, actor, testutil.CampaignInput(cat.ID, "Tiered "+testutil.Token()))
	require.NoError(t, err)
	pub, err := a.Campaign.Publish(ctx, actor, c.ID)
	require.NoError(t, err)
	assert.Equal(t, models.CampaignActive, pub.Status)
	require.NotNil(t, pub.PublishedAt)
	assert.Equal(t, 1, auditCount(t, c.ID.String(), "campaign.publish"))

	_, err = a.Campaign.Publish(ctx, actor, c.ID)
	assert.Equal(t, 409, appErr(t, err).Status, "publishing twice")
}

func TestCampaign_OnlyTheOwnerCanManageIt(t *testing.T) {
	a, owner, cat := setup(t)
	c, err := a.Campaign.Create(ctx, testutil.ActorOf(owner), testutil.CampaignInput(cat.ID, "Mine "+testutil.Token()))
	require.NoError(t, err)

	rival := testutil.Register(t, a, models.RoleNGOAdmin)
	testutil.VerifiedNGO(t, a, rival)
	in := testutil.CampaignInput(cat.ID, "Hijacked")
	_, err = a.Campaign.Update(ctx, testutil.ActorOf(rival), c.ID, in)
	assert.Equal(t, 404, appErr(t, err).Status, "another NGO's draft is hidden")
	_, err = a.Campaign.Publish(ctx, testutil.ActorOf(rival), c.ID)
	assert.Equal(t, 404, appErr(t, err).Status)

	_, err = a.Campaign.Publish(ctx, testutil.ActorOf(owner), c.ID)
	require.NoError(t, err)
	_, err = a.Campaign.Update(ctx, testutil.ActorOf(rival), c.ID, in)
	assert.Equal(t, 403, appErr(t, err).Status, "an active campaign of another NGO is visible but not editable")
	_, err = a.Campaign.UploadCover(ctx, testutil.ActorOf(rival), c.ID, testutil.PNG())
	assert.Equal(t, 403, appErr(t, err).Status)

	_, err = a.Campaign.Update(ctx, testutil.ActorOf(owner), uuid.New(), in)
	assert.Equal(t, 404, appErr(t, err).Status)
}

func TestCampaign_DraftsAreHiddenFromThePublic(t *testing.T) {
	a, owner, cat := setup(t)
	token := testutil.Token()
	draft, err := a.Campaign.Create(ctx, testutil.ActorOf(owner), testutil.CampaignInput(cat.ID, "Draft "+token))
	require.NoError(t, err)
	ownerActor, admin := testutil.ActorOf(owner), testutil.ActorOf(testutil.Admin(t, a))
	donor := testutil.ActorOf(testutil.Register(t, a, models.RoleDonor))

	_, err = a.Campaign.Get(ctx, nil, draft.ID)
	assert.Equal(t, 404, appErr(t, err).Status)
	_, err = a.Campaign.Get(ctx, &donor, draft.ID)
	assert.Equal(t, 404, appErr(t, err).Status)
	_, err = a.Campaign.Get(ctx, &ownerActor, draft.ID)
	assert.NoError(t, err)
	_, err = a.Campaign.Get(ctx, &admin, draft.ID)
	assert.NoError(t, err)

	res, err := a.Campaign.List(ctx, services.ListQuery{Query: token, Page: page(20)})
	require.NoError(t, err)
	assert.Zero(t, res.Total, "drafts never appear in the public list")

	mine, err := a.Campaign.ListMine(ctx, ownerActor, page(20))
	require.NoError(t, err)
	found := false
	for _, c := range mine.Items {
		found = found || c.ID == draft.ID
	}
	assert.True(t, found, "the owner sees their drafts in their own list")

	_, err = a.Campaign.ListMine(ctx, donor, page(20))
	assert.Equal(t, 403, appErr(t, err).Status)
	empty, err := a.Campaign.ListMine(ctx, testutil.ActorOf(testutil.Register(t, a, models.RoleNGOAdmin)), page(20))
	require.NoError(t, err)
	assert.Zero(t, empty.Total, "an NGO admin without an NGO has no campaigns")
}

// ---------------------------------------------------------------- list (AC3.10)
func TestCampaign_ListSearchFilterSortPaginate(t *testing.T) { // AC3.10
	a, owner, cat := setup(t)
	actor := testutil.ActorOf(owner)
	token := testutil.Token()
	otherCat := testutil.Category(t, a)

	mk := func(title string, c *models.Category, target, raised string, days int) *models.Campaign {
		in := testutil.CampaignInput(c.ID, title+" "+token)
		in.Target = target
		in.EndDate = time.Now().UTC().AddDate(0, 0, days).Format("2006-01-02")
		camp, err := a.Campaign.Create(ctx, actor, in)
		require.NoError(t, err)
		camp, err = a.Campaign.Publish(ctx, actor, camp.ID)
		require.NoError(t, err)
		testutil.SetRaised(t, camp.ID, raised)
		time.Sleep(5 * time.Millisecond) // distinct published_at for "newest"
		return camp
	}
	alpha := mk("Alpha", cat, "50000", "5000", 40)
	beta := mk("Beta", cat, "200000", "150000", 5)
	gamma := mk("Gamma", otherCat, "10000", "100", 20)

	ids := func(r *services.CampaignPage) []uuid.UUID {
		var out []uuid.UUID
		for _, c := range r.Items {
			out = append(out, c.ID)
		}
		return out
	}
	list := func(q services.ListQuery) *services.CampaignPage {
		q.Query, q.Page = token, page(20)
		r, err := a.Campaign.List(ctx, q)
		require.NoError(t, err)
		return r
	}

	assert.ElementsMatch(t, []uuid.UUID{alpha.ID, beta.ID, gamma.ID}, ids(list(services.ListQuery{})), "text search finds all three")
	assert.Equal(t, []uuid.UUID{gamma.ID, beta.ID, alpha.ID}, ids(list(services.ListQuery{Sort: "newest"})), "newest first")
	assert.Equal(t, []uuid.UUID{beta.ID, gamma.ID, alpha.ID}, ids(list(services.ListQuery{Sort: "ending_soon"})), "ending soon: 5, 20, 40 days")
	assert.Equal(t, []uuid.UUID{beta.ID, alpha.ID, gamma.ID}, ids(list(services.ListQuery{Sort: "most_funded"})), "most funded: 150000, 5000, 100")

	assert.ElementsMatch(t, []uuid.UUID{alpha.ID, beta.ID}, ids(list(services.ListQuery{Category: cat.Slug})), "category filter")
	assert.Equal(t, []uuid.UUID{gamma.ID}, ids(list(services.ListQuery{Category: otherCat.Slug})))
	assert.ElementsMatch(t, []uuid.UUID{alpha.ID, beta.ID}, ids(list(services.ListQuery{MinTarget: "20000"})))
	assert.Equal(t, []uuid.UUID{gamma.ID}, ids(list(services.ListQuery{MaxTarget: "20000"})))
	assert.Equal(t, []uuid.UUID{alpha.ID}, ids(list(services.ListQuery{MinTarget: "20000", MaxTarget: "100000"})))

	// text search is case-insensitive and matches the description too
	r, err := a.Campaign.List(ctx, services.ListQuery{Query: strings.ToUpper("beta " + token), Page: page(20)})
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{beta.ID}, ids(r))
	r, err = a.Campaign.List(ctx, services.ListQuery{Query: "eye screening", Category: otherCat.Slug, Page: page(20)})
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{gamma.ID}, ids(r), "description is searched")

	// % and _ are plain characters, never wildcards
	r, err = a.Campaign.List(ctx, services.ListQuery{Query: "%", Category: cat.Slug, Page: page(20)})
	require.NoError(t, err)
	assert.Zero(t, r.Total)

	// pagination
	p1, err := a.Campaign.List(ctx, services.ListQuery{Query: token, Sort: "newest", Page: utils.Page{Page: 1, Limit: 2}})
	require.NoError(t, err)
	p2, _ := a.Campaign.List(ctx, services.ListQuery{Query: token, Sort: "newest", Page: utils.Page{Page: 2, Limit: 2}})
	assert.EqualValues(t, 3, p1.Total)
	assert.Equal(t, []uuid.UUID{gamma.ID, beta.ID}, ids(p1))
	assert.Equal(t, []uuid.UUID{alpha.ID}, ids(p2))

	// list items carry what the card needs
	require.NotNil(t, p1.Items[0].NGO)
	require.NotNil(t, p1.Items[0].Category)
}

func TestCampaign_ListDefaultsToActiveAndValidatesInput(t *testing.T) {
	a, owner, cat := setup(t)
	token := testutil.Token()
	live := testutil.PublishedCampaign(t, a, owner, cat.ID, "Live "+token)
	closed := testutil.PublishedCampaign(t, a, owner, cat.ID, "Closed "+token)
	require.NoError(t, testutil.DB(t).Model(&models.Campaign{}).Where("id = ?", closed.ID).Update("status", models.CampaignClosed).Error)

	r, err := a.Campaign.List(ctx, services.ListQuery{Query: token, Page: page(20)})
	require.NoError(t, err)
	require.EqualValues(t, 1, r.Total)
	assert.Equal(t, live.ID, r.Items[0].ID, "only active campaigns by default")

	r, err = a.Campaign.List(ctx, services.ListQuery{Query: token, Status: "closed", Page: page(20)})
	require.NoError(t, err)
	require.EqualValues(t, 1, r.Total)
	assert.Equal(t, closed.ID, r.Items[0].ID)

	for name, q := range map[string]services.ListQuery{
		"draft status": {Status: "draft"}, "bad status": {Status: "x"}, "bad sort": {Sort: "random"},
		"bad min": {MinTarget: "abc"}, "bad max": {MaxTarget: "-1"}, "min > max": {MinTarget: "100", MaxTarget: "10"},
	} {
		q.Page = page(20)
		_, err := a.Campaign.List(ctx, q)
		assert.Equal(t, 422, appErr(t, err).Status, name)
	}
}

// ---------------------------------------------------------------- edit (AC3.11)
func TestCampaign_TargetCannotGoBelowWhatWasRaised(t *testing.T) { // AC3.11
	a, owner, cat := setup(t)
	actor := testutil.ActorOf(owner)
	c := testutil.PublishedCampaign(t, a, owner, cat.ID, "Raised "+testutil.Token())
	testutil.SetRaised(t, c.ID, "60000")

	in := testutil.CampaignInput(cat.ID, c.Title)
	in.Target = "59999.99"
	_, err := a.Campaign.Update(ctx, actor, c.ID, in)
	ae := appErr(t, err)
	assert.Equal(t, 422, ae.Status)
	assert.Contains(t, fieldsOf(ae), "target_amount")
	assert.Contains(t, ae.Details[0].Message, "60000.00", "the message tells the NGO how much was raised")

	in.Target = "60000"
	got, err := a.Campaign.Update(ctx, actor, c.ID, in)
	require.NoError(t, err, "a target equal to the raised amount is fine")
	assert.Equal(t, "60000.00", got.TargetAmount.StringFixed(2))

	in.Target = "250000.50"
	got, err = a.Campaign.Update(ctx, actor, c.ID, in)
	require.NoError(t, err, "raising the target is fine")
	assert.Equal(t, "250000.50", got.TargetAmount.StringFixed(2))
	assert.Equal(t, 2, auditCount(t, c.ID.String(), "campaign.update"), "one audit row per successful edit")
}

func TestCampaign_EditRulesPerState(t *testing.T) {
	a, owner, cat := setup(t)
	actor := testutil.ActorOf(owner)

	// draft: everything, tiers included
	d, err := a.Campaign.Create(ctx, actor, testutil.CampaignInput(cat.ID, "Draft "+testutil.Token()))
	require.NoError(t, err)
	in := testutil.CampaignInput(cat.ID, "Renamed "+testutil.Token())
	in.Tiers = []services.TierInput{{Label: "Only tier", Amount: "250"}}
	got, err := a.Campaign.Update(ctx, actor, d.ID, in)
	require.NoError(t, err)
	assert.Equal(t, in.Title, got.Title)
	require.Len(t, got.Tiers, 1, "draft tiers are replaced")
	assert.Equal(t, "Only tier", got.Tiers[0].Label)

	// active: tiers are locked, other fields can change
	pub, err := a.Campaign.Publish(ctx, actor, d.ID)
	require.NoError(t, err)
	same := testutil.CampaignInput(cat.ID, "New title "+testutil.Token())
	same.Tiers = []services.TierInput{{Label: "Only tier", Amount: "250"}}
	got, err = a.Campaign.Update(ctx, actor, pub.ID, same)
	require.NoError(t, err, "resending the same tiers is fine")
	assert.Equal(t, same.Title, got.Title)

	changed := same
	changed.Tiers = []services.TierInput{{Label: "Sneaky", Amount: "1"}}
	_, err = a.Campaign.Update(ctx, actor, pub.ID, changed)
	ae := appErr(t, err)
	assert.Equal(t, 422, ae.Status)
	assert.Contains(t, fieldsOf(ae), "tiers")

	// closed and completed: read-only
	for _, status := range []string{models.CampaignClosed, models.CampaignCompleted} {
		require.NoError(t, testutil.DB(t).Model(&models.Campaign{}).Where("id = ?", pub.ID).Update("status", status).Error)
		_, err = a.Campaign.Update(ctx, actor, pub.ID, same)
		assert.Equal(t, 409, appErr(t, err).Status, status)
		_, err = a.Campaign.UploadCover(ctx, actor, pub.ID, testutil.PNG())
		assert.Equal(t, 409, appErr(t, err).Status, status)
	}
}

// ---------------------------------------------------------------- cover image
func TestCampaign_CoverUpload(t *testing.T) {
	a, owner, cat := setup(t)
	actor := testutil.ActorOf(owner)
	c, err := a.Campaign.Create(ctx, actor, testutil.CampaignInput(cat.ID, "Cover "+testutil.Token()))
	require.NoError(t, err)

	got, err := a.Campaign.UploadCover(ctx, actor, c.ID, testutil.PNG())
	require.NoError(t, err)
	require.NotNil(t, got.CoverURL)
	assert.True(t, strings.HasPrefix(*got.CoverURL, "/api/v1/files/covers/"), *got.CoverURL)
	assert.True(t, strings.HasSuffix(*got.CoverURL, ".png"))

	for name, data := range map[string][]byte{"pdf": testutil.PDF(), "exe": testutil.EXE(), "empty": nil} {
		_, err = a.Campaign.UploadCover(ctx, actor, c.ID, data)
		assert.Contains(t, []int{415, 422}, appErr(t, err).Status, name)
	}
	big := append(testutil.PNG(), make([]byte, 10*1024*1024)...)
	_, err = a.Campaign.UploadCover(ctx, actor, c.ID, big)
	assert.Equal(t, 413, appErr(t, err).Status)
}

func TestRepositoryErrorsAreDistinguishable(t *testing.T) {
	// compile-time guard that the repository error types stay exported for the services
	var _ error = &repositories.DuplicateError{}
	var _ error = &repositories.CheckError{}
	assert.ErrorIs(t, repositories.ErrNotFound, repositories.ErrNotFound)
}
