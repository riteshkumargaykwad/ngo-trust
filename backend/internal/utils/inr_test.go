package utils

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestIndianGrouping(t *testing.T) {
	cases := map[string]string{
		"0": "0.00", "5": "5.00", "999": "999.00", "1000": "1,000.00", "99999.5": "99,999.50",
		"100000": "1,00,000.00", "125000": "1,25,000.00", "1000000": "10,00,000.00", "12345678.9": "1,23,45,678.90",
		"-125000": "-1,25,000.00",
	}
	for in, want := range cases {
		assert.Equal(t, want, IndianGrouping(decimal.RequireFromString(in)), in)
	}
	assert.Equal(t, "₹1,25,000.00", FormatINR(decimal.RequireFromString("125000")))
}
