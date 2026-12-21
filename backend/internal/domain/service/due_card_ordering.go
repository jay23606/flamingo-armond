package service

import (
	"fmt"

	"backend/internal/domain"
)

type OrderingPolicy struct{}

func NewOrderingPolicy() *OrderingPolicy { return &OrderingPolicy{} }

func (p *OrderingPolicy) Apply(due []domain.DueCard, ratio domain.NewCardRatio) []domain.DueCard {
	for _, d := range due {
		if d.Card == nil {
			panic("domain/service: OrderingPolicy.Apply: DueCard.Card must not be nil")
		}
	}
	newCards, reviewCards := partition(due)
	return interleave(newCards, reviewCards, ratio.Numerator(), ratio.ReviewShare())
}

func partition(due []domain.DueCard) (newC, reviewC []domain.DueCard) {
	for _, d := range due {
		if d.IsNew() {
			newC = append(newC, d)
		} else {
			reviewC = append(reviewC, d)
		}
	}
	return
}

func interleave(newC, reviewC []domain.DueCard, nRatio, rRatio int) []domain.DueCard {
	if nRatio <= 0 || rRatio <= 0 {
		panic(fmt.Sprintf("domain/service: interleave requires positive ratios, got nRatio=%d rRatio=%d", nRatio, rRatio))
	}
	den := nRatio + rRatio
	out := make([]domain.DueCard, 0, len(newC)+len(reviewC))
	i, j := 0, 0
	for i < len(newC) && j < len(reviewC) {
		if targetNewCount(len(out)+1, nRatio, den) > i {
			out = append(out, newC[i])
			i++
		} else {
			out = append(out, reviewC[j])
			j++
		}
	}
	out = append(out, reviewC[j:]...)
	return append(out, newC[i:]...)
}

// Floating-point rounding would break ties based on representation error.
func targetNewCount(slot, nRatio, den int) int {
	nearest := (2*slot*nRatio + den) / (2 * den)
	capped := slot * domain.NewCardRatioMaxNewShareNum / domain.NewCardRatioMaxNewShareDen
	return min(nearest, capped)
}
