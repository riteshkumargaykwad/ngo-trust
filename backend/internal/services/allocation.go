package services

import (
	"math/big"
	"sort"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/trust-ngo/backend/internal/models"
)

// AllocationPart is one share of a donation.
type AllocationPart struct {
	MilestoneID *uuid.UUID // nil = general campaign pool
	Amount      decimal.Decimal
}

// SplitDonation divides amount over the open milestones in proportion to their budgets
// (FR-4.5). It works in whole paise with the largest-remainder method, so the parts always
// add up to exactly amount, never a paisa more or less. With no milestone to receive money the
// whole amount is one pool part. Parts of 0.00 are dropped.
func SplitDonation(amount decimal.Decimal, open []models.Milestone) []AllocationPart {
	total := amount.Shift(2).BigInt() // paise; amount has at most 2 decimals
	var weights []*big.Int
	var ms []models.Milestone
	sum := new(big.Int)
	for _, m := range open {
		w := m.Budget.Shift(2).BigInt()
		if w.Sign() > 0 {
			weights = append(weights, w)
			ms = append(ms, m)
			sum.Add(sum, w)
		}
	}
	if len(ms) == 0 || sum.Sign() == 0 {
		return []AllocationPart{{Amount: amount}}
	}

	type share struct {
		idx   int
		floor *big.Int
		rem   *big.Int
	}
	shares := make([]share, len(ms))
	assigned := new(big.Int)
	for i, w := range weights {
		num := new(big.Int).Mul(total, w)
		q, r := new(big.Int).QuoRem(num, sum, new(big.Int))
		shares[i] = share{idx: i, floor: q, rem: r}
		assigned.Add(assigned, q)
	}
	left := new(big.Int).Sub(total, assigned).Int64() // < number of milestones
	order := make([]int, len(shares))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return shares[order[a]].rem.Cmp(shares[order[b]].rem) > 0 })
	for k := int64(0); k < left; k++ {
		shares[order[k]].floor.Add(shares[order[k]].floor, big.NewInt(1))
	}

	var parts []AllocationPart
	for i, s := range shares {
		if s.floor.Sign() == 0 {
			continue
		}
		id := ms[i].ID
		parts = append(parts, AllocationPart{MilestoneID: &id, Amount: decimal.NewFromBigInt(s.floor, -2)})
	}
	return parts
}
