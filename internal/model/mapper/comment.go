package mapper

import (
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
)

func CommentToResponse(cmt *entity.Comment) *dto.CommentResponse {
	if cmt == nil {
		return nil
	}
	out := &dto.CommentResponse{
		ID:        cmt.ID,
		Content:   cmt.Content,
		Sort:      cmt.Sort,
		ParentID:  cmt.ParentID,
		ArticleID: cmt.ArticleID,
		Status:    cmt.Status,
		UserID:    cmt.UserID,
		CreatedAt: cmt.CreatedAt,
		UpdatedAt: cmt.UpdatedAt,
	}
	if cmt.User.ID > 0 {
		out.User = &dto.CommentUserBrief{
			ID:       cmt.User.ID,
			Username: cmt.User.Username,
			Avatar:   cmt.User.Avatar,
		}
	}
	return out
}

func CommentsToResponse(list []*entity.Comment) []*dto.CommentResponse {
	respList := make([]*dto.CommentResponse, 0)
	nodeMap := make(map[int]*dto.CommentResponse)

	// 第一遍：将所有 entity 转换为 response，并放入 map
	for _, item := range list {
		nodeMap[item.ID] = CommentToResponse(item)
	}

	// 第二遍：构建树结构
	for _, item := range list {
		node := nodeMap[item.ID]
		if item.ParentID == 0 {
			respList = append(respList, node)
		} else {
			if parent, exists := nodeMap[item.ParentID]; exists {
				if parent.Children == nil {
					parent.Children = make([]*dto.CommentResponse, 0)
				}
				parent.Children = append(parent.Children, node)
			} else {
				// 若找不到父节点，视为顶层节点
				respList = append(respList, node)
			}
		}
	}
	return respList
}
