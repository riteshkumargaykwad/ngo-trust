//go:build integration

package integration

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/testutil"
	"github.com/trust-ngo/backend/internal/utils"
)

// ngoWithDoc registers an NGO and uploads one PDF. Returns tokens, the NGO id and the document id.
func ngoWithDoc(c *client) (token, ngoID, docID string) {
	c.t.Helper()
	_, token, _ = register(c, models.RoleNGOAdmin)
	r := c.do("POST", "/api/v1/ngos", map[string]string{"name": "Doc NGO " + testutil.Token(), "registration_no": "REG-" + testutil.Token()}, token)
	require.Equal(c.t, 201, r.Code, string(r.Body))
	ngoID = r.Str("data.id")
	r = c.upload("/api/v1/ngos/"+ngoID+"/documents", token, map[string]string{"doc_type": "pan_card"}, "pan.pdf", testutil.PDF())
	require.Equal(c.t, 201, r.Code, string(r.Body))
	return token, ngoID, r.Str("data.id")
}

// ---------------------------------------------------------------- uploads (AC3.8)
func TestUploadRejectsWrongTypeEvenWhenRenamed(t *testing.T) { // AC3.8
	c := newClient(t)
	token, ngoID, _ := ngoWithDoc(c)
	url := "/api/v1/ngos/" + ngoID + "/documents"

	r := c.upload(url, token, map[string]string{"doc_type": "other"}, "innocent.pdf", testutil.EXE())
	assert.Equal(t, 415, r.Code, "an .exe renamed to .pdf")
	assert.Equal(t, "UNSUPPORTED_MEDIA_TYPE", r.Code2())

	r = c.upload(url, token, map[string]string{"doc_type": "other"}, "page.png", []byte("<html><script>alert(1)</script></html>"))
	assert.Equal(t, 415, r.Code, "html renamed to .png")

	r = c.upload(url, token, map[string]string{"doc_type": "other"}, "scan.pdf", testutil.PNG())
	assert.Equal(t, 201, r.Code, "the real type decides: a PNG is accepted whatever its name says")
	assert.Equal(t, "image/png", r.Str("data.mime"))
}

func TestUploadRejectsFilesOver10MB(t *testing.T) { // AC3.8
	c := newClient(t)
	token, ngoID, _ := ngoWithDoc(c)
	url := "/api/v1/ngos/" + ngoID + "/documents"

	big := append(testutil.PDF(), make([]byte, 10*1024*1024)...)
	r := c.upload(url, token, map[string]string{"doc_type": "other"}, "big.pdf", big)
	assert.Equal(t, 413, r.Code)
	assert.Equal(t, "PAYLOAD_TOO_LARGE", r.Code2())

	huge := append(testutil.PDF(), make([]byte, 30*1024*1024)...)
	r = c.upload(url, token, map[string]string{"doc_type": "other"}, "huge.pdf", huge)
	assert.Equal(t, 413, r.Code, "a body far over the limit is refused without being read into memory")

	limit := append(testutil.PDF(), make([]byte, 10*1024*1024-len(testutil.PDF()))...)
	r = c.upload(url, token, map[string]string{"doc_type": "other"}, "limit.pdf", limit)
	assert.Equal(t, 201, r.Code, "exactly 10 MB passes: %s", r.Body)
}

func TestUploadValidation(t *testing.T) {
	c := newClient(t)
	token, ngoID, _ := ngoWithDoc(c)
	url := "/api/v1/ngos/" + ngoID + "/documents"

	r := c.upload(url, token, map[string]string{"doc_type": "other"}, "", nil)
	assert.Equal(t, 422, r.Code, "no file part")
	assert.Contains(t, r.Fields(), "file")
	r = c.upload(url, token, map[string]string{"doc_type": "selfie"}, "a.pdf", testutil.PDF())
	assert.Equal(t, 422, r.Code)
	assert.Contains(t, r.Fields(), "doc_type")
	r = c.upload(url, token, map[string]string{"doc_type": "other"}, "empty.pdf", []byte{})
	assert.Equal(t, 422, r.Code, "an empty file")
}

// ---------------------------------------------------------------- the stored hash really matches (AC3.8)
func TestStoredSHA256MatchesTheFileOnDisk(t *testing.T) {
	c := newClient(t)
	token, ngoID, _ := ngoWithDoc(c)
	data := append(testutil.PDF(), []byte("unique-"+testutil.Token())...)
	r := c.upload("/api/v1/ngos/"+ngoID+"/documents", token, map[string]string{"doc_type": "other"}, "x.pdf", data)
	require.Equal(t, 201, r.Code)
	assert.Equal(t, utils.SHA256Hex(data), r.Str("data.sha256"))

	var stored string
	require.NoError(t, testutil.DB(t).Raw("SELECT sha256 FROM ngo_documents WHERE id = ?", r.Str("data.id")).Scan(&stored).Error)
	assert.Equal(t, utils.SHA256Hex(data), stored)
}

// ---------------------------------------------------------------- private documents
func TestDocumentDownloadIsPrivate(t *testing.T) {
	c := newClient(t)
	owner, _, docID := ngoWithDoc(c)
	_, otherNGO, _ := register(c, models.RoleNGOAdmin)
	_, donor, _ := register(c, models.RoleDonor)
	url := "/api/v1/documents/" + docID + "/file"

	r := c.do("GET", url, nil, owner)
	require.Equal(t, 200, r.Code)
	assert.Equal(t, "application/pdf", r.Header.Get("Content-Type"))
	assert.True(t, bytes.Equal(testutil.PDF(), r.Body), "the owner gets the exact bytes back")
	assert.Contains(t, r.Header.Get("Content-Disposition"), "inline")
	assert.Equal(t, "nosniff", r.Header.Get("X-Content-Type-Options"))
	assert.Contains(t, r.Header.Get("Cache-Control"), "no-store")

	assert.Equal(t, 200, c.do("GET", url, nil, adminToken(c)).Code, "admins can review it")
	assert.Equal(t, 403, c.do("GET", url, nil, otherNGO).Code, "another NGO cannot")
	assert.Equal(t, 403, c.do("GET", url, nil, donor).Code)
	assert.Equal(t, 401, c.do("GET", url, nil, "").Code)
}

func TestNGODocumentsAreNeverServedPublically(t *testing.T) {
	c := newClient(t)
	_, _, docID := ngoWithDoc(c)
	var key string
	require.NoError(t, testutil.DB(t).Raw("SELECT file_url FROM ngo_documents WHERE id = ?", docID).Scan(&key).Error)
	require.Contains(t, key, "ngo-documents/")

	for _, p := range []string{"/api/v1/files/" + key, "/api/v1/files/covers/../" + key, "/api/v1/files/../" + key} {
		r := c.do("GET", p, nil, "")
		assert.Equal(t, 404, r.Code, p)
		assert.NotContains(t, string(r.Body), "%PDF")
	}
}

// ---------------------------------------------------------------- cover images and public files
func TestCoverImageUploadAndPublicServing(t *testing.T) {
	c := newClient(t)
	_, owner, _ := register(c, models.RoleNGOAdmin)
	r := c.do("POST", "/api/v1/ngos", map[string]string{"name": "Cover NGO " + testutil.Token(), "registration_no": "REG-" + testutil.Token()}, owner)
	require.Equal(t, 201, r.Code)
	require.Equal(t, 200, c.do("POST", "/api/v1/admin/ngos/"+r.Str("data.id")+"/approve", nil, adminToken(c)).Code)

	cat := c.do("GET", "/api/v1/categories", nil, "").Get("data").([]any)[0].(map[string]any)
	r = c.do("POST", "/api/v1/campaigns", map[string]any{
		"title": "Cover test " + testutil.Token(), "description": "A campaign that has a cover image.", "category_id": cat["id"],
		"target_amount": "5000", "end_date": time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02"),
		"tiers": []map[string]string{{"label": "Small", "amount": "100"}},
	}, owner)
	require.Equal(t, 201, r.Code, string(r.Body))
	id := r.Str("data.id")

	// wrong types and sizes are refused
	assert.Equal(t, 415, c.upload("/api/v1/campaigns/"+id+"/cover", owner, nil, "cover.pdf", testutil.PDF()).Code, "a PDF is not an image")
	assert.Equal(t, 415, c.upload("/api/v1/campaigns/"+id+"/cover", owner, nil, "cover.png", testutil.EXE()).Code)
	assert.Equal(t, 413, c.upload("/api/v1/campaigns/"+id+"/cover", owner, nil, "cover.png", append(testutil.PNG(), make([]byte, 10*1024*1024)...)).Code)
	assert.Equal(t, 422, c.upload("/api/v1/campaigns/"+id+"/cover", owner, nil, "", nil).Code)

	r = c.upload("/api/v1/campaigns/"+id+"/cover", owner, nil, "cover.png", testutil.PNG())
	require.Equal(t, 200, r.Code, string(r.Body))
	url := r.Str("data.cover_url")
	require.Contains(t, url, "/api/v1/files/covers/")

	// anyone can fetch it
	img := c.do("GET", url, nil, "")
	require.Equal(t, 200, img.Code)
	assert.Equal(t, "image/png", img.Header.Get("Content-Type"))
	assert.True(t, bytes.Equal(testutil.PNG(), img.Body))
	assert.Contains(t, img.Header.Get("Cache-Control"), "public")

	// missing and malformed keys
	assert.Equal(t, 404, c.do("GET", "/api/v1/files/covers/missing.png", nil, "").Code)
	assert.Equal(t, 404, c.do("GET", "/api/v1/files/covers/", nil, "").Code)
	assert.Equal(t, 404, c.do("GET", "/api/v1/files/covers/x.html", nil, "").Code, "only image extensions are served")

	// the cover shows up on the detail page
	_ = c.do("POST", "/api/v1/campaigns/"+id+"/publish", nil, owner)
	assert.Equal(t, url, c.do("GET", "/api/v1/campaigns/"+id, nil, "").Str("data.cover_url"))
}

// ---------------------------------------------------------------- campaign rules over HTTP (AC3.9, AC3.11)
func TestCampaignRulesOverHTTP(t *testing.T) {
	c := newClient(t)
	_, owner, _ := register(c, models.RoleNGOAdmin)
	r := c.do("POST", "/api/v1/ngos", map[string]string{"name": "Rules NGO " + testutil.Token(), "registration_no": "REG-" + testutil.Token()}, owner)
	require.Equal(t, 201, r.Code)
	ngoID := r.Str("data.id")
	cat := c.do("GET", "/api/v1/categories", nil, "").Get("data").([]any)[0].(map[string]any)
	body := map[string]any{
		"title": "Rules " + testutil.Token(), "description": "A campaign to check the rules.", "category_id": cat["id"],
		"target_amount": "100000.00", "end_date": time.Now().UTC().AddDate(0, 0, 20).Format("2006-01-02"),
		"tiers": []map[string]string{{"label": "Tier", "amount": "250"}},
	}

	assert.Equal(t, 403, c.do("POST", "/api/v1/campaigns", body, owner).Code, "AC3.9: pending NGO")
	require.Equal(t, 200, c.do("POST", "/api/v1/admin/ngos/"+ngoID+"/approve", nil, adminToken(c)).Code)

	r = c.do("POST", "/api/v1/campaigns", map[string]any{"title": ""}, owner)
	assert.Equal(t, 422, r.Code)
	assert.Subset(t, r.Fields(), []string{"title", "description", "category_id", "target_amount", "end_date"})

	r = c.do("POST", "/api/v1/campaigns", body, owner)
	require.Equal(t, 201, r.Code, string(r.Body))
	id := r.Str("data.id")
	require.Equal(t, 200, c.do("POST", "/api/v1/campaigns/"+id+"/publish", nil, owner).Code)

	// AC3.11
	testutil.DB(t).Exec("UPDATE campaigns SET raised_amount = 70000 WHERE id = ?", id)
	body["target_amount"] = "69999.99"
	r = c.do("PATCH", "/api/v1/campaigns/"+id, body, owner)
	assert.Equal(t, 422, r.Code)
	assert.Equal(t, []string{"target_amount"}, r.Fields())
	body["target_amount"] = "70000"
	assert.Equal(t, 200, c.do("PATCH", "/api/v1/campaigns/"+id, body, owner).Code)

	// progress is computed from what was raised
	r = c.do("GET", "/api/v1/campaigns/"+id, nil, "")
	assert.Equal(t, "70000.00", r.Str("data.raised_amount"))
	assert.EqualValues(t, 100, r.Get("data.progress_percent"))
	assert.EqualValues(t, 20, r.Get("data.days_left"))

	// the NGO's own list shows drafts and active campaigns
	mine := c.do("GET", "/api/v1/me/campaigns", nil, owner)
	require.Equal(t, 200, mine.Code)
	assert.GreaterOrEqual(t, mine.Len("data"), 1)
	assert.EqualValues(t, 1, mine.Get("meta.total"))
}

func TestCampaignListValidationOverHTTP(t *testing.T) {
	c := newClient(t)
	for _, q := range []string{"status=draft", "sort=random", "min_target=abc", "max_target=-1"} {
		r := c.do("GET", "/api/v1/campaigns?"+q, nil, "")
		assert.Equal(t, 422, r.Code, q)
	}
	r := c.do("GET", "/api/v1/campaigns?limit=1000&page=-3", nil, "")
	require.Equal(t, 200, r.Code)
	assert.EqualValues(t, 50, r.Get("meta.limit"), "limit is capped at 50 (NFR-P4)")
	assert.EqualValues(t, 1, r.Get("meta.page"))
}

func TestNGOPublicProfileHidesPrivateData(t *testing.T) {
	c := newClient(t)
	_, owner, _ := register(c, models.RoleNGOAdmin)
	r := c.do("POST", "/api/v1/ngos", map[string]string{"name": "Public NGO " + testutil.Token(), "registration_no": "REG-SECRET-" + testutil.Token()}, owner)
	require.Equal(t, 201, r.Code)
	id := r.Str("data.id")

	assert.Equal(t, 404, c.do("GET", "/api/v1/ngos/"+id, nil, "").Code, "pending NGOs are not public")
	assert.Equal(t, 200, c.do("GET", "/api/v1/ngos/"+id, nil, owner).Code)

	require.Equal(t, 200, c.do("POST", "/api/v1/admin/ngos/"+id+"/approve", nil, adminToken(c)).Code)
	pub := c.do("GET", "/api/v1/ngos/"+id, nil, "")
	require.Equal(t, 200, pub.Code)
	assert.Equal(t, true, pub.Get("data.verified"))
	assert.NotContains(t, string(pub.Body), "REG-SECRET", "registration number is private")
	assert.NotContains(t, string(pub.Body), "documents")
	assert.Contains(t, c.do("GET", "/api/v1/ngos/"+id, nil, owner).Str("data.registration_no"), "REG-SECRET")
}

func TestNGOReviewOverHTTP(t *testing.T) { // AC3.6, AC3.7
	c := newClient(t)
	_, owner, _ := register(c, models.RoleNGOAdmin)
	r := c.do("POST", "/api/v1/ngos", map[string]string{"name": "Review NGO " + testutil.Token(), "registration_no": "REG-" + testutil.Token()}, owner)
	require.Equal(t, 201, r.Code)
	id := r.Str("data.id")
	admin := adminToken(c)

	assert.Equal(t, 403, c.do("POST", "/api/v1/admin/ngos/"+id+"/approve", nil, owner).Code, "only platform admins review")

	for _, body := range []any{nil, map[string]string{"reason": ""}, map[string]string{"reason": "  "}, `{}`} {
		r = c.do("POST", "/api/v1/admin/ngos/"+id+"/reject", body, admin)
		assert.Equal(t, 422, r.Code, "AC3.7: rejection without a reason")
		assert.Equal(t, []string{"reason"}, r.Fields())
	}
	r = c.do("POST", "/api/v1/admin/ngos/"+id+"/reject", map[string]string{"reason": "Registration number does not match the certificate"}, admin)
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.Equal(t, "rejected", r.Str("data.status"))

	// the owner sees why, and can fix and resubmit
	mine := c.do("GET", "/api/v1/me/ngo", nil, owner)
	assert.Equal(t, "Registration number does not match the certificate", mine.Str("data.review_note"))
	r = c.do("PATCH", "/api/v1/ngos/"+id, map[string]string{"name": "Review NGO fixed " + testutil.Token(), "registration_no": "REG-" + testutil.Token()}, owner)
	require.Equal(t, 200, r.Code, string(r.Body))
	assert.Equal(t, "pending", r.Str("data.status"))

	var n int
	require.NoError(t, testutil.DB(t).Raw("SELECT count(*) FROM audit_logs WHERE entity_id = ? AND action IN ('ngo.reject','ngo.resubmit')", id).Scan(&n).Error)
	assert.Equal(t, 2, n, "AC3.7: audit rows exist")

}

func TestAdminCategoryCreation(t *testing.T) {
	c := newClient(t)
	admin := adminToken(c)
	name := "Sanitation " + testutil.Token()
	r := c.do("POST", "/api/v1/admin/categories", map[string]string{"name": name}, admin)
	require.Equal(t, 201, r.Code, string(r.Body))
	assert.Equal(t, utils.Slugify(name), r.Str("data.slug"))
	assert.Equal(t, 409, c.do("POST", "/api/v1/admin/categories", map[string]string{"name": name}, admin).Code)
	assert.Equal(t, 422, c.do("POST", "/api/v1/admin/categories", map[string]string{"name": ""}, admin).Code)
}
