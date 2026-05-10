package permission

import (
	"Blog/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册权限路由
func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	permissionGroup := r.Group("/permission")
	permissionGroup.Use(middleware.Auth())
	permissionGroup.Use(middleware.Permission(ctrl.roleRepo))
	{
		//分页查权限
		permissionGroup.GET("", ctrl.ListPermissions)
		//创建权限
		permissionGroup.POST("", ctrl.CreatePermission)
		//更新权限
		permissionGroup.PUT("/:id", ctrl.UpdatePermission)
		//删除权限
		permissionGroup.DELETE("/:id", ctrl.DeletePermission)
		//根据角色SLUG获取权限
		permissionGroup.GET("/role/:slug", ctrl.GetPermissionsByRole)
	}
}
