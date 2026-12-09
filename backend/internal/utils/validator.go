package utils

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

// NormalizeEmail trims and lowercases an address and checks its shape.
func NormalizeEmail(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || len(s) > 254 {
		return s, false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || addr.Name != "" {
		return s, false
	}
	at := strings.LastIndex(s, "@")
	if at < 1 || !strings.Contains(s[at+1:], ".") {
		return s, false
	}
	return s, true
}

// PasswordProblems returns what is wrong with a password (FR-1.1): at least 8 characters,
// one uppercase letter, one digit, and at most 72 bytes (bcrypt limit).
func PasswordProblems(pw string) []string {
	var out []string
	if utf8.RuneCountInString(pw) < 8 {
		out = append(out, "must be at least 8 characters")
	}
	if len(pw) > MaxPasswordBytes {
		out = append(out, "must be at most 72 characters")
	}
	hasUpper, hasDigit := false, false
	for _, r := range pw {
		if unicode.IsUpper(r) {
			hasUpper = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasUpper {
		out = append(out, "must include an uppercase letter")
	}
	if !hasDigit {
		out = append(out, "must include a digit")
	}
	return out
}

// Collector gathers field errors while validating a request.
type Collector struct{ errs []FieldError }

// Add records an error for a field.
func (c *Collector) Add(field, msg string) {
	c.errs = append(c.errs, FieldError{Field: field, Message: msg})
}

// Required records an error when the trimmed value is empty.
func (c *Collector) Required(field, value string) bool {
	if strings.TrimSpace(value) == "" {
		c.Add(field, "is required")
		return false
	}
	return true
}

// MaxLen records an error when the value is longer than max characters.
func (c *Collector) MaxLen(field, value string, max int) {
	if utf8.RuneCountInString(value) > max {
		c.Add(field, "must be at most "+itoa(max)+" characters")
	}
}

// Err returns a validation AppError, or nil when nothing was recorded.
func (c *Collector) Err() error {
	if len(c.errs) == 0 {
		return nil
	}
	return Validation(c.errs...)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
