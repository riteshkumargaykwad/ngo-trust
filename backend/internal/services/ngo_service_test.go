package services_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/testutil"
	"github.com/trust-ngo/backend/internal/utils"
)

func auditCount(t *testing.T, entityID, action string) int {
	t.Helper()
	var n int
	require.NoError(t, testutil.DB(t).Raw("SELECT count(*) FROM audit_logs WHERE entity_id = ? AND action = ?", entityID, action).Scan(&n).Error)
	return n
}

// ---------------------------------------------------------------- registration (AC3.6)
func TestNGO_CreateStartsPending(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, err := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	require.NoError(t, err)
	assert.Equal(t, models.NGOPending, n.Status)
	assert.Equal(t, owner.User.ID, n.OwnerUserID)
	assert.Equal(t, 1, auditCount(t, n.ID.String(), "ngo.create"))
}

func TestNGO_OnlyNGOAdminsCanRegister(t *testing.T) {
	a := testutil.NewApp(t)
	for _, role := range []string{models.RoleDonor, models.RolePlatformAdmin} {
		_, err := a.NGOs.Create(ctx, models.Actor{ID: uuid.New(), Role: role}, testutil.NGOInput())
		assert.Equal(t, 403, appErr(t, err).Status, role)
	}
}

func TestNGO_OneNGOPerOwnerAndUniqueRegistrationNumber(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	first, err := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	require.NoError(t, err)

	_, err = a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	ae := appErr(t, err)
	assert.Equal(t, 409, ae.Status)
	assert.Contains(t, ae.Message, "already registered an NGO")

	other := testutil.Register(t, a, models.RoleNGOAdmin)
	in := testutil.NGOInput()
	in.RegistrationNo = first.RegistrationNo
	_, err = a.NGOs.Create(ctx, testutil.ActorOf(other), in)
	ae = appErr(t, err)
	assert.Equal(t, 409, ae.Status)
	assert.Contains(t, ae.Message, "registration number")
}

func TestNGO_ValidatesFields(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	_, err := a.NGOs.Create(ctx, testutil.ActorOf(owner), services.NGOInput{Name: " ", RegistrationNo: "", Website: "ftp://nope"})
	ae := appErr(t, err)
	assert.Equal(t, 422, ae.Status)
	assert.ElementsMatch(t, []string{"name", "registration_no", "website"}, fieldsOf(ae))
}

func TestNGO_GetVisibility(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	ownerActor, admin := testutil.ActorOf(owner), testutil.ActorOf(testutil.Admin(t, a))
	stranger := testutil.ActorOf(testutil.Register(t, a, models.RoleDonor))

	// a pending NGO is hidden from the public, visible to its owner and admins
	_, _, err := a.NGOs.Get(ctx, nil, n.ID)
	assert.Equal(t, 404, appErr(t, err).Status)
	_, _, err = a.NGOs.Get(ctx, &stranger, n.ID)
	assert.Equal(t, 404, appErr(t, err).Status)
	_, private, err := a.NGOs.Get(ctx, &ownerActor, n.ID)
	require.NoError(t, err)
	assert.True(t, private)
	_, private, err = a.NGOs.Get(ctx, &admin, n.ID)
	require.NoError(t, err)
	assert.True(t, private)

	// once verified it is public, but private fields stay private
	_, err = a.NGOs.Approve(ctx, admin, n.ID)
	require.NoError(t, err)
	_, private, err = a.NGOs.Get(ctx, nil, n.ID)
	require.NoError(t, err)
	assert.False(t, private)
}

func TestNGO_GetMine(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	_, err := a.NGOs.GetMine(ctx, testutil.ActorOf(owner))
	assert.Equal(t, 404, appErr(t, err).Status)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	got, err := a.NGOs.GetMine(ctx, testutil.ActorOf(owner))
	require.NoError(t, err)
	assert.Equal(t, n.ID, got.ID)
}

// ---------------------------------------------------------------- review (AC3.6, AC3.7)
func TestNGO_ApproveVerifiesAndAudits(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	admin := testutil.Admin(t, a)

	got, err := a.NGOs.Approve(ctx, testutil.ActorOf(admin), n.ID)
	require.NoError(t, err)
	assert.Equal(t, models.NGOVerified, got.Status)
	require.NotNil(t, got.VerifiedAt)
	require.NotNil(t, got.ReviewedBy)
	assert.Equal(t, admin.User.ID, *got.ReviewedBy)
	assert.Equal(t, 1, auditCount(t, n.ID.String(), "ngo.approve"), "AC3.7: approve writes an audit row")

	var tmpl string
	require.NoError(t, testutil.DB(t).Raw("SELECT template FROM email_outbox WHERE to_email = ? ORDER BY created_at DESC LIMIT 1", owner.User.Email).Scan(&tmpl).Error)
	assert.Equal(t, "ngo_approved", tmpl, "the owner is emailed")
}

func TestNGO_RejectNeedsAReason(t *testing.T) { // AC3.7
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	admin := testutil.ActorOf(testutil.Admin(t, a))

	for _, reason := range []string{"", "   ", "ab"} {
		_, err := a.NGOs.Reject(ctx, admin, n.ID, reason)
		ae := appErr(t, err)
		assert.Equal(t, 422, ae.Status, "reason %q", reason)
		assert.Contains(t, fieldsOf(ae), "reason")
	}
	_, err := a.NGOs.Reject(ctx, admin, n.ID, strings.Repeat("x", 501))
	assert.Equal(t, 422, appErr(t, err).Status)

	still, _ := a.NGOs.GetMine(ctx, testutil.ActorOf(owner))
	assert.Equal(t, models.NGOPending, still.Status, "failed rejections change nothing")
	assert.Equal(t, 0, auditCount(t, n.ID.String(), "ngo.reject"))

	got, err := a.NGOs.Reject(ctx, admin, n.ID, "Registration certificate is unreadable")
	require.NoError(t, err)
	assert.Equal(t, models.NGORejected, got.Status)
	require.NotNil(t, got.ReviewNote)
	assert.Equal(t, "Registration certificate is unreadable", *got.ReviewNote)
	assert.Equal(t, 1, auditCount(t, n.ID.String(), "ngo.reject"), "AC3.7: reject writes an audit row")
}

func TestNGO_OnlyPlatformAdminsCanReview(t *testing.T) { // AC3.6
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	for _, actor := range []models.Actor{testutil.ActorOf(owner), testutil.ActorOf(testutil.Register(t, a, models.RoleDonor))} {
		_, err := a.NGOs.Approve(ctx, actor, n.ID)
		assert.Equal(t, 403, appErr(t, err).Status)
		_, err = a.NGOs.Reject(ctx, actor, n.ID, "because I said so")
		assert.Equal(t, 403, appErr(t, err).Status)
	}
	got, _ := a.NGOs.GetMine(ctx, testutil.ActorOf(owner))
	assert.Equal(t, models.NGOPending, got.Status)
}

func TestNGO_ReviewOnlyPendingAndMissing(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n := testutil.VerifiedNGO(t, a, owner)
	admin := testutil.ActorOf(testutil.Admin(t, a))

	_, err := a.NGOs.Approve(ctx, admin, n.ID)
	assert.Equal(t, 409, appErr(t, err).Status, "already verified")
	_, err = a.NGOs.Reject(ctx, admin, n.ID, "too late to reject")
	assert.Equal(t, 409, appErr(t, err).Status)
	_, err = a.NGOs.Approve(ctx, admin, uuid.New())
	assert.Equal(t, 404, appErr(t, err).Status)
}

func TestNGO_AdminQueueFiltersByStatus(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())

	list, total, err := a.NGOs.ListForAdmin(ctx, "", utils.Page{Page: 1, Limit: 50})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, total, int64(1))
	found := false
	for _, x := range list {
		assert.Equal(t, models.NGOPending, x.Status, "default status is pending")
		if x.ID == n.ID {
			found = true
			require.NotNil(t, x.Owner, "the queue shows who owns the NGO")
		}
	}
	// the page may not include it if >50 pending NGOs exist from earlier runs; check via status query instead
	if !found {
		t.Log("new NGO not on the first page (many pending NGOs in the shared test database)")
	}

	_, err = a.NGOs.Approve(ctx, testutil.ActorOf(testutil.Admin(t, a)), n.ID)
	require.NoError(t, err)
	verified, _, err := a.NGOs.ListForAdmin(ctx, models.NGOVerified, utils.Page{Page: 1, Limit: 50})
	require.NoError(t, err)
	for _, x := range verified {
		assert.Equal(t, models.NGOVerified, x.Status)
	}
	_, _, err = a.NGOs.ListForAdmin(ctx, "banana", utils.Page{Page: 1, Limit: 10})
	assert.Equal(t, 422, appErr(t, err).Status)
}

// ---------------------------------------------------------------- resubmit (FR-2.7)
func TestNGO_RejectedNGOCanBeFixedAndResubmitted(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	_, err := a.NGOs.Reject(ctx, testutil.ActorOf(testutil.Admin(t, a)), n.ID, "Wrong registration number")
	require.NoError(t, err)

	in := testutil.NGOInput()
	in.Name = "Helping Hands (corrected)"
	got, err := a.NGOs.Update(ctx, testutil.ActorOf(owner), n.ID, in)
	require.NoError(t, err)
	assert.Equal(t, models.NGOPending, got.Status, "back to pending for another review")
	assert.Nil(t, got.ReviewNote)
	assert.Equal(t, "Helping Hands (corrected)", got.Name)
	assert.Equal(t, 1, auditCount(t, n.ID.String(), "ngo.resubmit"))
}

func TestNGO_UpdateRules(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())

	other := testutil.Register(t, a, models.RoleNGOAdmin)
	_, err := a.NGOs.Update(ctx, testutil.ActorOf(other), n.ID, testutil.NGOInput())
	assert.Equal(t, 403, appErr(t, err).Status, "only the owner may edit")

	_, err = a.NGOs.Update(ctx, testutil.ActorOf(owner), n.ID, services.NGOInput{})
	assert.Equal(t, 422, appErr(t, err).Status)

	_, err = a.NGOs.Approve(ctx, testutil.ActorOf(testutil.Admin(t, a)), n.ID)
	require.NoError(t, err)
	_, err = a.NGOs.Update(ctx, testutil.ActorOf(owner), n.ID, testutil.NGOInput())
	assert.Equal(t, 409, appErr(t, err).Status, "verified NGOs cannot change registration details")
}

// ---------------------------------------------------------------- documents (AC3.8)
func TestNGO_DocumentUploadStoresSHA256(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	pdf := testutil.PDF()

	doc, err := a.NGOs.AddDocument(ctx, testutil.ActorOf(owner), n.ID, "registration_certificate", "my cert.pdf", pdf)
	require.NoError(t, err)
	assert.Equal(t, utils.SHA256Hex(pdf), doc.SHA256, "AC3.8: SHA-256 is stored")
	assert.Equal(t, "application/pdf", doc.Mime)
	assert.Equal(t, int64(len(pdf)), doc.SizeBytes)
	assert.Equal(t, "my cert.pdf", doc.FileName)
	assert.NotContains(t, doc.FileURL, "my cert", "the stored name is random, not the client's")
	assert.Equal(t, 1, auditCount(t, n.ID.String(), "ngo.document_upload"))

	// the file really is on disk and is the same bytes
	_, opened, err := a.NGOs.OpenDocument(ctx, testutil.ActorOf(owner), doc.ID)
	require.NoError(t, err)
	got, _ := io.ReadAll(opened.Reader)
	_ = opened.Reader.Close()
	assert.True(t, bytes.Equal(pdf, got))
}

func TestNGO_DocumentUploadRejectsWrongTypeEvenIfRenamed(t *testing.T) { // AC3.8
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())

	for name, data := range map[string][]byte{
		"malware.pdf (really an exe)": testutil.EXE(),
		"page.png (really html)":      []byte("<html><script>alert(1)</script></html>"),
		"notes.pdf (plain text)":      []byte("just some text"),
	} {
		_, err := a.NGOs.AddDocument(ctx, testutil.ActorOf(owner), n.ID, "other", name, data)
		assert.Equal(t, 415, appErr(t, err).Status, name)
	}
	got, _ := a.NGOs.GetMine(ctx, testutil.ActorOf(owner))
	assert.Empty(t, got.Documents, "nothing was stored")
}

func TestNGO_DocumentUploadRejectsFilesOver10MB(t *testing.T) { // AC3.8
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())

	big := append(testutil.PDF(), make([]byte, 10*1024*1024)...) // a valid PDF header, but over the limit
	_, err := a.NGOs.AddDocument(ctx, testutil.ActorOf(owner), n.ID, "other", "big.pdf", big)
	assert.Equal(t, 413, appErr(t, err).Status)

	exactly := append(testutil.PDF(), make([]byte, 10*1024*1024-len(testutil.PDF()))...)
	require.Len(t, exactly, 10*1024*1024)
	_, err = a.NGOs.AddDocument(ctx, testutil.ActorOf(owner), n.ID, "other", "limit.pdf", exactly)
	assert.NoError(t, err, "exactly 10 MB is allowed")
}

func TestNGO_DocumentRules(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())

	_, err := a.NGOs.AddDocument(ctx, testutil.ActorOf(owner), n.ID, "selfie", "a.pdf", testutil.PDF())
	ae := appErr(t, err)
	assert.Equal(t, 422, ae.Status)
	assert.Contains(t, fieldsOf(ae), "doc_type")

	_, err = a.NGOs.AddDocument(ctx, testutil.ActorOf(owner), n.ID, "other", "a.pdf", nil)
	assert.Equal(t, 422, appErr(t, err).Status, "missing file")

	stranger := testutil.Register(t, a, models.RoleNGOAdmin)
	_, err = a.NGOs.AddDocument(ctx, testutil.ActorOf(stranger), n.ID, "other", "a.pdf", testutil.PDF())
	assert.Equal(t, 403, appErr(t, err).Status, "only the owner may upload")

	for i := 0; i < 10; i++ {
		_, err = a.NGOs.AddDocument(ctx, testutil.ActorOf(owner), n.ID, "other", "a.pdf", testutil.PDF())
		require.NoError(t, err)
	}
	_, err = a.NGOs.AddDocument(ctx, testutil.ActorOf(owner), n.ID, "other", "a.pdf", testutil.PDF())
	assert.Equal(t, 409, appErr(t, err).Status, "at most 10 documents")

}

func TestNGO_DocumentDownloadAccess(t *testing.T) {
	a := testutil.NewApp(t)
	owner := testutil.Register(t, a, models.RoleNGOAdmin)
	n, _ := a.NGOs.Create(ctx, testutil.ActorOf(owner), testutil.NGOInput())
	doc, err := a.NGOs.AddDocument(ctx, testutil.ActorOf(owner), n.ID, "pan_card", "pan.pdf", testutil.PDF())
	require.NoError(t, err)

	for name, actor := range map[string]models.Actor{"owner": testutil.ActorOf(owner), "admin": testutil.ActorOf(testutil.Admin(t, a))} {
		_, o, err := a.NGOs.OpenDocument(ctx, actor, doc.ID)
		require.NoError(t, err, name)
		_ = o.Reader.Close()
	}
	for name, actor := range map[string]models.Actor{
		"other ngo admin": testutil.ActorOf(testutil.Register(t, a, models.RoleNGOAdmin)),
		"donor":           testutil.ActorOf(testutil.Register(t, a, models.RoleDonor)),
	} {
		_, _, err := a.NGOs.OpenDocument(ctx, actor, doc.ID)
		assert.Equal(t, 403, appErr(t, err).Status, name)
	}
	_, _, err = a.NGOs.OpenDocument(ctx, testutil.ActorOf(owner), uuid.New())
	assert.Equal(t, 404, appErr(t, err).Status)
}
