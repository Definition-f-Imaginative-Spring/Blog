package repository

import "Blog/internal/model/entity"

type CategoryRepository interface {
	// Create 创建分类
	Create(category *entity.Category) error
	// Update 更新分类
	Update(category *entity.Category) error
	// Delete 删除分类
	Delete(id int) error
	// FindByID 根据ID找分类
	FindByID(id int) (*entity.Category, error)
	// FindAll 查找所有分类
	FindAll() ([]*entity.Category, error)
	// List 分页查分类
	List(offset, limit int, name string) ([]*entity.Category, int64, error)
	// ExistsByName 判断分类是否存在
	ExistsByName(name string) (bool, error)
}
