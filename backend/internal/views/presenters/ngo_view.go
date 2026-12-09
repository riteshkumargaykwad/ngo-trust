package presenters

import (
	"time"

	"github.com/trust-ngo/backend/internal/models"
)

// DocumentView describes an NGO document. The storage key is never exposed; files are
// downloaded through an authenticated endpoint.
type DocumentView struct {
	ID          string    `json:"id"`
	DocType     string    `json:"doc_type"`
	FileName    string    `json:"file_name"`
	Mime        string    `json:"mime"`
	SizeBytes   int64     `json:"size_bytes"`
	SHA256      string    `json:"sha256"`
	UploadedAt  time.Time `json:"uploaded_at"`
	DownloadURL string    `json:"download_url"`
}

// OwnerView is the NGO owner's contact, shown to admins in the review queue.
type OwnerView struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// NGOView is the JSON shape of an NGO. Private fields are only filled for the owner and admins.
type NGOView struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Description    *string        `json:"description"`
	City           *string        `json:"city"`
	State          *string        `json:"state"`
	Website        *string        `json:"website"`
	Status         string         `json:"status"`
	Verified       bool           `json:"verified"`
	VerifiedAt     *time.Time     `json:"verified_at"`
	RegistrationNo *string        `json:"registration_no,omitempty"`
	Tax80gNo       *string        `json:"tax_80g_no,omitempty"`
	Address        *string        `json:"address,omitempty"`
	ReviewNote     *string        `json:"review_note,omitempty"`
	CreatedAt      *time.Time     `json:"created_at,omitempty"`
	Documents      []DocumentView `json:"documents,omitempty"`
	Owner          *OwnerView     `json:"owner,omitempty"`
}

// NGO builds the view. Set private for the owner and admins.
func NGO(n *models.NGO, private bool) NGOView {
	v := NGOView{ID: n.ID.String(), Name: n.Name, Description: n.Description, City: n.City, State: n.State,
		Website: n.Website, Status: n.Status, Verified: n.Status == models.NGOVerified, VerifiedAt: n.VerifiedAt}
	if !private {
		return v
	}
	v.RegistrationNo, v.Tax80gNo, v.Address, v.ReviewNote = &n.RegistrationNo, n.Tax80gNo, n.Address, n.ReviewNote
	created := n.CreatedAt
	v.CreatedAt = &created
	for i := range n.Documents {
		v.Documents = append(v.Documents, Document(&n.Documents[i]))
	}
	if n.Owner != nil {
		v.Owner = &OwnerView{Name: n.Owner.Name, Email: n.Owner.Email}
	}
	return v
}

func Document(d *models.NGODocument) DocumentView {
	return DocumentView{ID: d.ID.String(), DocType: d.DocType, FileName: d.FileName, Mime: d.Mime,
		SizeBytes: d.SizeBytes, SHA256: d.SHA256, UploadedAt: d.UploadedAt,
		DownloadURL: "/api/v1/documents/" + d.ID.String() + "/file"}
}

// NGOs builds a list of private views (admin review queue).
func NGOs(list []models.NGO) []NGOView {
	out := make([]NGOView, 0, len(list))
	for i := range list {
		out = append(out, NGO(&list[i], true))
	}
	return out
}
