package service

import (
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
	"Blog/pkg/response"
)

type RoleService interface {
	// GetAllRoles 获取所有角色
	GetAllRoles() ([]entity.Role, error)
	// ListRoles 分页查角色
	ListRoles(req *request.RoleListRequest) (*response.PageResponse, error)
	// GetRoleByID 根据ID得Roles
	GetRoleByID(id int) (*entity.Role, error)
	// CreateRole 创建角色
	CreateRole(req *request.CreateRoleRequest) error
	// UpdateRole 更新角色
	UpdateRole(id int, req *request.UpdateRoleRequest) error
	// DeleteRole 删除角色
	DeleteRole(id int) error
	// GetRolePermissionByID 根据角色ID获取权限和菜单
	GetRolePermissionByID(roleID int) (*dto.RoleMenuPermissionResponse, error)
	// UpdateRolePermission 更新角色权限和菜单
	UpdateRolePermission(roleID int, req *request.UpdateRolePermissionRequest) error
}
