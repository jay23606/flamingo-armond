package domain

type RoleChangeVerdict uint8

const (
	RoleChangeAllowed RoleChangeVerdict = iota + 1
	RoleChangeUnknownRole
	RoleChangeRevokesOwnAdmin
	RoleChangeNeedsLastAdminGuard
)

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
