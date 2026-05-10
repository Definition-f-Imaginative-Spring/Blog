package message

import (
	"Blog/internal/middleware"
	"github.com/gin-gonic/gin"
)

func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	messageGroup := r.Group("/message")
	messageGroup.Use(middleware.Auth())
	{
		messageGroup.POST("", ctrl.SendMessage)
		messageGroup.GET("/received", ctrl.ListReceivedMessages)
		messageGroup.GET("/sent", ctrl.ListSentMessages)
		messageGroup.GET("/unread-count", ctrl.GetUnreadCount)
		messageGroup.GET("/:id", ctrl.GetMessage)
		messageGroup.PUT("/:id/read", ctrl.MarkAsRead)
		messageGroup.PUT("/read-all", ctrl.MarkAllAsRead)
		messageGroup.DELETE("/:id", ctrl.DeleteMessage)

		systemGroup := messageGroup.Group("/system")
		systemGroup.Use(middleware.Permission(ctrl.roleRepo))
		{
			systemGroup.POST("", ctrl.SendSystemMessage)
		}
	}
}
