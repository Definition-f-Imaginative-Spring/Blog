package repository

import (
	"Blog/internal/model/entity"
	"errors"
	"gorm.io/gorm"
)

type messageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) Create(message *entity.Message) error {
	return r.db.Create(message).Error
}

func (r *messageRepository) FindByID(id int) (*entity.Message, error) {
	var message entity.Message
	err := r.db.Preload("Sender").Preload("Receiver").First(&message, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &message, err
}

func (r *messageRepository) ListByReceiverID(receiverID int64, messageType *int, isRead *int, keyword string, offset, limit int) ([]*entity.Message, int64, error) {
	var (
		messages []*entity.Message
		total    int64
		tx       = r.db.Model(&entity.Message{}).Where("receiver_id = ?", receiverID)
	)
	if messageType != nil {
		tx = tx.Where("message_type = ?", *messageType)
	}
	if isRead != nil {
		tx = tx.Where("is_read = ?", *isRead)
	}
	if keyword != "" {
		tx = tx.Where("content LIKE ?", "%"+keyword+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Preload("Sender").Order("id DESC").Offset(offset).Limit(limit).Find(&messages).Error
	return messages, total, err
}

func (r *messageRepository) ListBySenderID(senderID int64, messageType *int, isRead *int, keyword string, offset, limit int) ([]*entity.Message, int64, error) {
	var (
		messages []*entity.Message
		total    int64
		tx       = r.db.Model(&entity.Message{}).Where("sender_id = ?", senderID)
	)
	if messageType != nil {
		tx = tx.Where("message_type = ?", *messageType)
	}
	if isRead != nil {
		tx = tx.Where("is_read = ?", *isRead)
	}
	if keyword != "" {
		tx = tx.Where("content LIKE ?", "%"+keyword+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Preload("Receiver").Order("id DESC").Offset(offset).Limit(limit).Find(&messages).Error
	return messages, total, err
}

func (r *messageRepository) MarkAsRead(id int, receiverID int64) error {
	return r.db.Model(&entity.Message{}).Where("id = ? AND receiver_id = ? AND is_read = 0", id, receiverID).Update("is_read", 1).Error
}

func (r *messageRepository) MarkAllAsRead(receiverID int64) error {
	return r.db.Model(&entity.Message{}).Where("receiver_id = ? AND is_read = 0", receiverID).Update("is_read", 1).Error
}

func (r *messageRepository) DeleteMessage(id int, userID int64) error {
	result := r.db.Where("id = ? AND (sender_id = ? OR receiver_id = ?)", id, userID, userID).Delete(&entity.Message{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *messageRepository) GetUnreadCount(receiverID int64) (int64, error) {
	var count int64
	err := r.db.Model(&entity.Message{}).Where("receiver_id = ? AND is_read = 0", receiverID).Count(&count).Error
	return count, err
}
