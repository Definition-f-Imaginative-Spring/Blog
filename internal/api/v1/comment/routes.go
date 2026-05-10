package comment

import (
	"Blog/internal/middleware"

	"github.com/gin-gonic/gin"
)

func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	commentGroup := r.Group("/comment")
	{
		commentGroup.GET("", ctrl.ListByArticle)
		commentGroup.GET("/count", ctrl.CountByArticle)
		commentGroup.GET("/:id", ctrl.GetComment)
	}

	commentAuthedGroup := r.Group("/comment")
	commentAuthedGroup.Use(middleware.Auth())
	{
		commentAuthedGroup.POST("", ctrl.CreateComment)

	}
	commentPrivateGroup := r.Group("/comment")
	commentPrivateGroup.Use(middleware.Auth())
	commentPrivateGroup.Use(middleware.CommentPermission(ctrl.roleRepo, ctrl.commentRepo))
	{
		commentPrivateGroup.PUT("/:id", ctrl.UpdateComment)
		commentPrivateGroup.DELETE("/:id", ctrl.DeleteComment)
	}
}
