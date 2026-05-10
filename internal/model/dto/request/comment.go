package request

type CommentListRequest struct {
	ArticleID int  `form:"article_id" binding:"required,min=1"`
	Status    *int `form:"status" binding:"omitempty,oneof=0 1 2"`
}

type CreateCommentRequest struct {
	ArticleID int    `json:"article_id" binding:"required,min=1"`
	Content   string `json:"content" binding:"required,min=1"`
	ParentID  int    `json:"parent_id" binding:"omitempty,min=0"`
	Sort      int    `json:"sort" binding:"omitempty,min=0"`
}

type UpdateCommentRequest struct {
	Content *string `json:"content" binding:"omitempty,min=1"`
	Sort    *int    `json:"sort" binding:"omitempty,min=0"`
}
