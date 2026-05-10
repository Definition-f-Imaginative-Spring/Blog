package repository

import (
	"Blog/internal/model/entity"
	"errors"
	"gorm.io/gorm"
)

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(category *entity.Category) error {
	return r.db.Create(category).Error
}

func (r *categoryRepository) Update(category *entity.Category) error {
	return r.db.Save(category).Error
}

func (r *categoryRepository) Delete(id int) error {
	return r.db.Delete(&entity.Category{}, id).Error
}

func (r *categoryRepository) FindByID(id int) (*entity.Category, error) {
	var category entity.Category
	err := r.db.First(&category, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &category, err
}

func (r *categoryRepository) FindAll() ([]*entity.Category, error) {
	var categories []*entity.Category
	err := r.db.Where("status = ?", 1).Find(&categories).Error
	return categories, err
}

func (r *categoryRepository) List(offset, limit int, name string) ([]*entity.Category, int64, error) {
	var (
		categories []*entity.Category
		total      int64
		tx         = r.db.Model(&entity.Category{})
	)
	if name != "" {
		tx = tx.Where("name LIKE ?", "%"+name+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Offset(offset).Limit(limit).Order("id DESC").Find(&categories).Error
	return categories, total, err
}

func (r *categoryRepository) ExistsByName(name string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Category{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}
