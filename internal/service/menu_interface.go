package service

import (
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
)

type MenuService interface {
	// PageList 分页查询菜单列表
	PageList(req *request.MenuPageQueryRequest) ([]*dto.MenuTreeNode, int64, error)

	// CreateMenu 创建菜单
	CreateMenu(req *request.CreateMenuRequest) error

	// UpdateMenu 更新菜单
	UpdateMenu(req *request.UpdateMenuRequest) error

	// DeleteMenu 根据ID删除菜单
	DeleteMenu(id int) error

	// GetMenuByID 根据ID获取菜单详情
	GetMenuByID(id int) (*entity.Menu, error)

	// BuildMenuTree 构建菜单树结构
	BuildMenuTree(menus []*entity.Menu) ([]*dto.MenuTreeNode, error)
}
