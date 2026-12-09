package requests

import "github.com/trust-ngo/backend/internal/services"

// UpdateProfileRequest is the body of PATCH /me (FR-1.7).
type UpdateProfileRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// ToInput converts it to the service input (the service validates the fields).
func (r UpdateProfileRequest) ToInput() services.ProfileInput {
	return services.ProfileInput{Name: r.Name, Phone: r.Phone}
}
