package domain

import (
	"errors"

	"github.com/rotisserie/eris"
)

const BioMax = 500

var (
	ErrBioTooLong          = eris.Errorf("user: bio exceeds %d characters", BioMax)
	ErrBioInvalidCharacter = errors.New("user: bio contains a character that cannot be saved")
)

type Bio struct {
	trinaryText
}

var bioRule = textRule{
	max:              BioMax,
	tooLong:          ErrBioTooLong,
	invalidCharacter: ErrBioInvalidCharacter,
}

func ParseBio(s *string) (Bio, error) {
	t, err := parseTrinaryText(s, bioRule)
	return Bio{t}, err
}

func BioFromPtr(p *string) Bio {
	return Bio{trinaryTextFromPtr(p)}
}
