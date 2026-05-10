package permission

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/repository"
	"Blog/internal/service"
	"Blog/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	permissionService service.PermissionService
	roleRepo          repository.RoleRepository
}

// NewController 创建权限控制器
func NewController(permissionService service.PermissionService, roleRepo repository.RoleRepository) *Controller {
	return &Controller{
		permissionService: permissionService,
		roleRepo:          roleRepo,
	}
}

// ListPermissions 分页获取权限列表
func (ctrl *Controller) ListPermissions(c *gin.Context) {
	var req request.PermissionListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	resp, err := ctrl.permissionService.ListPermissions(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, resp)
}

// CreatePermission 创建权限
func (ctrl *Controller) CreatePermission(c *gin.Context) {
	var req request.CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	if err := ctrl.permissionService.CreatePermission(&req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// UpdatePermission 更新权限
func (ctrl *Controller) UpdatePermission(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	var req request.UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求格式错误")
		return
	}

	if err := ctrl.permissionService.UpdatePermission(int(id), &req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// DeletePermission 删除权限
func (ctrl *Controller) DeletePermission(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	if err := ctrl.permissionService.DeletePermission(int(id)); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// GetPermissionsByRole 根据角色获取权限
func (ctrl *Controller) GetPermissionsByRole(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		response.BadRequest(c, "角色标识不能为空")
		return
	}

	perms, err := ctrl.permissionService.GetPermissionsByRole(slug)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, perms)
}
