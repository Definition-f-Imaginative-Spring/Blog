package request

import "Blog/pkg/response"

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6,max=18"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

// UserListRequest 用户列表请求
type UserListRequest struct {
	response.PageRequest
	Username string `form:"username" json:"username"`
	Email    string `form:"email" json:"email"`
	Status   string `form:"status" json:"status" binding:"omitempty,oneof=0 1"`
}

// UpdateUsernameRequest 修改用户名请求
type UpdateUsernameRequest struct {
	Username *string `json:"username" binding:"required,min=3,max=50"`
}

// CreateRequest 新增用户请求
type CreateRequest struct {
	Username        string    `json:"username" binding:"required,min=3,max=50"`
	Password        string    `json:"password" binding:"required,min=6,max=50"`
	ConfirmPassword string    `json:"confirm_password" binding:"required"`
	Email           string    `json:"email" binding:"required,email"`
	Status          int       `json:"status"`
	Roles           *[]string `json:"roles" binding:"omitempty"`
}

// UpdateUserRequest 更新用户信息请求
type UpdateUserRequest struct {
	Username        *string   `json:"username" binding:"omitempty,min=3,max=50"`
	Email           *string   `json:"email" binding:"omitempty,email"`
	Status          *int      `json:"status" binding:"omitempty,oneof=0 1"` // 0:禁用 1:正常
	Password        *string   `json:"password" binding:"omitempty"`
	ConfirmPassword *string   `json:"confirm_password" binding:"omitempty"`
	Roles           *[]string `json:"roles" binding:"omitempty"`
}

// UpdateEmailRequest 修改邮箱请求
type UpdateEmailRequest struct {
	Password string `json:"password" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
}
