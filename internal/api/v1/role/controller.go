package role

import (
	"Blog/internal/model/dto/request"
	resp "Blog/internal/model/dto/response"
	"Blog/internal/repository"
	"Blog/internal/service"
	"Blog/pkg/response"
	"github.com/gin-gonic/gin"
	"strconv"
)

type Controller struct {
	roleService service.RoleService
	roleRepo    repository.RoleRepository
}

// NewController 创建角色控制器
func NewController(roleService service.RoleService, roleRepo repository.RoleRepository) *Controller {
	return &Controller{
		roleService: roleService,
		roleRepo:    roleRepo,
	}
}

// GetAllRoles 获取所有角色
func (ctrl *Controller) GetAllRoles(c *gin.Context) {
	roles, err := ctrl.roleService.GetAllRoles()
	if err != nil {
		response.BizError(c, err)
		return
	}
	// 转换为简化响应格式
	simpleRoles := make([]resp.RoleSimpleResponse, len(roles))
	for i, role := range roles {
		simpleRoles[i] = resp.RoleSimpleResponse{
			ID:     role.ID,
			Name:   role.Name,
			Slug:   role.Slug,
			Status: role.Status,
		}
	}
	response.Success(c, simpleRoles)
}

// ListRoles 分页获取角色列表
func (ctrl *Controller) ListRoles(c *gin.Context) {
	var req request.RoleListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	respo, err := ctrl.roleService.ListRoles(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, respo)
}

// GetRoleByID 根据ID获取角色详情
func (ctrl *Controller) GetRoleByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	role, err := ctrl.roleService.GetRoleByID(int(id))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, role)
}

// CreateRole 创建角色
func (ctrl *Controller) CreateRole(c *gin.Context) {
	var req request.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	if err := ctrl.roleService.CreateRole(&req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// UpdateRole 更新角色
func (ctrl *Controller) UpdateRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	var req request.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求格式错误")
		return
	}

	if err := ctrl.roleService.UpdateRole(int(id), &req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// DeleteRole 删除角色
func (ctrl *Controller) DeleteRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	if err := ctrl.roleService.DeleteRole(int(id)); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// GetRolePermissionByID 获取角色权限与菜单分配信息
func (ctrl *Controller) GetRolePermissionByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	respo, err := ctrl.roleService.GetRolePermissionByID(int(id))
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, respo)
}

// UpdateRolePermission 更新角色权限和菜单
func (ctrl *Controller) UpdateRolePermission(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	var req request.UpdateRolePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求格式错误")
		return
	}

	if err := ctrl.roleService.UpdateRolePermission(int(id), &req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}
