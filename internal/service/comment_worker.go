package service

import (
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	"Blog/pkg/logger"
	"context"
	"encoding/json"
	"gorm.io/gorm"
	"time"
)

// redisNilError Redis 返回 nil 时的错误字符串
const redisNilError = "redis: nil"

func StartCommentWorker(ctx context.Context, db *gorm.DB, redisRepo repository.RedisRepository) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		if db == nil || redisRepo == nil {
			return
		}

		commentRepo := repository.NewCommentRepository(db)

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			res, err := redisRepo.BRPop(ctx, 5*time.Second, commentQueueKey)
			if err != nil {
				if err.Error() == redisNilError {
					continue
				}
				if ctx.Err() != nil {
					return
				}
				logger.Errorf("评论队列消费失败：err=%v", err)
				time.Sleep(500 * time.Millisecond)
				continue
			}
			if len(res) < 2 {
				continue
			}

			raw := res[1]
			var msg commentQueueMessage
			if err := json.Unmarshal([]byte(raw), &msg); err != nil {
				_ = redisRepo.RPush(context.Background(), commentDLQKey, raw)
				logger.Errorf("评论消息解析失败：err=%v", err)
				continue
			}

			if err := handleCommentMessage(commentRepo, &msg); err != nil {
				msg.Attempts++
				if msg.Attempts < 3 {
					payload, mErr := json.Marshal(msg)
					if mErr == nil {
						err = redisRepo.RPush(context.Background(), commentQueueKey, payload)
						if err != nil {
							logger.Info("重新塞入消息队列失败")
						}

					} else {
						err = redisRepo.RPush(context.Background(), commentDLQKey, raw)
						if err != nil {
							logger.Info("塞入失败消息队列失败")
						}
					}
				} else {
					err = redisRepo.RPush(context.Background(), commentDLQKey, raw)
					if err != nil {
						logger.Info("塞入失败消息队列失败")
					}
				}
				logger.Errorf("评论消息处理失败：msg_id=%s, op=%s, err=%v", msg.ID, msg.Op, err)
				continue
			}
		}
	}()
	return done
}

func handleCommentMessage(commentRepo repository.CommentRepository, msg *commentQueueMessage) error {
	switch msg.Op {
	case "create":
		c := &entity.Comment{
			Content:   msg.Data.Content,
			Sort:      msg.Data.Sort,
			ParentID:  msg.Data.ParentID,
			ArticleID: msg.Data.ArticleID,
			Status:    msg.Data.Status,
			UserID:    msg.Data.UserID,
		}
		return commentRepo.Create(c)
	case "update":
		comment, err := commentRepo.FindByID(msg.Data.CommentID)
		if err != nil {
			logger.Info("查找评论失败")
			return err
		}
		if comment == nil {
			return nil
		}
		if msg.Data.HasContent {
			comment.Content = msg.Data.Content
		}
		if msg.Data.HasSort {
			comment.Sort = msg.Data.NewSort
		}
		return commentRepo.Update(comment)
	case "delete":
		return commentRepo.Delete(msg.Data.CommentID)
	default:
		return nil
	}
}
