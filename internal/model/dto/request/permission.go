package request

import "Blog/pkg/response"

// PermissionListRequest 权限列表请求
type PermissionListRequest struct {
	response.PageRequest
	Name     string `form:"name" json:"name"`
	Category string `form:"category" json:"category"`
	Slug     string `form:"slug" json:"slug"`
	Status   *int   `form:"status" json:"status" binding:"omitempty,oneof=0 1"`
}

// CreatePermissionRequest 新建权限请求
type CreatePermissionRequest struct {
	Name       string `json:"name" binding:"required,max=50"`
	Category   string `json:"category" binding:"required,max=50"`
	Slug       string `json:"slug" binding:"required,max=50"`
	Type       string `json:"type" binding:"omitempty,max=20"`
	Status     int    `json:"status" binding:"oneof=0 1"`
	HttpMethod string `json:"http_method" binding:"omitempty,max=10"`
	HttpPath   string `json:"http_path" binding:"omitempty,max=255"`
	Sort       int    `json:"sort"`
}

// UpdatePermissionRequest 更新权限请求
type UpdatePermissionRequest struct {
	Name       *string `json:"name" binding:"omitempty,max=50"`
	Category   *string `json:"category" binding:"omitempty,max=50"`
	Slug       *string `json:"slug" binding:"omitempty,max=50"`
	Type       *string `json:"type" binding:"omitempty,max=20"`
	Status     *int    `json:"status" binding:"omitempty,oneof=0 1"`
	HttpMethod *string `json:"http_method" binding:"omitempty,max=10"`
	HttpPath   *string `json:"http_path" binding:"omitempty,max=255"`
	Sort       *int    `json:"sort"`
}
