package repository

import (
	"Blog/internal/model/entity"
	"errors"

	"gorm.io/gorm"
)

// roleRepository 角色仓储的 GORM 实现
type roleRepository struct {
	db *gorm.DB
}

// NewRoleRepository 创建角色仓储实例（基于全局 MySQL 连接）
func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

// FindBySlug 根据角色标识查询角色，预加载权限与菜单；未找到返回 nil
func (r *roleRepository) FindBySlug(slug string) (*entity.Role, error) {
	var role entity.Role
	err := r.db.Where("slug = ?", slug).
		Preload("Permissions").
		Preload("Menus").
		Take(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// ListAll 获取所有角色（只选择常用字段）
func (r *roleRepository) ListAll() ([]entity.Role, error) {
	var roles []entity.Role
	if err := r.db.Select("id", "name", "slug", "status").Order("id ASC").Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

// GetRoleByID 按 ID 获取角色，未找到返回 nil
func (r *roleRepository) GetRoleByID(id int) (*entity.Role, error) {
	var role entity.Role
	err := r.db.First(&role, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// PageList 分页查询角色列表，支持名称/标识与状态过滤
func (r *roleRepository) PageList(offset, limit int, name, slug string, status *int) ([]*entity.Role, int64, error) {
	var (
		roles []*entity.Role
		tx    = r.db.Model(&entity.Role{})
		total int64
	)
	if name != "" {
		tx = tx.Where("name LIKE ?", "%"+name+"%")
	}
	if slug != "" {
		tx = tx.Where("slug LIKE ?", "%"+slug+"%")
	}
	if status != nil {
		tx = tx.Where("status = ?", *status)
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Offset(offset).Limit(limit).Order("id DESC").Find(&roles).Error; err != nil {
		return nil, 0, err
	}
	return roles, total, nil
}

// Create 新建角色
func (r *roleRepository) Create(role *entity.Role) error {
	return r.db.Create(role).Error
}

// Update 更新角色字段
func (r *roleRepository) Update(id int, updates map[string]interface{}) error {
	return r.db.Model(&entity.Role{}).Where("id = ?", id).Updates(updates).Error
}

// Delete 删除角色及其关联（role_users/role_permissions/role_menu）
func (r *roleRepository) Delete(id int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", id).Delete(&entity.RolePermission{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ?", id).Delete(&entity.UserRole{}).Error; err != nil {
			return err
		}
		role := entity.Role{BaseEntity: entity.BaseEntity{ID: id}}
		if err := tx.Model(&role).Association("Menus").Clear(); err != nil {
			return err
		}
		return tx.Delete(&entity.Role{}, id).Error
	})
}

// GetRolePermissionByID 获取当前角色关联的权限与菜单
func (r *roleRepository) GetRolePermissionByID(roleID int) (menus []entity.Menu, perms []entity.Permission, err error) {
	var role entity.Role
	if err = r.db.Preload("Permissions").Preload("Menus").First(&role, roleID).Error; err != nil {
		return
	}
	menus = role.Menus
	perms = role.Permissions
	return
}

// UpdateRolePermission 替换角色的菜单与权限关联（事务）
func (r *roleRepository) UpdateRolePermission(roleID int, menuIDs []int, permissionIDs []int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		role := entity.Role{BaseEntity: entity.BaseEntity{ID: roleID}}
		var menus []entity.Menu
		var perms []entity.Permission
		if len(menuIDs) > 0 {
			if err := tx.Where("id IN ?", menuIDs).Find(&menus).Error; err != nil {
				return err
			}
		}
		if len(permissionIDs) > 0 {
			if err := tx.Where("id IN ?", permissionIDs).Find(&perms).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&role).Association("Menus").Replace(menus); err != nil {
			return err
		}
		if err := tx.Model(&role).Association("Permissions").Replace(perms); err != nil {
			return err
		}
		return nil
	})
}
