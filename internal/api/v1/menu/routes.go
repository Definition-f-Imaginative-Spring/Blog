package menu

import (
	"Blog/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册菜单路由
func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	menuGroup := r.Group("/menu")
	menuGroup.Use(middleware.Auth())
	menuGroup.Use(middleware.Permission(ctrl.roleRepo))
	{
		//分页查菜单
		menuGroup.GET("", ctrl.PageList)
		//创建菜单
		menuGroup.POST("", ctrl.CreateMenu)
		//更新菜单
		menuGroup.PUT("", ctrl.UpdateMenu)
		//删除菜单
		menuGroup.DELETE("/:id", ctrl.DeleteMenu)
		//根据ID获取菜单
		menuGroup.GET("/:id", ctrl.GetMenuByID)
	}
}
