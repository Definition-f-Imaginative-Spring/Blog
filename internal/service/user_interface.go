package service

import (
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
	"Blog/pkg/response"
)

type UserService interface {
	// GetUserByID 根据 ID 获取用户
	GetUserByID(id int) (*entity.User, error)
	// GetUserByUsername 根据用户名获取用户
	GetUserByUsername(username string) (*entity.User, error)
	// ChangePassword 修改密码
	ChangePassword(id int, req *request.ChangePasswordRequest) error
	// UpdateUsername 修改用户名
	UpdateUsername(id int, username string) error
	// UpdateAvatar 更新头像路径
	UpdateAvatar(id int, avatarPath string) error
	// UpdateEmail 修改邮箱
	UpdateEmail(id int, req *request.UpdateEmailRequest) error
	// ListUsers 分页获取用户列表
	ListUsers(req *request.UserListRequest) (*response.PageResponse, error)
	// CreateUser 新建用户
	CreateUser(req *request.CreateRequest) error
	// DeleteUser 删除用户
	DeleteUser(id int) error
	// UpdateUser 管理员更新用户
	UpdateUser(id int, req *request.UpdateUserRequest) error
	// GetUserMenuPermission 获取用户菜单和权限
	GetUserMenuPermission(userID int) (*dto.UserMenuPermissionResponse, error)
}
