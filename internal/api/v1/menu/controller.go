package menu

import (
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/repository"
	"Blog/internal/service"
	"Blog/pkg/response"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	menuService service.MenuService
	roleRepo    repository.RoleRepository
}

// NewController 创建菜单控制器
func NewController(menuService service.MenuService, roleRepo repository.RoleRepository) *Controller {
	return &Controller{
		menuService: menuService,
		roleRepo:    roleRepo,
	}
}

// PageList 分页查询菜单列表
func (ctrl *Controller) PageList(c *gin.Context) {
	var req request.MenuPageQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	list, total, err := ctrl.menuService.PageList(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, dto.MenuPageResponse{
		List:  list,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	})
}

// CreateMenu 创建菜单
func (ctrl *Controller) CreateMenu(c *gin.Context) {
	var req request.CreateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println(err)
		response.BadRequest(c, "数据格式有误")
		return
	}

	if err := ctrl.menuService.CreateMenu(&req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// UpdateMenu 更新菜单
func (ctrl *Controller) UpdateMenu(c *gin.Context) {
	var req request.UpdateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求格式错误")
		return
	}

	if err := ctrl.menuService.UpdateMenu(&req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// DeleteMenu 删除菜单
func (ctrl *Controller) DeleteMenu(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	if err := ctrl.menuService.DeleteMenu(int(id)); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// GetMenuByID 获取菜单详情
func (ctrl *Controller) GetMenuByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	menu, err := ctrl.menuService.GetMenuByID(int(id))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, menu)
}
