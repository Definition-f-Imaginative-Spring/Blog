package repository

import (
	"Blog/internal/model/entity"
	"errors"
	"gorm.io/gorm"
)

type commentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) CommentRepository {
	return &commentRepository{db: db}
}

func (r *commentRepository) Create(comment *entity.Comment) error {
	return r.db.Create(comment).Error
}

func (r *commentRepository) Update(comment *entity.Comment) error {
	return r.db.Save(comment).Error
}

func (r *commentRepository) Delete(id int) error {
	return r.db.Delete(&entity.Comment{}, id).Error
}

func (r *commentRepository) FindByID(id int) (*entity.Comment, error) {
	var comment entity.Comment
	err := r.db.Preload("User").First(&comment, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &comment, err
}

func (r *commentRepository) ListByArticleID(articleID int, status *int) ([]*entity.Comment, error) {
	var comments []*entity.Comment
	tx := r.db.Where("article_id = ?", articleID)
	if status != nil {
		tx = tx.Where("status = ?", *status)
	}
	err := tx.Preload("User").Order("sort DESC, id ASC").Find(&comments).Error
	return comments, err
}

func (r *commentRepository) CountByArticleID(articleID int, status *int) (int64, error) {
	var count int64
	tx := r.db.Model(&entity.Comment{}).Where("article_id = ?", articleID)
	if status != nil {
		tx = tx.Where("status = ?", *status)
	}
	err := tx.Count(&count).Error
	return count, err
}

func (r *commentRepository) UpdateStatus(id int, status int) error {
	return r.db.Model(&entity.Comment{}).Where("id = ?", id).Update("status", status).Error
}
