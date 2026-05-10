package article

import (
	"Blog/internal/middleware"

	"github.com/gin-gonic/gin"
)

func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	articleGroup := r.Group("/article")
	articleGroup.Use(middleware.Auth())
	{
		articleGroup.GET("", ctrl.ListArticles)
		articleGroup.GET("/stats", ctrl.GetStats)
		articleGroup.GET("/:id", ctrl.GetArticle)
	}

	articleAuthedGroup := r.Group("/article")
	articleAuthedGroup.Use(middleware.Auth())
	{
		articleAuthedGroup.POST("", ctrl.CreateArticle)
		articleAuthedGroup.POST("/upload/image", ctrl.UploadImage)
	}

	articleManageGroup := r.Group("/article")
	articleManageGroup.Use(middleware.Auth())
	articleManageGroup.Use(middleware.ArticlePermission(ctrl.roleRepo, ctrl.articleRepo))
	{
		articleManageGroup.PUT("/:id", ctrl.UpdateArticle)
		articleManageGroup.DELETE("/:id", ctrl.DeleteArticle)
	}
}
