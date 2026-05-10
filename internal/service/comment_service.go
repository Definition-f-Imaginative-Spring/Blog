package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	bizerrors "Blog/pkg/errors"
	"Blog/pkg/logger"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const (
	commentQueueKey = "mq:comment:ops"
	commentDLQKey   = "mq:comment:dlq"
)

type commentService struct {
	commentRepo repository.CommentRepository
	articleRepo repository.ArticleRepository
	redisRepo   repository.RedisRepository
}

func NewCommentService(
	commentRepo repository.CommentRepository,
	articleRepo repository.ArticleRepository,
	redisRepo repository.RedisRepository,
) CommentService {
	return &commentService{
		commentRepo: commentRepo,
		articleRepo: articleRepo,
		redisRepo:   redisRepo,
	}
}

type commentQueueMessage struct {
	ID       string                  `json:"id"`
	Version  int                     `json:"version"`
	Op       string                  `json:"op"`
	Attempts int                     `json:"attempts"`
	At       int64                   `json:"at"`
	Data     commentQueueMessageData `json:"data"`
}

type commentQueueMessageData struct {
	CommentID int `json:"comment_id"`
	UserID    int `json:"user_id"`
	ArticleID int `json:"article_id"`
	ParentID  int `json:"parent_id"`
	Sort      int `json:"sort"`
	Status    int `json:"status"`

	HasContent bool   `json:"has_content"`
	Content    string `json:"content"`
	HasSort    bool   `json:"has_sort"`
	NewSort    int    `json:"new_sort"`
}

// CreateComment 创建评论
func (s *commentService) CreateComment(userID int, req *request.CreateCommentRequest) (string, error) {
	if req.ArticleID <= 0 || req.Content == "" {
		return "", bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}
	if userID <= 0 {
		return "", bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}
	if s.redisRepo == nil {
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "消息队列不可用", fmt.Errorf("redis 未初始化"))
	}

	article, err := s.articleRepo.FindByID(req.ArticleID)
	if err != nil {
		logger.Errorf("查找文章失败: article_id=%d, err=%v", req.ArticleID, err)
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找文章失败", err)
	}
	if article == nil {
		return "", bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if req.ParentID > 0 {
		parent, err := s.commentRepo.FindByID(req.ParentID)
		if err != nil {
			logger.Errorf("查找父评论失败: parent_id=%d, err=%v", req.ParentID, err)
			return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找父评论失败", err)
		}
		if parent == nil || parent.ArticleID != req.ArticleID {
			return "", bizerrors.New(bizerrors.CodeInvalidParam, "parent_id 参数错误")
		}
	}

	msgID := fmt.Sprintf("%d-%d", userID, time.Now().UnixNano())
	msg := commentQueueMessage{
		ID:      msgID,
		Version: 1,
		Op:      "create",
		At:      time.Now().Unix(),
		Data: commentQueueMessageData{
			UserID:     userID,
			ArticleID:  req.ArticleID,
			ParentID:   req.ParentID,
			Sort:       req.Sort,
			Status:     1,
			HasContent: true,
			Content:    req.Content,
		},
	}

	if err := s.enqueue(msg); err != nil {
		return "", err
	}
	return msgID, nil
}

// UpdateComment 更新评论
func (s *commentService) UpdateComment(userID int, id int, req *request.UpdateCommentRequest) (string, error) {
	if id <= 0 {
		return "", bizerrors.New(bizerrors.CodeInvalidParam, "参数错误")
	}
	if userID <= 0 {
		return "", bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}
	if s.redisRepo == nil {
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "消息队列不可用", fmt.Errorf("redis 未初始化"))
	}

	comment, err := s.commentRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找评论失败: id=%d, err=%v", id, err)
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找评论失败", err)
	}
	if comment == nil {
		return "", bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if req.Content == nil && req.Sort == nil {
		return "", nil
	}

	msgID := fmt.Sprintf("%d-%d", userID, time.Now().UnixNano())
	msg := commentQueueMessage{
		ID:      msgID,
		Version: 1,
		Op:      "update",
		At:      time.Now().Unix(),
		Data: commentQueueMessageData{
			CommentID: id,
			UserID:    userID,
			ArticleID: comment.ArticleID,
		},
	}
	if req.Content != nil {
		msg.Data.HasContent = true
		msg.Data.Content = *req.Content
	}
	if req.Sort != nil {
		msg.Data.HasSort = true
		msg.Data.NewSort = *req.Sort
	}

	if err := s.enqueue(msg); err != nil {
		return "", err
	}
	return msgID, nil
}

// DeleteComment 删除评论
func (s *commentService) DeleteComment(userID int, id int) (string, error) {
	if id <= 0 {
		return "", bizerrors.New(bizerrors.CodeInvalidParam, "参数错误")
	}
	if userID <= 0 {
		return "", bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}
	if s.redisRepo == nil {
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "消息队列不可用", fmt.Errorf("redis 未初始化"))
	}

	comment, err := s.commentRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找评论失败: id=%d, err=%v", id, err)
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找评论失败", err)
	}
	if comment == nil {
		return "", bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	msgID := fmt.Sprintf("%d-%d", userID, time.Now().UnixNano())
	msg := commentQueueMessage{
		ID:      msgID,
		Version: 1,
		Op:      "delete",
		At:      time.Now().Unix(),
		Data: commentQueueMessageData{
			CommentID: id,
			UserID:    userID,
			ArticleID: comment.ArticleID,
		},
	}

	if err := s.enqueue(msg); err != nil {
		return "", err
	}
	return msgID, nil
}

// GetCommentByID 根据ID获取评论
func (s *commentService) GetCommentByID(id int) (*entity.Comment, error) {
	comment, err := s.commentRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找评论失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找评论失败", err)
	}
	if comment == nil {
		return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}
	return comment, nil
}

// ListCommentsByArticle 分页查评论
func (s *commentService) ListCommentsByArticle(req *request.CommentListRequest) ([]*entity.Comment, error) {
	if req.ArticleID <= 0 {
		return nil, bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}
	list, err := s.commentRepo.ListByArticleID(req.ArticleID, req.Status)
	if err != nil {
		logger.Errorf("获取评论列表失败: req=%+v, err=%v", req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取评论列表失败", err)
	}
	return list, nil
}

func (s *commentService) CountCommentsByArticle(req *request.CommentListRequest) (int64, error) {
	if req.ArticleID <= 0 {
		return 0, bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}
	count, err := s.commentRepo.CountByArticleID(req.ArticleID, req.Status)
	if err != nil {
		logger.Errorf("获取评论数失败: req=%+v, err=%v", req, err)
		return 0, bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取评论数失败", err)
	}
	return count, nil
}

// 入队
func (s *commentService) enqueue(msg commentQueueMessage) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	payload, err := json.Marshal(msg)
	if err != nil {
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "消息序列化失败", err)
	}
	if err := s.redisRepo.RPush(ctx, commentQueueKey, payload); err != nil {
		logger.Errorf("评论消息入队失败：msg_id=%s, err=%v", msg.ID, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "评论消息入队失败", err)
	}
	return nil
}
