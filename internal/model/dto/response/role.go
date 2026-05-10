package responses

// RoleMenuPermissionResponse 角色菜单和权限分配响应
type RoleMenuPermissionResponse struct {
	MenusTree   []MenuTreeNode       `json:"menus_tree"`
	Permissions []PermissionResponse `json:"permissions"`
}

type RoleSimpleResponse struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Slug   string `json:"slug"`
	Status int    `json:"status"`
}
