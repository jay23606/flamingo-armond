package domain

type CardgroupName string

var cardgroupNameRule = textRule{
	max:              CardgroupNameMax,
	required:         ErrCardgroupNameRequired,
	tooLong:          ErrCardgroupNameTooLong,
	invalidCharacter: ErrCardgroupNameInvalidCharacter,
}

func ParseCardgroupName(s string) (CardgroupName, error) {
	trimmed, err := cardgroupNameRule.parse(s)
	return CardgroupName(trimmed), err
}

func (c CardgroupName) String() string {
	return string(c)
}
