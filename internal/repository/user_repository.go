package repository

import (
	"Blog/internal/model/entity"
	"errors"

	"gorm.io/gorm"
)

// userRepository 用户仓储的 GORM 实现
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓储实例（基于全局 MySQL 连接）
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// FindByID 根据主键 ID 查询用户，预加载用户角色；未找到返回 nil
func (r *userRepository) FindByID(id int) (*entity.User, error) {
	var user entity.User
	err := r.db.Preload("Roles").First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByUsername 根据用户名精确查询用户，预加载用户角色；未找到返回 nil
func (r *userRepository) FindByUsername(username string) (*entity.User, error) {
	var user entity.User
	err := r.db.Preload("Roles").Where("username = ?", username).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail 根据邮箱精确查询用户
func (r *userRepository) FindByEmail(email string) (*entity.User, error) {
	var user entity.User
	err := r.db.Preload("Roles").Where("email = ?", email).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Create 新增用户
func (r *userRepository) Create(user *entity.User) error {
	return r.db.Create(user).Error
}

// Update 保存用户（所有字段）
func (r *userRepository) Update(user *entity.User) error {
	return r.db.Save(user).Error
}

// Delete 按 ID 删除用户
func (r *userRepository) Delete(id int) error {
	return r.db.Delete(&entity.User{}, id).Error
}

// List 分页查询用户，支持用户名/邮箱/状态过滤，并预加载角色
func (r *userRepository) List(offset, limit int, username, email string, status *int) ([]*entity.User, int64, error) {
	var (
		users []*entity.User
		tx    = r.db.Model(&entity.User{})
		total int64
	)
	if username != "" {
		tx = tx.Where("username LIKE ?", "%"+username+"%")
	}
	if email != "" {
		tx = tx.Where("email LIKE ?", "%"+email+"%")
	}
	if status != nil {
		tx = tx.Where("status = ?", *status)
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Preload("Roles").Offset(offset).Limit(limit).Order("id DESC").Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// ExistsByUsername 判断用户名是否已存在
func (r *userRepository) ExistsByUsername(username string) (bool, error) {
	var cnt int64
	if err := r.db.Model(&entity.User{}).Where("username = ?", username).Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

// ExistsByEmail 判断邮箱是否已存在
func (r *userRepository) ExistsByEmail(email string) (bool, error) {
	var cnt int64
	if err := r.db.Model(&entity.User{}).Where("email = ?", email).Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

// AssignRoleByName 为用户追加一个角色（按角色名称）
func (r *userRepository) AssignRoleByName(userID int, name string) error {
	var (
		user entity.User
		role entity.Role
	)
	if err := r.db.First(&user, userID).Error; err != nil {
		return err
	}
	if err := r.db.Where("name = ?", name).Take(&role).Error; err != nil {
		return err
	}
	return r.db.Model(&user).Association("Roles").Append(&role)
}

// AssignRoleBySlug 为用户追加一个角色（按角色标识）
func (r *userRepository) AssignRoleBySlug(userID int, slug string) error {
	var (
		user entity.User
		role entity.Role
	)
	if err := r.db.First(&user, userID).Error; err != nil {
		return err
	}
	if err := r.db.Where("slug = ?", slug).Take(&role).Error; err != nil {
		return err
	}
	return r.db.Model(&user).Association("Roles").Append(&role)
}

// ClearRoles 清空用户的所有角色关联
func (r *userRepository) ClearRoles(userID int) error {
	user := entity.User{BaseEntity: entity.BaseEntity{ID: userID}}
	return r.db.Model(&user).Association("Roles").Clear()
}

// ReplaceRolesByNames 用传入角色名集合替换用户的所有角色
func (r *userRepository) ReplaceRolesByNames(userID int, names []string) error {
	user := entity.User{BaseEntity: entity.BaseEntity{ID: userID}}
	var roles []entity.Role
	if len(names) > 0 {
		if err := r.db.Where("name IN ?", names).Find(&roles).Error; err != nil {
			return err
		}
	}
	return r.db.Model(&user).Association("Roles").Replace(roles)
}

func (r *userRepository) ListAllActiveUserIDs() ([]int64, error) {
	var ids []int64
	err := r.db.Model(&entity.User{}).Where("status = ?", 1).Pluck("id", &ids).Error
	return ids, err
}
