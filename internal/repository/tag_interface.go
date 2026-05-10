package repository

import "Blog/internal/model/entity"

type TagRepository interface {
	// Create 创建标签
	Create(tag *entity.Tag) error
	// Update 更新标签
	Update(tag *entity.Tag) error
	// Delete 删除标签
	Delete(id int) error
	// FindByID 根据ID查标签
	FindByID(id int) (*entity.Tag, error)
	// FindAll 找所有标签
	FindAll() ([]*entity.Tag, error)
	// List 分页查标签
	List(offset, limit int, name string) ([]*entity.Tag, int64, error)
	// ExistsByName 判断标签是否存在
	ExistsByName(name string) (bool, error)
}
