package permission

func Can(role Role, permission string) bool {
	if RolePermissions[role]["*"] {
		return true
	}
	return RolePermissions[role][permission]
}
