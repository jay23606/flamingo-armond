package domain

import (
	"errors"
	"regexp"
	"strings"

	"github.com/rotisserie/eris"
)

// The ASCII-only pattern makes byte length equal grapheme count.
const RoleNameMax = 50

var roleNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// errors.New gives bound-free sentinels identity-based matching, since eris compares messages.
var (
	ErrRoleNameRequired = errors.New("role: name is required")
	ErrRoleNameTooLong  = eris.Errorf("role: name exceeds %d characters", RoleNameMax)
	ErrRoleNameInvalid  = errors.New("role: name must contain only lowercase letters, digits, '_', or '-'")
)

type RoleName string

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
