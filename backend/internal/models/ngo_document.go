package models

// NGODocumentTypes lists the accepted values for NGODocument.DocType.
var NGODocumentTypes = []string{"registration_certificate", "pan_card", "80g_certificate", "address_proof", "other"}

// IsValidNGODocumentType reports whether t is an accepted document type.
func IsValidNGODocumentType(t string) bool {
	for _, v := range NGODocumentTypes {
		if v == t {
			return true
		}
	}
	return false
}
