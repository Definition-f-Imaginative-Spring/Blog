package repository

import (
	"Blog/internal/model/entity"
	"errors"
	"strings"

	"gorm.io/gorm"
)

type articleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) ArticleRepository {
	return &articleRepository{db: db}
}

func (r *articleRepository) Create(article *entity.Article) error {
	return r.db.Create(article).Error
}

func (r *articleRepository) Update(article *entity.Article) error {
	return r.db.Model(article).Select("Title", "Content", "UserID", "Status", "CategoryID", "Cover", "Summary").Updates(article).Error
}

func (r *articleRepository) Delete(id int) error {
	return r.db.Delete(&entity.Article{}, id).Error
}

func (r *articleRepository) FindByID(id int) (*entity.Article, error) {
	var article entity.Article
	err := r.db.Preload("Tags").Preload("Category").Preload("User").First(&article, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &article, err
}

func (r *articleRepository) FindAll() ([]*entity.Article, error) {
	var articles []*entity.Article
	// 只查询需要的字段，避免加载大量数据
	err := r.db.Select("id", "content", "cover").Find(&articles).Error
	return articles, err
}

func (r *articleRepository) List(offset, limit int, title, summary, content, author string, status *int, categoryID *int, tagID *int) ([]*entity.Article, int64, error) {
	var (
		articles []*entity.Article
		total    int64
		tx       = r.db.Model(&entity.Article{})
	)

	// 构建 OR 模糊搜索条件
	searchConditions := []string{}
	searchParams := []interface{}{}

	if title != "" {
		searchConditions = append(searchConditions, "title LIKE ?")
		searchParams = append(searchParams, "%"+title+"%")
	}
	if summary != "" {
		searchConditions = append(searchConditions, "summary LIKE ?")
		searchParams = append(searchParams, "%"+summary+"%")
	}
	if content != "" {
		searchConditions = append(searchConditions, "content LIKE ?")
		searchParams = append(searchParams, "%"+content+"%")
	}
	if author != "" {
		tx = tx.Joins("JOIN users ON users.id = article.user_id")
		searchConditions = append(searchConditions, "users.username LIKE ?")
		searchParams = append(searchParams, "%"+author+"%")
	}

	// 应用 OR 搜索条件
	if len(searchConditions) > 0 {
		tx = tx.Where("("+strings.Join(searchConditions, " OR ")+")", searchParams...)
	}

	if status != nil {
		tx = tx.Where("article.status = ?", *status)
	}
	if categoryID != nil {
		tx = tx.Where("category_id = ?", *categoryID)
	}
	if tagID != nil {
		tx = tx.Joins("JOIN article_tag ON article_tag.article_id = article.id").Where("article_tag.tag_id = ?", *tagID)
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Preload("Category").Preload("User").Offset(offset).Limit(limit).Order("id DESC").Find(&articles).Error
	return articles, total, err
}

func (r *articleRepository) ReplaceTags(articleID int, tagIDs []int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var article entity.Article
		if err := tx.First(&article, articleID).Error; err != nil {
			return err
		}
		if err := tx.Model(&article).Association("Tags").Find(&article.Tags); err != nil {
			return err
		}
		if err := tx.Model(&article).Association("Tags").Clear(); err != nil {
			return err
		}

		if len(tagIDs) > 0 {
			var tags []entity.Tag
			if err := tx.Where("id IN ?", tagIDs).Find(&tags).Error; err != nil {
				return err
			}
			if err := tx.Model(&article).Association("Tags").Append(tags); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *articleRepository) CountByUserID(userID int) (int, error) {
	var count int64
	err := r.db.Model(&entity.Article{}).Where("user_id = ?", userID).Count(&count).Error
	return int(count), err
}

func (r *articleRepository) CountCommentsByAuthorID(userID int) (int, error) {
	var count int64
	err := r.db.Model(&entity.Comment{}).
		Joins("JOIN article ON article.id = comment.article_id").
		Where("article.user_id = ? AND comment.status = 1", userID).
		Count(&count).Error
	return int(count), err
}

func (r *articleRepository) CountReceivedLikesByAuthorID(userID int) (int, error) {
	var count int64
	sql := "SELECT COUNT(*) AS total " +
		"FROM (" +
		"SELECT l.article_id, l.user_id " +
		"FROM `like` l " +
		"JOIN article a ON a.id = l.article_id " +
		"WHERE a.user_id = ? AND l.status = 1 " +
		"GROUP BY l.article_id, l.user_id" +
		") t"
	err := r.db.Raw(sql, userID).Scan(&count).Error
	return int(count), err
}
