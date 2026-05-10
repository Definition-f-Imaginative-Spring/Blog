package responses

import "time"

type CommentUserBrief struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
}

type CommentResponse struct {
	ID        int                `json:"id"`
	Content   string             `json:"content"`
	Sort      int                `json:"sort"`
	ParentID  int                `json:"parent_id"`
	ArticleID int                `json:"article_id"`
	Status    int                `json:"status"`
	UserID    int                `json:"user_id"`
	User      *CommentUserBrief  `json:"user,omitempty"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
	Children  []*CommentResponse `json:"children,omitempty"`
}
