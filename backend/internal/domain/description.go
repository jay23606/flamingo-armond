package domain

import (
	"errors"

	"github.com/rotisserie/eris"
)

const DescriptionMax = 500

var (
	ErrDescriptionTooLong          = eris.Errorf("master cardgroup: description exceeds %d characters", DescriptionMax)
	ErrDescriptionInvalidCharacter = errors.New("master cardgroup: description contains a character that cannot be saved")
)

type Description struct {
	trinaryText
}

var descriptionRule = textRule{
	max:              DescriptionMax,
	tooLong:          ErrDescriptionTooLong,
	invalidCharacter: ErrDescriptionInvalidCharacter,
}

func ParseDescription(s *string) (Description, error) {
	t, err := parseTrinaryText(s, descriptionRule)
	return Description{t}, err
}

func DescriptionFromPtr(p *string) Description {
	return Description{trinaryTextFromPtr(p)}
}
