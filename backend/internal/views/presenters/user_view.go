package presenters

import (
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/services"
)

// UserView is the public JSON shape of a user. It never contains the password hash.
type UserView struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Email string  `json:"email"`
	Phone *string `json:"phone"`
	Role  string  `json:"role"`
}

func User(u *models.User) UserView {
	return UserView{ID: u.ID.String(), Name: u.Name, Email: u.Email, Phone: u.Phone, Role: u.Role}
}

// AuthView is returned by register, login and refresh.
type AuthView struct {
	User         UserView `json:"user"`
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	ExpiresIn    int      `json:"expires_in"`
}

func Auth(r *services.AuthResult) AuthView {
	return AuthView{User: User(r.User), AccessToken: r.AccessToken, RefreshToken: r.RefreshToken, ExpiresIn: r.ExpiresIn}
}
