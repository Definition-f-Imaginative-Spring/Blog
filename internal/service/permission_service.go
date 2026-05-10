package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	bizerrors "Blog/pkg/errors"
	"Blog/pkg/logger"
	"Blog/pkg/response"
	"strings"
)

type permissionService struct {
	permissionRepo repository.PermissionRepository
	roleRepo       repository.RoleRepository
}

func NewPermissionService(permissionRepo repository.PermissionRepository, roleRepo repository.RoleRepository) PermissionService {
	return &permissionService{
		permissionRepo: permissionRepo,
		roleRepo:       roleRepo,
	}
}

// GetPermissionsByRole 根据role得到权限
func (s *permissionService) GetPermissionsByRole(slug string) ([]entity.Permission, error) {
	role, err := s.roleRepo.FindBySlug(slug)
	if err != nil {
		logger.Errorf("根据 Slug 查找角色失败: slug=%s, err=%v", slug, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "根据 Slug 查找角色失败", err)
	}
	if role == nil {
		return nil, bizerrors.ErrRoleNotFound
	}
	return role.Permissions, nil
}

// ListPermissions 分页查权限
func (s *permissionService) ListPermissions(req *request.PermissionListRequest) (*response.PageResponse, error) {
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

	list, total, err := s.permissionRepo.PageList(offset, size, req.Name, req.Category, req.Slug, req.Status)
	if err != nil {
		logger.Errorf("分页获取权限列表失败: req=%+v, err=%v", req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "分页获取权限列表失败", err)
	}

	return response.NewPageResponse(list, total, page, size), nil
}

// CreatePermission 创建权限
func (s *permissionService) CreatePermission(req *request.CreatePermissionRequest) error {
	// 基础校验
	if req.Name == "" || req.Category == "" || req.Slug == "" {
		return bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}

	// 唯一性校验
	exists, err := s.permissionRepo.ExistsByName(req.Name)
	if err != nil {
		logger.Errorf("检查权限名称是否重复失败: req=%+v, err=%v", req, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "检查权限名称是否重复失败", err)
	} else if exists {
		return bizerrors.New(bizerrors.CodeResourceAlreadyExists, "权限名称已存在")
	}

	exists, err = s.permissionRepo.ExistsBySlug(req.Slug)
	if err != nil {
		logger.Errorf("检查权限标识是否重复失败: req=%+v, err=%v", req, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "检查权限标识是否重复失败", err)
	} else if exists {
		return bizerrors.New(bizerrors.CodeResourceAlreadyExists, "权限标识已存在")
	}

	permission := &entity.Permission{
		Name:       req.Name,
		Category:   req.Category,
		Slug:       req.Slug,
		Type:       req.Type,
		Status:     req.Status,
		HttpMethod: req.HttpMethod,
		HttpPath:   req.HttpPath,
		Sort:       req.Sort,
	}

	if err := s.permissionRepo.Create(permission); err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") ||
			strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return bizerrors.NewDefault(bizerrors.CodeResourceAlreadyExists)
		}
		logger.Errorf("创建权限失败: req=%+v, err=%v", req, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "创建权限失败", err)
	}
	return nil
}

// DeletePermission 删除权限
func (s *permissionService) DeletePermission(id int) error {
	p, err := s.permissionRepo.GetByID(id)
	if err != nil {
		logger.Errorf("根据ID查找权限失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找权限失败", err)
	}
	if p == nil {
		return bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if err := s.permissionRepo.Delete(id); err != nil {
		logger.Errorf("删除权限失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "删除权限失败", err)
	}
	return nil
}

// UpdatePermission 更新权限
func (s *permissionService) UpdatePermission(id int, req *request.UpdatePermissionRequest) error {
	permission, err := s.permissionRepo.GetByID(id)
	if err != nil {
		logger.Errorf("根据ID查找权限失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找权限失败", err)
	}
	if permission == nil {
		return bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	updates := make(map[string]interface{})

	if req.Name != nil && *req.Name != permission.Name {
		exists, err := s.permissionRepo.ExistsByName(*req.Name)
		if err != nil {
			logger.Errorf("检查权限名称是否重复失败: req=%+v, err=%v", req, err)
			return bizerrors.NewWithErr(bizerrors.CodeInternalError, "检查权限名称是否重复失败", err)
		}
		if exists {
			return bizerrors.New(bizerrors.CodeResourceAlreadyExists, "权限名称已存在")
		}
		updates["name"] = *req.Name
	}

	if req.Slug != nil && *req.Slug != permission.Slug {
		exists, err := s.permissionRepo.ExistsBySlug(*req.Slug)
		if err != nil {
			logger.Errorf("检查权限标识是否重复失败: req=%+v, err=%v", req, err)
			return bizerrors.NewWithErr(bizerrors.CodeInternalError, "检查权限标识是否重复失败", err)
		}
		if exists {
			return bizerrors.New(bizerrors.CodeResourceAlreadyExists, "权限标识已存在")
		}
		updates["slug"] = *req.Slug
	}

	if req.Category != nil {
		updates["category"] = *req.Category
	}
	if req.Type != nil {
		updates["type"] = *req.Type
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.HttpMethod != nil {
		updates["http_method"] = *req.HttpMethod
	}
	if req.HttpPath != nil {
		updates["http_path"] = *req.HttpPath
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}

	if len(updates) == 0 {
		return nil
	}

	if err := s.permissionRepo.Update(id, updates); err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") ||
			strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return bizerrors.NewDefault(bizerrors.CodeResourceAlreadyExists)
		}
		logger.Errorf("更新权限失败: id=%d, req=%+v, err=%v", id, req, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "更新权限失败", err)
	}
	return nil
}
