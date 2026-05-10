package repository

import "Blog/internal/model/entity"

// PermissionRepository 权限仓储接口
type PermissionRepository interface {
	// GetByID 根据 ID 获取权限，未找到返回 nil
	GetByID(id int) (*entity.Permission, error)
	// PageList 分页查询权限，支持名称/类别/标识/状态筛选
	PageList(offset, limit int, name, category, slug string, status *int) ([]*entity.Permission, int64, error)
	// Create 新建权限
	Create(permission *entity.Permission) error
	// Update 更新权限字段
	Update(id int, updates map[string]interface{}) error
	// Delete 删除权限
	Delete(id int) error
	// AssignPermissionsToRole 将角色权限覆盖为传入集合（Replace）
	AssignPermissionsToRole(roleID int, permissionIDs []int) error
	// ExistsByName 判断权限名称是否存在
	ExistsByName(name string) (bool, error)
	// ExistsBySlug 判断权限标识是否存在
	ExistsBySlug(slug string) (bool, error)
}
