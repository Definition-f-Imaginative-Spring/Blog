package mapper

import (
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
	"sort"
)

func ConvertToNode(m *entity.Menu) *dto.MenuTreeNode {
	return &dto.MenuTreeNode{
		ID:       m.ID,
		ParentID: m.ParentID,
		Title:    m.Title,
		Type:     m.Type,
		Status:   m.Status,
		Icon:     m.Icon,
		URI:      m.URI,
		Sort:     m.Sort,
		Children: []*dto.MenuTreeNode{},
	}
}

// BuildMenuTreeFromPtr 根据指针得树
func BuildMenuTreeFromPtr(menus []*entity.Menu) []*dto.MenuTreeNode {
	nodeMap := make(map[int]*dto.MenuTreeNode)
	parentChildren := make(map[int][]*dto.MenuTreeNode)
	for _, m := range menus {
		n := ConvertToNode(m)
		nodeMap[m.ID] = n
		if m.ParentID != 0 {
			parentChildren[m.ParentID] = append(parentChildren[m.ParentID], n)
		}
	}
	var roots []*dto.MenuTreeNode
	for id, n := range nodeMap {
		if ch, ok := parentChildren[id]; ok {
			sort.Slice(ch, func(i, j int) bool {
				if ch[i].Sort == ch[j].Sort {
					return ch[i].Title < ch[j].Title
				}
				return ch[i].Sort < ch[j].Sort
			})
			n.Children = ch
		}
		if n.ParentID == 0 || nodeMap[n.ParentID] == nil {
			roots = append(roots, n)
		}
	}
	sort.Slice(roots, func(i, j int) bool {
		if roots[i].Sort == roots[j].Sort {
			return roots[i].Title < roots[j].Title
		}
		return roots[i].Sort < roots[j].Sort
	})
	return roots
}

// BuildMenuTreeFromEntities 根据切片构建树
func BuildMenuTreeFromEntities(menus []entity.Menu) []dto.MenuTreeNode {
	nodeMap := make(map[int]*dto.MenuTreeNode)
	parentChildren := make(map[int][]*dto.MenuTreeNode)
	for _, m := range menus {
		nodeMap[m.ID] = &dto.MenuTreeNode{
			ID:       m.ID,
			ParentID: m.ParentID,
			Title:    m.Title,
			Status:   m.Status,
			Type:     m.Type,
			Icon:     m.Icon,
			URI:      m.URI,
			Sort:     m.Sort,
		}
	}
	for _, n := range nodeMap {
		if n.ParentID != 0 {
			parentChildren[n.ParentID] = append(parentChildren[n.ParentID], n)
		}
	}
	menuNodes := make([]dto.MenuTreeNode, 0)
	for id, n := range nodeMap {
		if ch, ok := parentChildren[id]; ok {
			sort.Slice(ch, func(i, j int) bool {
				if ch[i].Sort == ch[j].Sort {
					return ch[i].Title < ch[j].Title
				}
				return ch[i].Sort < ch[j].Sort
			})
			n.Children = ch
		}
		if n.ParentID == 0 || nodeMap[n.ParentID] == nil {
			menuNodes = append(menuNodes, *n)
		}
	}
	sort.Slice(menuNodes, func(i, j int) bool {
		if menuNodes[i].Sort == menuNodes[j].Sort {
			return menuNodes[i].Title < menuNodes[j].Title
		}
		return menuNodes[i].Sort < menuNodes[j].Sort
	})
	return menuNodes
}
