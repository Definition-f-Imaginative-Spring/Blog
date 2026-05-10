package repository

import (
	"Blog/internal/model/entity"
	"errors"

	"gorm.io/gorm"
)

// permissionRepository 权限仓储的 GORM 实现
type permissionRepository struct {
	db *gorm.DB
}

// NewPermissionRepository 创建权限仓储实例（基于全局 MySQL 连接）
func NewPermissionRepository(db *gorm.DB) PermissionRepository {
	return &permissionRepository{db: db}
}

// GetByID 根据 ID 获取权限；未找到返回 nil
func (r *permissionRepository) GetByID(id int) (*entity.Permission, error) {
	var p entity.Permission
	err := r.db.First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// PageList 分页查询权限，支持 name/category/slug/status 过滤
func (r *permissionRepository) PageList(offset, limit int, name, category, slug string, status *int) ([]*entity.Permission, int64, error) {
	var (
		list  []*entity.Permission
		total int64
		tx    = r.db.Model(&entity.Permission{})
	)
	if name != "" {
		tx = tx.Where("name LIKE ?", "%"+name+"%")
	}
	if category != "" {
		tx = tx.Where("category LIKE ?", "%"+category+"%")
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
	if err := tx.Offset(offset).Limit(limit).Order("sort ASC, id ASC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// Create 新建权限
func (r *permissionRepository) Create(permission *entity.Permission) error {
	return r.db.Create(permission).Error
}

// Update 更新权限字段
func (r *permissionRepository) Update(id int, updates map[string]interface{}) error {
	return r.db.Model(&entity.Permission{}).Where("id = ?", id).Updates(updates).Error
}

// Delete 删除权限
func (r *permissionRepository) Delete(id int) error {
	return r.db.Delete(&entity.Permission{}, id).Error
}

// AssignPermissionsToRole 将角色权限覆盖为传入集合（Replace）
func (r *permissionRepository) AssignPermissionsToRole(roleID int, permissionIDs []int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		role := entity.Role{BaseEntity: entity.BaseEntity{ID: roleID}}
		var perms []entity.Permission
		if len(permissionIDs) > 0 {
			if err := tx.Where("id IN ?", permissionIDs).Find(&perms).Error; err != nil {
				return err
			}
		}
		return tx.Model(&role).Association("Permissions").Replace(perms)
	})
}

// ExistsByName 判断权限名称是否存在
func (r *permissionRepository) ExistsByName(name string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Permission{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}

// ExistsBySlug 判断权限标识是否存在
func (r *permissionRepository) ExistsBySlug(slug string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Permission{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}
