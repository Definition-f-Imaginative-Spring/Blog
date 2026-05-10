package repository

import "Blog/internal/model/entity"

// UserRepository 用户仓储接口
type UserRepository interface {
	// FindByID 根据 ID 查找用户
	FindByID(id int) (*entity.User, error)
	// FindByUsername 根据用户名查找用户
	FindByUsername(username string) (*entity.User, error)
	// FindByEmail 根据邮箱查找用户
	FindByEmail(email string) (*entity.User, error)
	// Create 创建用户
	Create(user *entity.User) error
	// Update 更新用户
	Update(user *entity.User) error
	// Delete 删除用户
	Delete(id int) error
	// List 分页获取用户列表
	List(offset, limit int, username, email string, status *int) ([]*entity.User, int64, error)
	// ExistsByUsername 检查用户名是否存在
	ExistsByUsername(username string) (bool, error)
	// ExistsByEmail 检查邮箱是否存在
	ExistsByEmail(email string) (bool, error)
	// AssignRoleByName 为用户分配指定角色
	AssignRoleByName(userID int, name string) error
	// AssignRoleBySlug 为用户分配指定角色（按角色标识）
	AssignRoleBySlug(userID int, slug string) error
	// ClearRoles 清空用户的所有角色关联
	ClearRoles(userID int) error
	// ReplaceRolesByNames 使用角色名称替换用户的角色集合
	ReplaceRolesByNames(userID int, names []string) error
	// ListAllActiveUserIDs 获取所有正常状态的用户ID列表（用于系统消息群发）
	ListAllActiveUserIDs() ([]int64, error)
}
