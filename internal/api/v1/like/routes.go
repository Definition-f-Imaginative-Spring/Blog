package like

import (
	"Blog/internal/middleware"
	"github.com/gin-gonic/gin"
)

func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	likeGroup := r.Group("/like")
	{
		likeGroup.GET("/count/:article_id", ctrl.GetLikeCount)
	}

	likeAuthedGroup := r.Group("/like")
	likeAuthedGroup.Use(middleware.Auth())
	{
		likeAuthedGroup.POST("/toggle", ctrl.ToggleLike)
		likeAuthedGroup.GET("/status/:article_id", ctrl.IsLiked)
		likeAuthedGroup.POST("/batch/count", ctrl.BatchGetLikeCounts)
		likeAuthedGroup.POST("/batch/status", ctrl.BatchCheckLiked)
	}
}
