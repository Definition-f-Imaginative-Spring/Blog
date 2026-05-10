package repository

import (
	"Blog/internal/model/entity"
	"errors"
	"gorm.io/gorm"
)

// likeRepository 点赞仓储实现
type likeRepository struct {
	db *gorm.DB
}

// NewLikeRepository 创建点赞仓储
func NewLikeRepository(db *gorm.DB) LikeRepository {
	return &likeRepository{db: db}
}

// FindByArticleAndUser 查询用户对文章的点赞记录
func (r *likeRepository) FindByArticleAndUser(articleID, userID int) (*entity.Like, error) {
	var like entity.Like
	err := r.db.Where("article_id = ? AND user_id = ?", articleID, userID).First(&like).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &like, nil
}

// Create 创建点赞记录
func (r *likeRepository) Create(like *entity.Like) error {
	return r.db.Create(like).Error
}

// Update 更新点赞记录
func (r *likeRepository) Update(like *entity.Like) error {
	return r.db.Save(like).Error
}

// CountByArticleID 统计文章点赞数
func (r *likeRepository) CountByArticleID(articleID int) (int64, error) {
	var count int64
	err := r.db.Model(&entity.Like{}).Where("article_id = ? AND status = 1", articleID).Count(&count).Error
	return count, err
}

// CountByArticleIDs 批量统计文章点赞数
func (r *likeRepository) CountByArticleIDs(articleIDs []int) (map[int]int64, error) {
	result := make(map[int]int64)
	if len(articleIDs) == 0 {
		return result, nil
	}

	type countItem struct {
		ArticleID int
		Count     int64
	}

	var items []countItem
	err := r.db.Model(&entity.Like{}).
		Select("article_id, COUNT(*) AS count").
		Where("status = 1 AND article_id IN ?", articleIDs).
		Group("article_id").
		Scan(&items).Error
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		result[item.ArticleID] = item.Count
	}
	return result, nil
}

// FindUserLikedArticleIDs 批量查询用户是否点赞了文章
func (r *likeRepository) FindUserLikedArticleIDs(userID int, articleIDs []int) (map[int]bool, error) {
	result := make(map[int]bool)
	if len(articleIDs) == 0 {
		return result, nil
	}

	var likes []entity.Like
	err := r.db.Where("user_id = ? AND article_id IN ? AND status = 1", userID, articleIDs).Find(&likes).Error
	if err != nil {
		return nil, err
	}

	for _, like := range likes {
		result[like.ArticleID] = true
	}
	return result, nil
}

// FindAllActiveLikes 查询所有已点赞记录（用于缓存预热）
func (r *likeRepository) FindAllActiveLikes() ([]entity.Like, error) {
	var likes []entity.Like
	err := r.db.Where("status = 1").Find(&likes).Error
	return likes, err
}
