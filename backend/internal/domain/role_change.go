package domain

// RoleChangeVerdict says what must happen before a submitted role set may replace a user's roles.
// Its zero value is invalid.
type RoleChangeVerdict uint8

const (
	RoleChangeAllowed RoleChangeVerdict = iota + 1
	RoleChangeUnknownRole
	RoleChangeRevokesOwnAdmin
	RoleChangeNeedsLastAdminGuard
)

// EvaluateRoleChange judges a declarative role replacement.
// requested is the number of distinct submitted role IDs. resolved is the subset that exists.
func EvaluateRoleChange(self bool, requested int, resolved RoleSet) RoleChangeVerdict {
	switch {
	case self && len(resolved) < requested:
		return RoleChangeUnknownRole
	case resolved.ContainsAdmin():
		return RoleChangeAllowed
	case self:
		return RoleChangeRevokesOwnAdmin
	default:
		return RoleChangeNeedsLastAdminGuard
	}
}
