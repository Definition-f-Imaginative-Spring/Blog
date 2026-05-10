package repository

import "Blog/internal/model/entity"

type CommentRepository interface {
	// Create 创建评论
	Create(comment *entity.Comment) error
	// Update 更新评论
	Update(comment *entity.Comment) error
	// Delete 删除评论
	Delete(id int) error
	// FindByID 根据ID找评论
	FindByID(id int) (*entity.Comment, error)
	// ListByArticleID 根据文章ID找所有评论
	ListByArticleID(articleID int, status *int) ([]*entity.Comment, error)
	// CountByArticleID 根据文章ID统计评论数
	CountByArticleID(articleID int, status *int) (int64, error)
	// UpdateStatus 更新评论状态
	UpdateStatus(id int, status int) error
}
