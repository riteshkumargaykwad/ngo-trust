package utils

import (
	"strings"
	"unicode"
)

// Slugify lowercases text and joins its letters and digits with single hyphens: "Eye-care & Vision" -> "eye-care-vision".
func Slugify(s string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r < unicode.MaxASCII) && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
