package tag

import (
	"Blog/internal/middleware"
	"github.com/gin-gonic/gin"
)

func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	tagGroup := r.Group("/tag")
	tagGroup.Use(middleware.Auth())
	{
		tagGroup.GET("", ctrl.ListTags)
		tagGroup.GET("/all", ctrl.FindAllTags)
		tagGroup.GET("/:id", ctrl.GetTagByID)
		tagGroup.POST("", ctrl.CreateTag)
		tagGroup.PUT("/:id", ctrl.UpdateTag)
		tagGroup.DELETE("/:id", ctrl.DeleteTag)
	}
}
