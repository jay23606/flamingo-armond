package domain

import (
	"errors"
	"math/big"

	"github.com/rotisserie/eris"
)

type NewCardRatio struct {
	num int
	den int
}

const DefaultLearnSessionSize = 20

// The redundant upper bound reports the coarser rejection reason before checking divisibility.
const NewCardRatioDenMax = DefaultLearnSessionSize

// The cap keeps new cards from starving review slots and growing the review backlog.
const (
	NewCardRatioMaxNewShareNum = 4
	NewCardRatioMaxNewShareDen = 5
)

// errors.New gives bound-free sentinels identity-based matching, since eris compares messages.
var (
	ErrNewCardRatioDenominatorNotPositive = errors.New("domain: new card ratio: denominator must be positive")
	ErrNewCardRatioShareOutOfRange        = errors.New("domain: new card ratio: numerator must satisfy 0 < num < den")
	ErrNewCardRatioDenominatorTooLarge    = eris.Errorf("domain: new card ratio: reduced denominator exceeds max %d", NewCardRatioDenMax)
	ErrNewCardRatioNewShareTooHigh        = eris.Errorf(
		"domain: new card ratio: new share must not exceed %d/%d",
		NewCardRatioMaxNewShareNum, NewCardRatioMaxNewShareDen)
	// Divisibility ensures the session-sized prefix splits into the stored ratio exactly.
	ErrNewCardRatioDenominatorNotRepresentable = eris.Errorf(
		"domain: new card ratio: reduced denominator must divide the %d-card default session",
		DefaultLearnSessionSize)
)

// Anki recommends roughly ten reviews per new card per day; 1/5 is the nearest default with a 5-card denominator.
// Keep this default in sync with the frontend constant.
var DefaultNewCardRatio = mustNewCardRatio(1, 5)

func ParseNewCardRatio(num, den int) (NewCardRatio, error) {
	if den <= 0 {
		return NewCardRatio{}, ErrNewCardRatioDenominatorNotPositive
	}
	if num <= 0 || num >= den {
		return NewCardRatio{}, ErrNewCardRatioShareOutOfRange
	}
	g := int(new(big.Int).GCD(nil, nil, big.NewInt(int64(num)), big.NewInt(int64(den))).Int64())
	rnum, rden := num/g, den/g
	if rden > NewCardRatioDenMax {
		return NewCardRatio{}, ErrNewCardRatioDenominatorTooLarge
	}
	if DefaultLearnSessionSize%rden != 0 {
		return NewCardRatio{}, ErrNewCardRatioDenominatorNotRepresentable
	}
	if rnum*NewCardRatioMaxNewShareDen > NewCardRatioMaxNewShareNum*rden {
		return NewCardRatio{}, ErrNewCardRatioNewShareTooHigh
	}
	return NewCardRatio{num: rnum, den: rden}, nil
}

func mustNewCardRatio(num, den int) NewCardRatio {
	r, err := ParseNewCardRatio(num, den)
	if err != nil {
		panic(err)
	}
	return r
}

func (r NewCardRatio) ReviewShare() int { return r.den - r.num }

func (r NewCardRatio) Numerator() int   { return r.num }
func (r NewCardRatio) Denominator() int { return r.den }

func (r NewCardRatio) IsZero() bool { return r.den == 0 }
