package repository

import "Blog/internal/model/entity"

// RoleRepository 角色仓储接口
type RoleRepository interface {
	// FindBySlug 根据 Slug 查找角色（包含权限）
	FindBySlug(slug string) (*entity.Role, error)
	// ListAll 获取所有角色（名称与标识）
	ListAll() ([]entity.Role, error)
	// GetRoleByID 根据 ID 获取角色信息
	GetRoleByID(id int) (*entity.Role, error)
	// PageList 分页查询角色列表
	PageList(offset, limit int, name, slug string, status *int) ([]*entity.Role, int64, error)
	// Create 新建角色
	Create(role *entity.Role) error
	// Update 修改角色
	Update(id int, updates map[string]interface{}) error
	// Delete 删除角色
	Delete(id int) error
	// GetRolePermissionByID 获取角色权限树
	GetRolePermissionByID(roleID int) (
		menus []entity.Menu,
		perms []entity.Permission,
		err error,
	)
	// UpdateRolePermission 更新角色权限
	UpdateRolePermission(roleID int, menuIDs []int, permissionIDs []int) error
}
