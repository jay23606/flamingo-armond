package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// textRule validates user-written text in this order.
//
//  1. Trim surrounding whitespace with strings.TrimSpace.
//  2. Return invalidCharacter for invalid UTF-8 or NUL.
//  3. If no rune is visible, return required for a required field or the
//     empty string for an optional field.
//  4. Return tooLong if the grapheme count exceeds max.
//
// For visible text, the stored value is the trimmed input. Interior invisible
// runes are preserved because zero-width joiners can combine several runes
// into one grapheme, such as a family emoji.
type textRule struct {
	max              int
	required         error // nil means an empty value is allowed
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
	return trimmed, nil
}

// isInvisibleRune reports whether r is ignored when checking for visible text.
func isInvisibleRune(r rune) bool {
	return unicode.In(r, unicode.White_Space, unicode.Cc, unicode.Cf,
		unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}
