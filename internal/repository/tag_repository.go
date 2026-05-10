package repository

import (
	"Blog/internal/model/entity"
	"errors"
	"gorm.io/gorm"
)

type tagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) TagRepository {
	return &tagRepository{db: db}
}

func (r *tagRepository) Create(tag *entity.Tag) error {
	return r.db.Create(tag).Error
}

func (r *tagRepository) Update(tag *entity.Tag) error {
	return r.db.Save(tag).Error
}

func (r *tagRepository) Delete(id int) error {
	return r.db.Delete(&entity.Tag{}, id).Error
}

func (r *tagRepository) FindByID(id int) (*entity.Tag, error) {
	var tag entity.Tag
	err := r.db.First(&tag, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &tag, err
}

func (r *tagRepository) FindAll() ([]*entity.Tag, error) {
	var tags []*entity.Tag
	err := r.db.Where("status = ?", 1).Find(&tags).Error
	return tags, err
}

func (r *tagRepository) List(offset, limit int, name string) ([]*entity.Tag, int64, error) {
	var (
		tags  []*entity.Tag
		total int64
		tx    = r.db.Model(&entity.Tag{})
	)
	if name != "" {
		tx = tx.Where("name LIKE ?", "%"+name+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Offset(offset).Limit(limit).Order("id DESC").Find(&tags).Error
	return tags, total, err
}

func (r *tagRepository) ExistsByName(name string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Tag{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}
