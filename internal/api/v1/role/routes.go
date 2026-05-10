package role

import (
	"Blog/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册角色路由
func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	roleGroup := r.Group("/role")
	roleGroup.Use(middleware.Auth())
	roleGroup.Use(middleware.Permission(ctrl.roleRepo))
	{
		//获取所有用户名和标识
		roleGroup.GET("/all", ctrl.GetAllRoles)
		//分页查角色
		roleGroup.GET("/roles", ctrl.ListRoles)
		//根据ID查角色
		roleGroup.GET("/:id", ctrl.GetRoleByID)
		//创建角色
		roleGroup.POST("", ctrl.CreateRole)
		//更新角色
		roleGroup.PUT("/:id", ctrl.UpdateRole)
		//删除角色
		roleGroup.DELETE("/:id", ctrl.DeleteRole)
		//查看角色的权限和菜单
		roleGroup.GET("/:id/permission", ctrl.GetRolePermissionByID)
		//更新权限
		roleGroup.PUT("/:id/permission", ctrl.UpdateRolePermission)
	}
}
