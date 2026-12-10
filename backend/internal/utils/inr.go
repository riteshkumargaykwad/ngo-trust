package utils

import (
	"strings"

	"github.com/shopspring/decimal"
)

// IndianGrouping formats a non-negative amount with Indian digit grouping and 2 decimals,
// e.g. 125000 -> "1,25,000.00" (last three digits, then groups of two).
func IndianGrouping(d decimal.Decimal) string {
	s := d.StringFixed(2)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, frac, _ := strings.Cut(s, ".")
	if len(whole) > 3 {
		head, tail := whole[:len(whole)-3], whole[len(whole)-3:]
		var parts []string
		for len(head) > 2 {
			parts = append([]string{head[len(head)-2:]}, parts...)
			head = head[:len(head)-2]
		}
		if head != "" {
			parts = append([]string{head}, parts...)
		}
		whole = strings.Join(parts, ",") + "," + tail
	}
	out := whole + "." + frac
	if neg {
		out = "-" + out
	}
	return out
}

// FormatINR renders an amount for people: "₹1,25,000.00".
func FormatINR(d decimal.Decimal) string { return "₹" + IndianGrouping(d) }
