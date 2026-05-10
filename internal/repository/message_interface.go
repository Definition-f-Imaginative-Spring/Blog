package repository

import "Blog/internal/model/entity"

type MessageRepository interface {
	Create(message *entity.Message) error
	FindByID(id int) (*entity.Message, error)
	ListByReceiverID(receiverID int64, messageType *int, isRead *int, keyword string, offset, limit int) ([]*entity.Message, int64, error)
	ListBySenderID(senderID int64, messageType *int, isRead *int, keyword string, offset, limit int) ([]*entity.Message, int64, error)
	MarkAsRead(id int, receiverID int64) error
	MarkAllAsRead(receiverID int64) error
	DeleteMessage(id int, userID int64) error
	GetUnreadCount(receiverID int64) (int64, error)
}
