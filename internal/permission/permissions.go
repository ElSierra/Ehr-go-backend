package permission

var RolePermissions = map[Role]map[string]bool{
	Doctor: {
		"prescription:create": true,
		"prescription:view":   true,
		"patients:create":     true,
		"encounters:create":   true,
	},
	Nurse: {
		"prescription:view": true,
		"patients:create":   true,
		"encounters:create": true,
	},
	Admin: {
		"*": true,
	},
}
