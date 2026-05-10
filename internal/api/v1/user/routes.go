package user

import (
	"Blog/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册用户路由
func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	userGroup := r.Group("/user")
	userGroup.Use(middleware.Auth())
	{
		userGroup.GET("/profile", ctrl.GetProfile)
		userGroup.PUT("/password", ctrl.ChangePassword)
		userGroup.PUT("/email", ctrl.UpdateEmail)
		userGroup.PUT("/username", ctrl.UpdateUsername)
		userGroup.POST("/avatar", ctrl.UploadAvatar)
		userGroup.GET("/menu-permission", ctrl.GetUserMenuPermission)

		adminGroup := userGroup.Group("/admin")
		adminGroup.Use(middleware.Permission(ctrl.roleRepo))
		{
			adminGroup.POST("/users", ctrl.CreateUser)
			adminGroup.DELETE("/users/:id", ctrl.DeleteUser)
			adminGroup.PUT("/users/:id", ctrl.UpdateUser)
			adminGroup.GET("/users", ctrl.ListUsers)
		}
	}

}
