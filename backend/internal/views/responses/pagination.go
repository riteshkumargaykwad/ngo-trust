package responses

// Meta is pagination information attached to list responses.
type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	Unread     *int  `json:"unread,omitempty"` // only for notification lists
}

// NewMeta builds pagination metadata. total_pages is 0 for an empty result, otherwise it
// is the number of pages needed to show all rows.
func NewMeta(page, limit int, total int64) *Meta {
	pages := 0
	if limit > 0 && total > 0 {
		pages = int((total + int64(limit) - 1) / int64(limit))
	}
	return &Meta{Page: page, Limit: limit, Total: total, TotalPages: pages}
}
