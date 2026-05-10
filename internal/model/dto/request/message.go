package request

import "Blog/pkg/response"

type SendMessageRequest struct {
	ReceiverID int64  `json:"receiver_id" binding:"required,min=1"`
	Content    string `json:"content" binding:"required,min=1,max=2000"`
}

type SendSystemMessageRequest struct {
	ReceiverID int64  `json:"receiver_id" binding:"omitempty,min=0"`
	Content    string `json:"content" binding:"required,min=1,max=2000"`
}

type MessageListRequest struct {
	response.PageRequest
	Type    *int   `form:"type" binding:"omitempty,oneof=1 2"`
	IsRead  *int   `form:"is_read" binding:"omitempty,oneof=0 1"`
	Keyword string `form:"keyword" binding:"omitempty,max=100"`
}
