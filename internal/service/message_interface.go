package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/pkg/response"
)

type MessageService interface {
	SendMessage(senderID int64, req *request.SendMessageRequest) (string, error)
	SendSystemMessage(req *request.SendSystemMessageRequest) (string, error)
	GetMessageByID(id int, userID int64) (*entity.Message, error)
	ListReceivedMessages(userID int64, req *request.MessageListRequest) (*response.PageResponse, error)
	ListSentMessages(userID int64, req *request.MessageListRequest) (*response.PageResponse, error)
	MarkAsRead(id int, userID int64) error
	MarkAllAsRead(userID int64) error
	DeleteMessage(id int, userID int64) (string, error)
	GetUnreadCount(userID int64) (int64, error)
}
