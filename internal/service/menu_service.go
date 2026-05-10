package service

import (
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
	"Blog/internal/model/mapper"
	"Blog/internal/repository"
	"Blog/pkg/errors"
	"strings"
)

type menuService struct {
	menuRepo repository.MenuRepository
}

func NewMenuService(menuRepo repository.MenuRepository) MenuService {
	return &menuService{menuRepo: menuRepo}
}

// GetMenuByID 根据ID得菜单
func (s *menuService) GetMenuByID(id int) (*entity.Menu, error) {
	return s.menuRepo.GetMenuByID(id)
}

// PageList 分页查菜单
func (s *menuService) PageList(req *request.MenuPageQueryRequest) ([]*dto.MenuTreeNode, int64, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 || req.Size > 100 {
		req.Size = 10
	}

	offset := (req.Page - 1) * req.Size

	parents, children, total, err := s.menuRepo.PageList(offset, req.Size, req.Title, req.Status)
	if err != nil {
		return nil, 0, err
	}

	childMap := make(map[int][]*dto.MenuTreeNode)

	for _, c := range children {
		node := mapper.ConvertToNode(c)
		if c.ParentID != 0 {
			childMap[c.ParentID] = append(childMap[c.ParentID], node)
		}
	}

	var result []*dto.MenuTreeNode
	for _, p := range parents {
		parentNode := mapper.ConvertToNode(p)
		parentNode.Children = childMap[p.ID]
		result = append(result, parentNode)
	}

	return result, total, nil
}

// CreateMenu 创建菜单
func (s *menuService) CreateMenu(req *request.CreateMenuRequest) error {
	// 基础校验
	if req.Title == "" || req.URI == "" || req.Type == "" {
		return errors.New(errors.CodeMissingParam, "缺少必要参数")
	}

	// 唯一性校验
	exists, err := s.menuRepo.ExistsByTitle(req.Title)
	if err != nil {
		return errors.NewWithErr(errors.CodeInternalError, "检查菜单标题是否重复失败", err)
	} else if exists {
		return errors.New(errors.CodeResourceAlreadyExists, "菜单标题已存在")
	}

	exists, err = s.menuRepo.ExistsByURI(req.URI)
	if err != nil {
		return errors.NewWithErr(errors.CodeInternalError, "检查菜单路由是否重复失败", err)
	} else if exists {
		return errors.New(errors.CodeResourceAlreadyExists, "菜单路由已存在")
	}

	// 计算父级与类型
	parentID := 0
	if req.ParentID != nil {
		parentID = *req.ParentID
	}

	if req.Type == "catalogue" {
		parentID = 0
	}

	if parentID != 0 {
		req.Type = "menu"
	}

	menu := &entity.Menu{
		Title:    req.Title,
		Type:     req.Type,
		Status:   req.Status,
		Icon:     req.Icon,
		URI:      req.URI,
		Sort:     req.Sort,
		ParentID: parentID,
	}

	err = s.menuRepo.Create(menu)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") ||
			strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return errors.NewDefault(errors.CodeResourceAlreadyExists)
		}
		return errors.NewWithErr(errors.CodeInternalError, "创建菜单失败!", err)
	}

	return nil
}

// UpdateMenu 更新菜单
func (s *menuService) UpdateMenu(req *request.UpdateMenuRequest) error {
	menu, err := s.menuRepo.GetMenuByID(req.ID)
	if err != nil {
		return err
	}
	if menu == nil {
		return errors.NewDefault(errors.CodeResourceNotFound)
	}

	updates := make(map[string]interface{})

	if req.Title != nil && *req.Title != menu.Title {
		exists, err := s.menuRepo.ExistsByTitle(*req.Title)
		if err != nil {
			return errors.NewWithErr(errors.CodeInternalError, "检查菜单标题是否重复失败", err)
		}
		if exists {
			return errors.New(errors.CodeResourceAlreadyExists, "菜单标题已存在")
		}
		updates["title"] = *req.Title
	}
	if req.URI != nil && *req.URI != menu.URI {
		exists, err := s.menuRepo.ExistsByURI(*req.URI)
		if err != nil {
			return errors.NewWithErr(errors.CodeInternalError, "检查菜单路由是否重复失败", err)
		}
		if exists {
			return errors.New(errors.CodeResourceAlreadyExists, "菜单路由已存在")
		}
		updates["uri"] = *req.URI
	}
	if req.Icon != nil {
		updates["icon"] = *req.Icon
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}

	if req.Type != nil {
		if *req.Type == "catalogue" {
			updates["type"] = "catalogue"
			updates["parent_id"] = 0
		} else if *req.Type == "menu" {
			updates["type"] = "menu"
			if req.ParentID != nil && *req.ParentID != 0 {
				if *req.ParentID == req.ID {
					return errors.New(errors.CodeInvalidParam, "父级不能为自身")
				}
				updates["parent_id"] = *req.ParentID
			}
		}
	} else {
		if req.ParentID != nil && *req.ParentID != 0 {
			if *req.ParentID == req.ID {
				return errors.New(errors.CodeInvalidParam, "父级不能为自身")
			}
			updates["parent_id"] = *req.ParentID
			if menu.Type != "menu" {
				updates["type"] = "menu"
			}
		}
	}

	if len(updates) == 0 {
		return nil
	}

	if err := s.menuRepo.Update(req.ID, updates); err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") ||
			strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return errors.NewDefault(errors.CodeResourceAlreadyExists)
		}
		return errors.NewWithErr(errors.CodeInternalError, "更新菜单失败!", err)
	}
	return nil
}

// DeleteMenu 删除菜单
func (s *menuService) DeleteMenu(id int) error {
	m, err := s.menuRepo.GetMenuByID(id)
	if err != nil {
		return err
	}
	if m == nil {
		return errors.NewDefault(errors.CodeResourceNotFound)
	}

	_, all, _, err := s.menuRepo.PageList(0, 1, "", nil)
	if err != nil {
		return errors.NewWithErr(errors.CodeInternalError, "查询菜单失败", err)
	}
	childrenMap := make(map[int][]int)
	for _, item := range all {
		if item.ParentID != 0 {
			childrenMap[item.ParentID] = append(childrenMap[item.ParentID], item.ID)
		}
	}
	var ids []int
	stack := []int{id}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		ids = append(ids, n)
		if ch, ok := childrenMap[n]; ok {
			stack = append(stack, ch...)
		}
	}
	if err := s.menuRepo.BatchDelete(ids); err != nil {
		return errors.NewWithErr(errors.CodeInternalError, "删除菜单失败", err)
	}
	return nil
}

// BuildMenuTree 构建菜单树
func (s *menuService) BuildMenuTree(menus []*entity.Menu) ([]*dto.MenuTreeNode, error) {
	return mapper.BuildMenuTreeFromPtr(menus), nil
}
