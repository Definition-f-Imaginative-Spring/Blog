package service

import (
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
	"Blog/internal/model/mapper"
	"Blog/internal/repository"
	bizerrors "Blog/pkg/errors"
	"Blog/pkg/logger"
	"Blog/pkg/response"
	"strings"
)

type roleService struct {
	roleRepo repository.RoleRepository
}

func NewRoleService(roleRepo repository.RoleRepository) RoleService {
	return &roleService{
		roleRepo: roleRepo,
	}
}

// GetAllRoles 获取所有角色
func (s *roleService) GetAllRoles() ([]entity.Role, error) {
	roles, err := s.roleRepo.ListAll()
	if err != nil {
		logger.Errorf("获取所有角色失败: err=%v", err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取所有角色失败", err)
	}
	return roles, nil
}

// ListRoles 分页获取角色列表
func (s *roleService) ListRoles(req *request.RoleListRequest) (*response.PageResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	size := req.Size
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	offset := (page - 1) * size

	list, total, err := s.roleRepo.PageList(offset, size, req.Name, req.Slug, req.Status)
	if err != nil {
		logger.Errorf("分页获取角色列表失败: req=%+v, err=%v", req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "分页获取角色列表失败", err)
	}

	return response.NewPageResponse(list, total, page, size), nil
}

// GetRoleByID 根据 ID 获取角色详情
func (s *roleService) GetRoleByID(id int) (*entity.Role, error) {
	role, err := s.roleRepo.GetRoleByID(id)
	if err != nil {
		logger.Errorf("根据ID获取角色失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "根据ID获取角色失败", err)
	}
	if role == nil {
		return nil, bizerrors.ErrRoleNotFound
	}
	return role, nil
}

// CreateRole 新建角色
func (s *roleService) CreateRole(req *request.CreateRoleRequest) error {
	if req.Name == "" || req.Slug == "" {
		return bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}

	roles, err := s.roleRepo.ListAll()
	if err != nil {
		logger.Errorf("查询角色列表失败: req=%+v, err=%v", req, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查询角色列表失败", err)
	}
	for _, role := range roles {
		if role.Name == req.Name {
			return bizerrors.New(bizerrors.CodeResourceAlreadyExists, "角色名称已存在")
		}
		if role.Slug == req.Slug {
			return bizerrors.New(bizerrors.CodeResourceAlreadyExists, "角色标识已存在")
		}
	}

	role := &entity.Role{
		Name:   req.Name,
		Slug:   req.Slug,
		Status: req.Status,
	}

	if err := s.roleRepo.Create(role); err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") ||
			strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return bizerrors.NewDefault(bizerrors.CodeResourceAlreadyExists)
		}
		logger.Errorf("创建角色失败: req=%+v, err=%v", req, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "创建角色失败", err)
	}
	return nil
}

// UpdateRole 管理员更新角色
func (s *roleService) UpdateRole(id int, req *request.UpdateRoleRequest) error {
	role, err := s.roleRepo.GetRoleByID(id)
	if err != nil {
		logger.Errorf("根据ID查找角色失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找角色失败", err)
	}
	if role == nil {
		return bizerrors.ErrRoleNotFound
	}

	updates := make(map[string]interface{})
	if req.Name != nil && *req.Name != role.Name {
		roles, err := s.roleRepo.ListAll()
		if err != nil {
			logger.Errorf("查询角色列表失败: req=%+v, err=%v", req, err)
			return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查询角色列表失败", err)
		}
		for _, item := range roles {
			if item.ID != id && item.Name == *req.Name {
				return bizerrors.New(bizerrors.CodeResourceAlreadyExists, "角色名称已存在")
			}
		}
		updates["name"] = *req.Name
	}
	if req.Slug != nil && *req.Slug != role.Slug {
		roles, err := s.roleRepo.ListAll()
		if err != nil {
			logger.Errorf("查询角色列表失败: req=%+v, err=%v", req, err)
			return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查询角色列表失败", err)
		}
		for _, item := range roles {
			if item.ID != id && item.Slug == *req.Slug {
				return bizerrors.New(bizerrors.CodeResourceAlreadyExists, "角色标识已存在")
			}
		}
		updates["slug"] = *req.Slug
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}

	if len(updates) == 0 {
		return nil
	}

	if err := s.roleRepo.Update(id, updates); err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") ||
			strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return bizerrors.NewDefault(bizerrors.CodeResourceAlreadyExists)
		}
		logger.Errorf("更新角色失败: id=%d, req=%+v, err=%v", id, req, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "更新角色失败", err)
	}
	return nil
}

// DeleteRole 根据 ID 删除角色
func (s *roleService) DeleteRole(id int) error {
	role, err := s.roleRepo.GetRoleByID(id)
	if err != nil {
		logger.Errorf("根据ID查找角色失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找角色失败", err)
	}
	if role == nil {
		return bizerrors.ErrRoleNotFound
	}

	if err := s.roleRepo.Delete(id); err != nil {
		logger.Errorf("删除角色失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "删除角色失败", err)
	}
	return nil
}

// GetRolePermissionByID 获取角色权限与菜单分配信息
func (s *roleService) GetRolePermissionByID(roleID int) (*dto.RoleMenuPermissionResponse, error) {
	role, err := s.roleRepo.GetRoleByID(roleID)
	if err != nil {
		logger.Errorf("根据ID查找角色失败: roleID=%d, err=%v", roleID, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找角色失败", err)
	}
	if role == nil {
		return nil, bizerrors.ErrRoleNotFound
	}

	menus, perms, err := s.roleRepo.GetRolePermissionByID(roleID)
	if err != nil {
		logger.Errorf("获取角色权限与菜单失败: roleID=%d, err=%v", roleID, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取角色权限与菜单失败", err)
	}

	// 构建菜单树
	menuNodes := mapper.BuildMenuTreeFromEntities(menus)

	// 转换权限为 DTO
	permsDTO := mapper.PermissionsToResponse(perms)

	return &dto.RoleMenuPermissionResponse{
		MenusTree:   menuNodes,
		Permissions: permsDTO,
	}, nil
}

// UpdateRolePermission 更新角色菜单与权限关联
func (s *roleService) UpdateRolePermission(roleID int, req *request.UpdateRolePermissionRequest) error {
	role, err := s.roleRepo.GetRoleByID(roleID)
	if err != nil {
		logger.Errorf("根据ID查找角色失败: roleID=%d, err=%v", roleID, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找角色失败", err)
	}
	if role == nil {
		return bizerrors.ErrRoleNotFound
	}

	var menuIDs []int
	if req.MenuIDs != nil {
		menuIDs = *req.MenuIDs
	}
	var permissionIDs []int
	if req.PermissionIDs != nil {
		permissionIDs = *req.PermissionIDs
	}

	if err := s.roleRepo.UpdateRolePermission(roleID, menuIDs, permissionIDs); err != nil {
		logger.Errorf("更新角色权限与菜单失败: roleID=%d, req=%+v, err=%v", roleID, req, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "更新角色权限与菜单失败", err)
	}
	return nil
}
