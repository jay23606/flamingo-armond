package domain

import "strings"

type CardText string

func (c CardText) String() string { return string(c) }

// Parity with PostgreSQL citext and LOWER() requires a Unicode-aware UTF-8 LC_CTYPE (excluding C and POSIX).
func (c CardText) MatchKey() string { return strings.ToLower(string(c)) }

var cardFrontRule = textRule{
	max:              CardTextMax,
	required:         ErrCardFrontRequired,
	tooLong:          ErrCardFrontTooLong,
	invalidCharacter: ErrCardFrontInvalidCharacter,
}

func ParseCardFront(s string) (CardText, error) {
	trimmed, err := cardFrontRule.parse(s)
	return CardText(trimmed), err
}

var cardBackRule = textRule{
	max:              CardTextMax,
	required:         ErrCardBackRequired,
	tooLong:          ErrCardBackTooLong,
	invalidCharacter: ErrCardBackInvalidCharacter,
}

func ParseCardBack(s string) (CardText, error) {
	trimmed, err := cardBackRule.parse(s)
	return CardText(trimmed), err
}
