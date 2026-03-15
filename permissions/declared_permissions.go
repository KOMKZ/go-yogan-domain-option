package permissions

type DeclaredPermission struct {
	PermissionCode string
	PermissionName string
	PermissionType string
	ResourceCode   string
	GroupCode      string
	Description    string
}

func DeclaredPermissions() []DeclaredPermission {
	return []DeclaredPermission{
		{
			PermissionCode: "option:read",
			PermissionName: "查看系统配置",
			PermissionType: "READ",
			ResourceCode:   "option",
			GroupCode:      "SYSTEM",
			Description:    "系统配置项查看",
		},
		{
			PermissionCode: "option:write",
			PermissionName: "管理系统配置",
			PermissionType: "WRITE",
			ResourceCode:   "option",
			GroupCode:      "SYSTEM",
			Description:    "系统配置项新增与更新",
		},
	}
}
