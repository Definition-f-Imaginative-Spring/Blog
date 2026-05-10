package repository

import "Blog/internal/model/entity"

// LikeRepository 点赞仓储接口
type LikeRepository interface {
	// FindByArticleAndUser 查询用户对文章的点赞记录
	FindByArticleAndUser(articleID, userID int) (*entity.Like, error)
	// Create 创建点赞记录
	Create(like *entity.Like) error
	// Update 更新点赞记录
	Update(like *entity.Like) error
	// CountByArticleID 统计文章点赞数
	CountByArticleID(articleID int) (int64, error)
	// CountByArticleIDs 批量统计文章点赞数
	CountByArticleIDs(articleIDs []int) (map[int]int64, error)
	// FindUserLikedArticleIDs 批量查询用户是否点赞了文章
	FindUserLikedArticleIDs(userID int, articleIDs []int) (map[int]bool, error)
	// FindAllActiveLikes 查询所有已点赞记录（用于缓存预热）
	FindAllActiveLikes() ([]entity.Like, error)
}
