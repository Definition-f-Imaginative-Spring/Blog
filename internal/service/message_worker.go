package service

import (
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	"Blog/pkg/logger"
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// StartMessageWorker 启动消息队列消费者
func StartMessageWorker(ctx context.Context, db *gorm.DB, redisRepo repository.RedisRepository) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		if db == nil || redisRepo == nil {
			return
		}

		messageRepo := repository.NewMessageRepository(db)
		userRepo := repository.NewUserRepository(db)

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			res, err := redisRepo.BRPop(ctx, 5*time.Second, messageQueueKey)
			if err != nil {
				if err.Error() == redisNilError {
					continue
				}
				if ctx.Err() != nil {
					return
				}
				logger.Errorf("消息队列消费失败：err=%v", err)
				time.Sleep(500 * time.Millisecond)
				continue
			}
			if len(res) < 2 {
				continue
			}

			raw := res[1]
			var msg messageQueueMessage
			if err := json.Unmarshal([]byte(raw), &msg); err != nil {
				_ = redisRepo.RPush(context.Background(), messageDLQKey, raw)
				logger.Errorf("消息解析失败：err=%v", err)
				continue
			}

			if err := handleMessage(messageRepo, userRepo, &msg); err != nil {
				msg.Attempts++
				if msg.Attempts < 3 {
					payload, mErr := json.Marshal(msg)
					if mErr == nil {
						if rErr := redisRepo.RPush(context.Background(), messageQueueKey, payload); rErr != nil {
							logger.Errorf("消息重试入队失败：msg_id=%s, err=%v", msg.ID, rErr)
						}
					} else {
						if rErr := redisRepo.RPush(context.Background(), messageDLQKey, raw); rErr != nil {
							logger.Errorf("消息转入死信队列失败：msg_id=%s, err=%v", msg.ID, rErr)
						}
					}
				} else {
					if rErr := redisRepo.RPush(context.Background(), messageDLQKey, raw); rErr != nil {
						logger.Errorf("消息转入死信队列失败：msg_id=%s, err=%v", msg.ID, rErr)
					}
				}
				logger.Errorf("消息处理失败：msg_id=%s, op=%s, err=%v", msg.ID, msg.Op, err)
				continue
			}
		}
	}()
	return done
}

func handleMessage(messageRepo repository.MessageRepository, userRepo repository.UserRepository, msg *messageQueueMessage) error {
	switch msg.Op {
	case "send":
		m := &entity.Message{
			Content:     msg.Data.Content,
			SenderID:    msg.Data.SenderID,
			ReceiverID:  msg.Data.ReceiverID,
			MessageType: MessageTypeNormal,
			IsRead:      0,
		}
		return messageRepo.Create(m)

	case "send_system":
		if msg.Data.ReceiverID > 0 {
			m := &entity.Message{
				Content:     msg.Data.Content,
				SenderID:    0,
				ReceiverID:  msg.Data.ReceiverID,
				MessageType: MessageTypeSystem,
				IsRead:      0,
			}
			return messageRepo.Create(m)
		}
		userIDs, err := userRepo.ListAllActiveUserIDs()
		if err != nil {
			logger.Errorf("群发消息获取用户列表失败: msg_id=%s, err=%v", msg.ID, err)
			return err
		}
		for _, uid := range userIDs {
			m := &entity.Message{
				Content:     msg.Data.Content,
				SenderID:    0,
				ReceiverID:  uid,
				MessageType: MessageTypeSystem,
				IsRead:      0,
			}
			if createErr := messageRepo.Create(m); createErr != nil {
				logger.Errorf("群发消息写入失败: receiver_id=%d, err=%v", uid, createErr)
			}
		}
		return nil

	case "delete":
		return messageRepo.DeleteMessage(msg.Data.MessageID, msg.Data.UserID)

	default:
		return nil
	}
}
