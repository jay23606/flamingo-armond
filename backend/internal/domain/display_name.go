package domain

import (
	"errors"
	"strings"
	"unicode"

	"github.com/rotisserie/eris"
	"golang.org/x/text/unicode/norm"
)

const DisplayNameMax = 50

// Display name validation sentinels. The bound-free reasons use plain errors.New
// so errors.Is matches by identity rather than by eris's message equality; the
// bound-carrying reason stays on eris.Errorf so the exported DisplayNameMax and
// the message cannot drift apart.
var (
	ErrDisplayNameRequired         = errors.New("user: display name is required")
	ErrDisplayNameTooLong          = eris.Errorf("user: display name exceeds %d characters", DisplayNameMax)
	ErrDisplayNameInvalidCharacter = errors.New("user: display name contains a character that cannot be saved")
	ErrDisplayNameReserved         = errors.New("user: display name is reserved")
)

// reservedDisplayNames stores names reserved to prevent impersonation of the
// platform or staff as keys produced by reservedNameKey. Only exact keys match.
var reservedDisplayNames = func() map[string]struct{} {
	entries := []string{
		"admin",
		"administrator",
		"root",
		"system",
		"support",
		"moderator",
		"mod",
		"staff",
		"official",
		"flamingo",
		"flamingo-armond",
		string(AdminRoleName),
		string(GeneralRoleName),
	}
	m := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		m[reservedNameKey(e)] = struct{}{}
	}
	return m
}()

// DisplayName is the user-chosen profile display name, trimmed, 1..DisplayNameMax graphemes.
// The zero value (DisplayName("")) is invalid; use ParseDisplayName to construct.
type DisplayName string

var displayNameRule = textRule{
	max:              DisplayNameMax,
	required:         ErrDisplayNameRequired,
	tooLong:          ErrDisplayNameTooLong,
	invalidCharacter: ErrDisplayNameInvalidCharacter,
}

// ParseDisplayName trims surrounding whitespace from s, counts grapheme clusters,
// checks against the reserved-name blocklist, and returns a validated DisplayName
// or a sentinel error.
func ParseDisplayName(s string) (DisplayName, error) {
	trimmed, err := displayNameRule.parse(s)
	if err != nil {
		return "", err
	}
	if _, reserved := reservedDisplayNames[reservedNameKey(trimmed)]; reserved {
		return "", ErrDisplayNameReserved
	}
	return DisplayName(trimmed), nil
}

// reservedNameKey applies NFKC, removes non-whitespace invisible runes,
// trims surrounding whitespace, then lowercases the result. This comparison
// key does not change the stored display name.
func reservedNameKey(s string) string {
	key := strings.Map(func(r rune) rune {
		if isInvisibleRune(r) && !unicode.Is(unicode.White_Space, r) {
			return -1
		}
		return r
	}, norm.NFKC.String(s))
	return strings.ToLower(strings.TrimSpace(key))
}
