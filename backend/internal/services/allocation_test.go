package services

import (
	"math/rand"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
)

func ms(budgets ...string) []models.Milestone {
	out := make([]models.Milestone, len(budgets))
	for i, b := range budgets {
		out[i] = models.Milestone{ID: uuid.New(), Seq: i + 1, Budget: decimal.RequireFromString(b)}
	}
	return out
}

func sumParts(parts []AllocationPart) decimal.Decimal {
	s := decimal.Zero
	for _, p := range parts {
		s = s.Add(p.Amount)
	}
	return s
}

func TestSplit_NoMilestonesGoesToPool(t *testing.T) {
	parts := SplitDonation(decimal.RequireFromString("500"), nil)
	require.Len(t, parts, 1)
	assert.Nil(t, parts[0].MilestoneID)
	assert.True(t, parts[0].Amount.Equal(decimal.RequireFromString("500")))
}

func TestSplit_ProportionalToBudgets(t *testing.T) {
	open := ms("60000", "40000")
	parts := SplitDonation(decimal.RequireFromString("1000"), open)
	require.Len(t, parts, 2)
	assert.True(t, parts[0].Amount.Equal(decimal.RequireFromString("600")))
	assert.True(t, parts[1].Amount.Equal(decimal.RequireFromString("400")))
	assert.Equal(t, open[0].ID, *parts[0].MilestoneID)
}

func TestSplit_ThirdsKeepEveryPaisa(t *testing.T) {
	parts := SplitDonation(decimal.RequireFromString("100.00"), ms("1000", "1000", "1000"))
	require.Len(t, parts, 3)
	assert.True(t, sumParts(parts).Equal(decimal.RequireFromString("100.00")), "sum %s", sumParts(parts))
	got := []string{parts[0].Amount.StringFixed(2), parts[1].Amount.StringFixed(2), parts[2].Amount.StringFixed(2)}
	assert.ElementsMatch(t, []string{"33.34", "33.33", "33.33"}, got)
	assert.Equal(t, "33.34", got[0], "the leftover paisa goes to the earliest milestone on a tie")
}

func TestSplit_TinyAmountDropsZeroParts(t *testing.T) {
	parts := SplitDonation(decimal.RequireFromString("0.01"), ms("1000", "1000", "1000"))
	require.Len(t, parts, 1)
	assert.True(t, parts[0].Amount.Equal(decimal.RequireFromString("0.01")))
}

func TestSplit_SmallBudgetStillGetsItsShare(t *testing.T) {
	parts := SplitDonation(decimal.RequireFromString("1000"), ms("1", "99999"))
	require.Len(t, parts, 2)
	assert.True(t, sumParts(parts).Equal(decimal.RequireFromString("1000")))
}

func TestSplit_IgnoresZeroBudgets(t *testing.T) {
	open := ms("0", "500")
	parts := SplitDonation(decimal.RequireFromString("10"), open)
	require.Len(t, parts, 1)
	assert.Equal(t, open[1].ID, *parts[0].MilestoneID)
}

func TestSplit_SumAlwaysExact_Randomised(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 2000; i++ {
		n := 1 + rng.Intn(8)
		budgets := make([]string, n)
		for j := range budgets {
			budgets[j] = decimal.NewFromInt(int64(1 + rng.Intn(500000))).Div(decimal.NewFromInt(100)).StringFixed(2)
		}
		amount := decimal.NewFromInt(int64(1 + rng.Intn(100000000))).Div(decimal.NewFromInt(100))
		parts := SplitDonation(amount, ms(budgets...))
		require.True(t, sumParts(parts).Equal(amount), "amount %s budgets %v parts sum %s", amount, budgets, sumParts(parts))
		for _, p := range parts {
			require.True(t, p.Amount.IsPositive())
			require.True(t, p.Amount.Equal(p.Amount.Round(2)), "two decimals")
		}
	}
}
