package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/pkg/response"
)

type PermissionService interface {
	// GetPermissionsByRole 根据角色 Slug 获取权限列表
	GetPermissionsByRole(slug string) ([]entity.Permission, error)
	// ListPermissions 分页获取权限列表
	ListPermissions(req *request.PermissionListRequest) (*response.PageResponse, error)
	// CreatePermission 新建权限
	CreatePermission(req *request.CreatePermissionRequest) error
	// DeletePermission 删除权限
	DeletePermission(id int) error
	// UpdatePermission 管理员更新权限
	UpdatePermission(id int, req *request.UpdatePermissionRequest) error
}
