package domain

import (
	"errors"
	"strings"
	"unicode"

	"github.com/rotisserie/eris"
	"golang.org/x/text/unicode/norm"
)

const DisplayNameMax = 50

// Bound-free sentinels use errors.New to avoid eris's message-based equality.
var (
	ErrDisplayNameRequired         = errors.New("user: display name is required")
	ErrDisplayNameTooLong          = eris.Errorf("user: display name exceeds %d characters", DisplayNameMax)
	ErrDisplayNameInvalidCharacter = errors.New("user: display name contains a character that cannot be saved")
	ErrDisplayNameReserved         = errors.New("user: display name is reserved")
)

// Reserve these names to prevent impersonation of the platform or staff.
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

type DisplayName string

var displayNameRule = textRule{
	max:              DisplayNameMax,
	required:         ErrDisplayNameRequired,
	tooLong:          ErrDisplayNameTooLong,
	invalidCharacter: ErrDisplayNameInvalidCharacter,
}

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

func reservedNameKey(s string) string {
	key := strings.Map(func(r rune) rune {
		if isInvisibleRune(r) && !unicode.Is(unicode.White_Space, r) {
			return -1
		}
		return r
	}, norm.NFKC.String(s))
	return strings.ToLower(strings.TrimSpace(key))
}
