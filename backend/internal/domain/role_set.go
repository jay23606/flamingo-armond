package domain

type RoleSet []Role

func NewRoleSet(roles ...*Role) RoleSet {
	var set RoleSet
	for _, role := range roles {
		if role != nil {
			set = append(set, *role)
		}
	}
	return set
}

func (rs RoleSet) ContainsAdmin() bool {
	for _, r := range rs {
		if r.Name == AdminRoleName {
			return true
		}
	}
	return false
}

func CanViewPrivilegedUserField(caller, target UserID, callerRoles RoleSet) bool {
	return caller != "" && (caller == target || callerRoles.ContainsAdmin())
}
