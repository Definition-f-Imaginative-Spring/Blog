package responses

import "time"

// UserResponse 用户响应
type UserResponse struct {
	ID            int       `json:"id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	Avatar        string    `json:"avatar"`
	Status        int       `json:"status"`
	Priority      int       `json:"priority"`
	MultiTraining int       `json:"multi_training"`
	CrossServer   int       `json:"cross_server"`
	Roles         []string  `json:"roles"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token       string               `json:"token"`
	User        UserResponse         `json:"user"`
	Permissions []PermissionResponse `json:"permissions"`
	MenusTree   []MenuTreeNode       `json:"menus_tree"`
}

// UserInfoResponse 用户信息响应
type UserInfoResponse struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Avatar   string `json:"avatar"`
	Status   int    `json:"status"`
}

// UserMenuPermissionResponse 用户菜单和权限响应
type UserMenuPermissionResponse struct {
	Permissions []PermissionResponse `json:"permissions"`
	MenusTree   []MenuTreeNode       `json:"menus_tree"`
}
