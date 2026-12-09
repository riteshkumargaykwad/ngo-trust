package utils

import "strconv"

const (
	DefaultPage  = 1
	DefaultLimit = 20
	MaxLimit     = 50 // NFR-P4
)

// Page is a parsed and clamped page request.
type Page struct {
	Page  int
	Limit int
}

// ParsePage turns raw ?page= and ?limit= values into a safe Page.
// Invalid or missing values fall back to defaults; limit is capped at MaxLimit.
func ParsePage(pageStr, limitStr string) Page {
	p := Page{Page: DefaultPage, Limit: DefaultLimit}
	if n, err := strconv.Atoi(pageStr); err == nil && n >= 1 {
		p.Page = n
	}
	if n, err := strconv.Atoi(limitStr); err == nil && n >= 1 {
		p.Limit = n
	}
	if p.Limit > MaxLimit {
		p.Limit = MaxLimit
	}
	return p
}

// Offset is the number of rows to skip for this page.
func (p Page) Offset() int { return (p.Page - 1) * p.Limit }
