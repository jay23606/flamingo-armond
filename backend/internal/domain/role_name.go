package domain

import (
	"errors"
	"regexp"
	"strings"

	"github.com/rotisserie/eris"
)

// RoleNameMax is the maximum byte length of a normalized role name. Because the
// pattern restricts input to ASCII, byte length equals grapheme count.
const RoleNameMax = 50

// roleNamePattern allows ASCII letters, digits, underscores, and hyphens.
var roleNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Role name validation sentinels. The bound-free reasons use plain errors.New so
// errors.Is matches by identity rather than by eris's message equality; the
// bound-carrying reason stays on eris.Errorf so the exported RoleNameMax and the
// message cannot drift apart.
var (
	ErrRoleNameRequired = errors.New("role: name is required")
	ErrRoleNameTooLong  = eris.Errorf("role: name exceeds %d characters", RoleNameMax)
	ErrRoleNameInvalid  = errors.New("role: name must contain only lowercase letters, digits, '_', or '-'")
)

// RoleName is the canonical, lowercase, slug-like identifier for an application
// role. It is the normalized form of the user-supplied name string, validated
// against a strict character set and length limit (1..RoleNameMax bytes).
// The zero value (RoleName("")) is invalid; use ParseRoleName to construct.
type RoleName string

// ParseRoleName validates the trimmed input before lowercasing it.
// It returns ErrRoleNameRequired, ErrRoleNameTooLong, or ErrRoleNameInvalid on
// failure, or the validated RoleName on success.
func ParseRoleName(s string) (RoleName, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return "", ErrRoleNameRequired
	}
	if len(trimmed) > RoleNameMax {
		return "", ErrRoleNameTooLong
	}
	if !roleNamePattern.MatchString(trimmed) {
		return "", ErrRoleNameInvalid
	}
	return RoleName(strings.ToLower(trimmed)), nil
}
