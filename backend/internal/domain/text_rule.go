package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type textRule struct {
	max              int
	required         error
	tooLong          error
	invalidCharacter error
}

func (r textRule) parse(s string) (string, error) {
	if r.tooLong == nil {
		panic("domain: textRule requires a non-nil tooLong sentinel")
	}
	if r.invalidCharacter == nil {
		panic("domain: textRule requires a non-nil invalidCharacter sentinel")
	}
	trimmed := strings.TrimSpace(s)
	if !utf8.ValidString(trimmed) || strings.ContainsRune(trimmed, 0) {
		return "", r.invalidCharacter
	}
	if strings.TrimFunc(trimmed, isInvisibleRune) == "" {
		return "", r.required
	}
	if GraphemeCount(trimmed) > r.max {
		return "", r.tooLong
	}
	// Stripping interior zero-width joiners would break multi-rune graphemes such as family emoji.
	return trimmed, nil
}

func isInvisibleRune(r rune) bool {
	return unicode.In(r, unicode.White_Space, unicode.Cc, unicode.Cf,
		unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}
