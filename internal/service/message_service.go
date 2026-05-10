package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	bizerrors "Blog/pkg/errors"
	"Blog/pkg/logger"
	"Blog/pkg/response"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const (
	messageQueueKey = "mq:message:ops"
	messageDLQKey   = "mq:message:dlq"

	MessageTypeNormal = 1
	MessageTypeSystem = 2
)

type messageService struct {
	messageRepo repository.MessageRepository
	userRepo    repository.UserRepository
	redisRepo   repository.RedisRepository
}

func NewMessageService(
	messageRepo repository.MessageRepository,
	userRepo repository.UserRepository,
	redisRepo repository.RedisRepository,
) MessageService {
	return &messageService{
		messageRepo: messageRepo,
		userRepo:    userRepo,
		redisRepo:   redisRepo,
	}
}

type messageQueueMessage struct {
	ID       string                  `json:"id"`
	Version  int                     `json:"version"`
	Op       string                  `json:"op"`
	Attempts int                     `json:"attempts"`
	At       int64                   `json:"at"`
	Data     messageQueueMessageData `json:"data"`
}

type messageQueueMessageData struct {
	SenderID    int64  `json:"sender_id"`
	ReceiverID  int64  `json:"receiver_id"`
	Content     string `json:"content"`
	MessageType int    `json:"message_type"`
	MessageID   int    `json:"message_id"`
	UserID      int64  `json:"user_id"`
}

// SendMessage 发送消息
func (s *messageService) SendMessage(senderID int64, req *request.SendMessageRequest) (string, error) {
	if senderID <= 0 {
		return "", bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}
	if req.ReceiverID <= 0 || req.Content == "" {
		return "", bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}
	if req.ReceiverID == senderID {
		return "", bizerrors.New(bizerrors.CodeInvalidParam, "不能给自己发消息")
	}
	if s.redisRepo == nil {
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "消息队列不可用", fmt.Errorf("redis 未初始化"))
	}

	receiver, err := s.userRepo.FindByID(int(req.ReceiverID))
	if err != nil {
		logger.Errorf("查找接收者失败: receiver_id=%d, err=%v", req.ReceiverID, err)
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找接收者失败", err)
	}
	if receiver == nil {
		return "", bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	msgID := fmt.Sprintf("%d-%d", senderID, time.Now().UnixNano())
	msg := messageQueueMessage{
		ID:      msgID,
		Version: 1,
		Op:      "send",
		At:      time.Now().Unix(),
		Data: messageQueueMessageData{
			SenderID:    senderID,
			ReceiverID:  req.ReceiverID,
			Content:     req.Content,
			MessageType: MessageTypeNormal,
		},
	}

	if err := s.enqueue(msg); err != nil {
		return "", err
	}
	return msgID, nil
}

func (s *messageService) SendSystemMessage(req *request.SendSystemMessageRequest) (string, error) {
	if req.Content == "" {
		return "", bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}
	if s.redisRepo == nil {
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "消息队列不可用", fmt.Errorf("redis 未初始化"))
	}

	msgID := fmt.Sprintf("sys-%d", time.Now().UnixNano())
	msg := messageQueueMessage{
		ID:      msgID,
		Version: 1,
		Op:      "send_system",
		At:      time.Now().Unix(),
		Data: messageQueueMessageData{
			SenderID:    0,
			ReceiverID:  req.ReceiverID,
			Content:     req.Content,
			MessageType: MessageTypeSystem,
		},
	}

	if err := s.enqueue(msg); err != nil {
		return "", err
	}
	return msgID, nil
}

func (s *messageService) GetMessageByID(id int, userID int64) (*entity.Message, error) {
	if id <= 0 {
		return nil, bizerrors.New(bizerrors.CodeInvalidParam, "参数错误")
	}
	if userID <= 0 {
		return nil, bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}

	msg, err := s.messageRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找消息失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找消息失败", err)
	}
	if msg == nil {
		return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}
	if msg.SenderID != userID && msg.ReceiverID != userID {
		return nil, bizerrors.New(bizerrors.CodeForbidden, "无权限查看该消息")
	}

	return msg, nil
}

func (s *messageService) ListReceivedMessages(userID int64, req *request.MessageListRequest) (*response.PageResponse, error) {
	if userID <= 0 {
		return nil, bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	size := req.Size
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	offset := (page - 1) * size

	messages, total, err := s.messageRepo.ListByReceiverID(userID, req.Type, req.IsRead, req.Keyword, offset, size)
	if err != nil {
		logger.Errorf("获取收到的消息列表失败: user_id=%d, err=%v", userID, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取消息列表失败", err)
	}

	return response.NewPageResponse(messages, total, page, size), nil
}

func (s *messageService) ListSentMessages(userID int64, req *request.MessageListRequest) (*response.PageResponse, error) {
	if userID <= 0 {
		return nil, bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	size := req.Size
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	offset := (page - 1) * size

	messages, total, err := s.messageRepo.ListBySenderID(userID, req.Type, req.IsRead, req.Keyword, offset, size)
	if err != nil {
		logger.Errorf("获取发送的消息列表失败: user_id=%d, err=%v", userID, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取消息列表失败", err)
	}

	return response.NewPageResponse(messages, total, page, size), nil
}

func (s *messageService) MarkAsRead(id int, userID int64) error {
	if id <= 0 {
		return bizerrors.New(bizerrors.CodeInvalidParam, "参数错误")
	}
	if userID <= 0 {
		return bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}

	err := s.messageRepo.MarkAsRead(id, userID)
	if err != nil {
		logger.Errorf("标记消息已读失败: id=%d, user_id=%d, err=%v", id, userID, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "标记已读失败", err)
	}
	return nil
}

func (s *messageService) MarkAllAsRead(userID int64) error {
	if userID <= 0 {
		return bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}

	err := s.messageRepo.MarkAllAsRead(userID)
	if err != nil {
		logger.Errorf("标记所有消息已读失败: user_id=%d, err=%v", userID, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "标记已读失败", err)
	}
	return nil
}

func (s *messageService) DeleteMessage(id int, userID int64) (string, error) {
	if id <= 0 {
		return "", bizerrors.New(bizerrors.CodeInvalidParam, "参数错误")
	}
	if userID <= 0 {
		return "", bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}
	if s.redisRepo == nil {
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "消息队列不可用", fmt.Errorf("redis 未初始化"))
	}

	msg, err := s.messageRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找消息失败: id=%d, err=%v", id, err)
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找消息失败", err)
	}
	if msg == nil {
		return "", bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}
	if msg.SenderID != userID && msg.ReceiverID != userID {
		return "", bizerrors.New(bizerrors.CodeForbidden, "无权删除该消息")
	}

	msgID := fmt.Sprintf("%d-del-%d", userID, time.Now().UnixNano())
	queueMsg := messageQueueMessage{
		ID:      msgID,
		Version: 1,
		Op:      "delete",
		At:      time.Now().Unix(),
		Data: messageQueueMessageData{
			MessageID: id,
			UserID:    userID,
		},
	}

	if err := s.enqueue(queueMsg); err != nil {
		return "", err
	}
	return msgID, nil
}

func (s *messageService) GetUnreadCount(userID int64) (int64, error) {
	if userID <= 0 {
		return 0, bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}

	count, err := s.messageRepo.GetUnreadCount(userID)
	if err != nil {
		logger.Errorf("获取未读消息数失败: user_id=%d, err=%v", userID, err)
		return 0, bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取未读消息数失败", err)
	}
	return count, nil
}

func (s *messageService) enqueue(msg messageQueueMessage) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	payload, err := json.Marshal(msg)
	if err != nil {
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "消息序列化失败", err)
	}
	if err := s.redisRepo.RPush(ctx, messageQueueKey, payload); err != nil {
		logger.Errorf("消息入队失败：msg_id=%s, err=%v", msg.ID, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "消息入队失败", err)
	}
	return nil
}
