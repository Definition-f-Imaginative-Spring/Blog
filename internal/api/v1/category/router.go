package category

import (
	"Blog/internal/middleware"
	"github.com/gin-gonic/gin"
)

func (ctrl *Controller) RegisterRoutes(r *gin.RouterGroup) {
	categoryGroup := r.Group("/category")
	categoryGroup.Use(middleware.Auth())
	{
		categoryGroup.GET("", ctrl.ListCategories)
		categoryGroup.GET("/all", ctrl.FindAllCategories)
		categoryGroup.GET("/:id", ctrl.GetCategoryByID)
		categoryGroup.POST("", ctrl.CreateCategory)
		categoryGroup.PUT("/:id", ctrl.UpdateCategory)
		categoryGroup.DELETE("/:id", ctrl.DeleteCategory)
	}
}
