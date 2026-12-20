package domain

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

// requiredTextVO describes one trimmed, grapheme-bounded, required text VO:
// parse returns the stored string or a sentinel.
type requiredTextVO struct {
	name                                string
	max                                 int
	required, tooLong, invalidCharacter error
	parse                               func(string) (string, error)
	extra                               func(trimmed string) error // additional rule after the length checks, nil if none
}

var requiredTextVOs = []requiredTextVO{
	{
		name: "CardFront", max: CardTextMax, required: ErrCardFrontRequired, tooLong: ErrCardFrontTooLong,
		invalidCharacter: ErrCardFrontInvalidCharacter,
		parse:            func(s string) (string, error) { v, err := ParseCardFront(s); return v.String(), err },
	},
	{
		name: "CardBack", max: CardTextMax, required: ErrCardBackRequired, tooLong: ErrCardBackTooLong,
		invalidCharacter: ErrCardBackInvalidCharacter,
		parse:            func(s string) (string, error) { v, err := ParseCardBack(s); return v.String(), err },
	},
	{
		name: "CardgroupName", max: CardgroupNameMax, required: ErrCardgroupNameRequired, tooLong: ErrCardgroupNameTooLong,
		invalidCharacter: ErrCardgroupNameInvalidCharacter,
		parse:            func(s string) (string, error) { v, err := ParseCardgroupName(s); return v.String(), err },
	},
	{
		name: "DisplayName", max: DisplayNameMax, required: ErrDisplayNameRequired, tooLong: ErrDisplayNameTooLong,
		invalidCharacter: ErrDisplayNameInvalidCharacter,
		parse:            func(s string) (string, error) { v, err := ParseDisplayName(s); return string(v), err },
		extra: func(trimmed string) error {
			if _, ok := reservedDisplayNames[reservedNameKey(trimmed)]; ok {
				return ErrDisplayNameReserved
			}
			return nil
		},
	},
}

// hasVisibleRune checks for a visible rune independently of isInvisibleRune
// so a bug in the production predicate cannot also change the test oracle.
func hasVisibleRune(s string) bool {
	for _, r := range s {
		if !unicode.In(r, unicode.White_Space, unicode.Cc, unicode.Cf, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector) {
			return true
		}
	}
	return false
}

// TestTextValues_Property_AcceptedTextIsStorable checks that all accepted
// text is valid UTF-8 and contains no NUL.
func TestTextValues_Property_AcceptedTextIsStorable(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		s := genText(12, 0).Draw(t, "text") + rapid.SampledFrom([]string{"", "\xff", "\x00"}).Draw(t, "suffix")
		check := func(field, value string) {
			require.True(t, utf8.ValidString(value), field)
			require.NotContains(t, value, "\x00", field)
		}
		for _, vo := range requiredTextVOs {
			if v, err := vo.parse(s); err == nil {
				check(vo.name, v)
			}
		}
		if bio, err := ParseBio(&s); err == nil {
			check("bio", *bio.Ptr())
		}
		if description, err := ParseDescription(&s); err == nil {
			check("description", *description.Ptr())
		}
	})
}

// TestRequiredTextVO_Property_AcceptedTextHasVisibleRune checks that every
// accepted required value contains at least one visible rune.
func TestRequiredTextVO_Property_AcceptedTextHasVisibleRune(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		s := genText(12, 0).Draw(t, "text")
		for _, vo := range requiredTextVOs {
			v, err := vo.parse(s)
			if err == nil {
				require.True(t, hasVisibleRune(v), "%s accepted %q", vo.name, s)
			}
		}
	})
}

// TestRequiredTextVO_Property_TrimAndGraphemeCap checks that parsing trims
// with strings.TrimSpace, returns invalidCharacter for invalid UTF-8 or NUL,
// returns required if no rune is visible, then returns tooLong above max
// graphemes. Subject to any extra rule, the stored value is exactly the
// trimmed input and is a fixed point of parse.
func TestRequiredTextVO_Property_TrimAndGraphemeCap(t *testing.T) {
	t.Parallel()
	for _, vo := range requiredTextVOs {
		t.Run(vo.name, func(t *testing.T) {
			t.Parallel()
			rapid.Check(t, func(t *rapid.T) {
				s := genText(12, vo.max).Draw(t, "s")
				trimmed := strings.TrimSpace(s)

				var want error
				switch {
				case !utf8.ValidString(trimmed) || strings.ContainsRune(trimmed, 0):
					want = vo.invalidCharacter
				case !hasVisibleRune(trimmed):
					want = vo.required
				case GraphemeCount(trimmed) > vo.max:
					want = vo.tooLong
				case vo.extra != nil:
					want = vo.extra(trimmed)
				}
				got, err := vo.parse(s)
				if want != nil {
					require.ErrorIs(t, err, want, "input %q", s)
					require.Empty(t, got)
					return
				}
				require.NoError(t, err, "input %q", s)
				require.Equal(t, trimmed, got)
				again, err := vo.parse(got)
				require.NoError(t, err)
				require.Equal(t, got, again)
			})
		})
	}
}

func TestCardTextMatchKey_Property_Idempotent(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		s := genText(12, CardTextMax).Draw(t, "s")
		key := CardText(s).MatchKey()
		require.Equal(t, key, CardText(key).MatchKey())
	})
}

func TestCardTextMatchKey_Property_ASCIICaseInvariant(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		s := rapid.StringMatching(`[\x00-\x7F]*`).Draw(t, "ASCII text")
		require.Equal(t, CardText(s).MatchKey(), CardText(strings.ToUpper(s)).MatchKey())
	})
}

// TestTrinaryText_Property_BioAndDescription checks that nil stays unset.
// For non-nil input, parsing trims with strings.TrimSpace, returns invalidCharacter
// for invalid UTF-8 or NUL, stores an explicit empty string if no rune is visible,
// then returns tooLong above max graphemes. Otherwise it stores the trimmed input.
// Ptr returns a fresh copy and FromPtr copies its input verbatim.
func TestTrinaryText_Property_BioAndDescription(t *testing.T) {
	t.Parallel()
	type trinaryVO struct {
		name                      string
		max                       int
		tooLong, invalidCharacter error
		parse                     func(*string) (trinaryText, error)
		fromPtr                   func(*string) trinaryText
	}
	vos := []trinaryVO{
		{"Bio", BioMax, ErrBioTooLong, ErrBioInvalidCharacter,
			func(p *string) (trinaryText, error) { v, err := ParseBio(p); return v.trinaryText, err },
			func(p *string) trinaryText { return BioFromPtr(p).trinaryText }},
		{"Description", DescriptionMax, ErrDescriptionTooLong, ErrDescriptionInvalidCharacter,
			func(p *string) (trinaryText, error) { v, err := ParseDescription(p); return v.trinaryText, err },
			func(p *string) trinaryText { return DescriptionFromPtr(p).trinaryText }},
	}
	for _, vo := range vos {
		t.Run(vo.name, func(t *testing.T) {
			t.Parallel()
			rapid.Check(t, func(t *rapid.T) {
				var in *string
				if rapid.Bool().Draw(t, "set") {
					s := genText(12, vo.max).Draw(t, "s")
					in = &s
				}
				got, err := vo.parse(in)
				if in == nil {
					require.NoError(t, err)
					require.Nil(t, got.Ptr())
					require.Nil(t, vo.fromPtr(nil).Ptr())
					return
				}
				trimmed := strings.TrimSpace(*in)
				switch {
				case !utf8.ValidString(trimmed) || strings.ContainsRune(trimmed, 0):
					require.ErrorIs(t, err, vo.invalidCharacter)
					return
				case !hasVisibleRune(trimmed):
					trimmed = ""
				case GraphemeCount(trimmed) > vo.max:
					require.ErrorIs(t, err, vo.tooLong, "input %q", *in)
					return
				}
				require.NoError(t, err)
				p1, p2 := got.Ptr(), got.Ptr()
				require.NotNil(t, p1)
				require.NotSame(t, p1, p2)
				require.Equal(t, trimmed, *p1)

				raw := *in
				fp := vo.fromPtr(&raw)
				require.NotNil(t, fp.Ptr())
				require.Equal(t, *in, *fp.Ptr(), "FromPtr must not trim")
				raw = "mutated"
				require.Equal(t, *in, *fp.Ptr(), "FromPtr must copy its input")
			})
		})
	}
}
