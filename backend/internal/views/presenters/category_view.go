package presenters

import "github.com/trust-ngo/backend/internal/models"

// CategoryView is the public JSON shape of a category.
type CategoryView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// CategoryViews converts models to views. It never returns nil so JSON is [] not null.
func CategoryViews(cats []models.Category) []CategoryView {
	out := make([]CategoryView, 0, len(cats))
	for _, c := range cats {
		out = append(out, CategoryView{ID: c.ID.String(), Name: c.Name, Slug: c.Slug})
	}
	return out
}
