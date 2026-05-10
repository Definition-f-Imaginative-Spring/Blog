package repository

import "Blog/internal/model/entity"

// MenuRepository 菜单仓库接口
type MenuRepository interface {
	// GetMenuByID 根据id获取菜单
	GetMenuByID(id int) (*entity.Menu, error)
	// PageList 分页查询菜单
	PageList(offset, limit int, title string, status *int) ([]*entity.Menu, []*entity.Menu, int64, error)
	// Create 创建菜单
	Create(menu *entity.Menu) error
	// Update 更新菜单
	Update(id int, updates map[string]interface{}) error
	// Delete 删除菜单
	Delete(id int) error
	// ExistsByTitle 判断菜单名称是否存在
	ExistsByTitle(title string) (bool, error)
	// ExistsByURI 判断菜单URI是否存在
	ExistsByURI(uri string) (bool, error)
	// BatchDelete 批量删除菜单
	BatchDelete(ids []int) error
}
