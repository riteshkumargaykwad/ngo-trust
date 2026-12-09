package requests

import "github.com/trust-ngo/backend/internal/services"

// NGORequest is the body of POST /ngos and PATCH /ngos/{id} (FR-2.1, FR-2.7).
type NGORequest struct {
	Name           string `json:"name"`
	RegistrationNo string `json:"registration_no"`
	Tax80gNo       string `json:"tax_80g_no"`
	Description    string `json:"description"`
	Address        string `json:"address"`
	City           string `json:"city"`
	State          string `json:"state"`
	Website        string `json:"website"`
}

// ToInput converts it to the service input (the service validates the fields).
func (r NGORequest) ToInput() services.NGOInput {
	return services.NGOInput{Name: r.Name, RegistrationNo: r.RegistrationNo, Tax80gNo: r.Tax80gNo,
		Description: r.Description, Address: r.Address, City: r.City, State: r.State, Website: r.Website}
}
