package repository

import "Blog/internal/model/entity"

type ArticleRepository interface {
	// Create 创建文章
	Create(article *entity.Article) error
	// Update 更新文章
	Update(article *entity.Article) error
	// Delete 删除文章
	Delete(id int) error
	// FindByID 根据ID找文章
	FindByID(id int) (*entity.Article, error)
	// FindAll 获取所有文章（仅查询必要字段）
	FindAll() ([]*entity.Article, error)
	// List 分页查文章（支持标题、摘要、内容、作者模糊搜索）
	List(offset, limit int, title, summary, content, author string, status *int, categoryID *int, tagID *int) ([]*entity.Article, int64, error)
	// ReplaceTags 替换文章的标签
	ReplaceTags(articleID int, tagIDs []int) error
	// CountByUserID 统计用户文章总数
	CountByUserID(userID int) (int, error)
	// CountCommentsByAuthorID 统计用户文章评论总数
	CountCommentsByAuthorID(userID int) (int, error)
	// CountReceivedLikesByAuthorID 统计用户收到的点赞总数
	CountReceivedLikesByAuthorID(userID int) (int, error)
}
