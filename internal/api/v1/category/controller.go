package category

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/service"
	"Blog/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	categoryService service.CategoryService
}

func NewController(categoryService service.CategoryService) *Controller {
	return &Controller{categoryService: categoryService}
}

func (ctrl *Controller) ListCategories(c *gin.Context) {
	var req request.CategoryListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	pageResp, err := ctrl.categoryService.ListCategories(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, pageResp)
}

func (ctrl *Controller) GetCategoryByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	category, err := ctrl.categoryService.GetCategoryByID(int(id))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, category)
}

func (ctrl *Controller) CreateCategory(c *gin.Context) {
	var req request.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	category, err := ctrl.categoryService.CreateCategory(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, category)
}

func (ctrl *Controller) UpdateCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	var req request.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	category, err := ctrl.categoryService.UpdateCategory(int(id), &req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, category)
}

func (ctrl *Controller) DeleteCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	if err := ctrl.categoryService.DeleteCategory(int(id)); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

func (ctrl *Controller) FindAllCategories(c *gin.Context) {
	categories, err := ctrl.categoryService.FindAllCategories()
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, categories)
}
