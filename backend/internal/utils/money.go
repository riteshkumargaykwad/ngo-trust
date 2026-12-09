package utils

import (
	"errors"
	"regexp"

	"github.com/shopspring/decimal"
)

var moneyPattern = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,2})?$`)

// ErrInvalidMoney is returned when a money string is malformed.
var ErrInvalidMoney = errors.New("invalid money amount")

// ParseMoney parses an API money string such as "1250.00" or "500". Up to 12 integer digits
// and 2 decimals (NUMERIC(14,2)). Floats, signs, separators and exponents are rejected.
func ParseMoney(s string) (decimal.Decimal, error) {
	if !moneyPattern.MatchString(s) {
		return decimal.Zero, ErrInvalidMoney
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, ErrInvalidMoney
	}
	return d, nil
}

// FormatMoney renders a decimal as the API string with exactly 2 decimals.
func FormatMoney(d decimal.Decimal) string { return d.StringFixed(2) }
