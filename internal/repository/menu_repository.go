package repository

import (
	"Blog/internal/model/entity"
	"errors"

	"gorm.io/gorm"
)

// menuRepository 菜单仓储的 GORM 实现
type menuRepository struct {
	db *gorm.DB
}

// NewMenuRepository 创建菜单仓储实例（基于全局 MySQL 连接）
func NewMenuRepository(db *gorm.DB) MenuRepository {
	return &menuRepository{db: db}
}

// GetMenuByID 根据 ID 获取菜单；未找到返回 nil
func (r *menuRepository) GetMenuByID(id int) (*entity.Menu, error) {
	var menu entity.Menu
	err := r.db.First(&menu, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

// PageList 分页查询菜单，支持标题与状态过滤；同时返回全部菜单以便构建树
func (r *menuRepository) PageList(offset, limit int, title string, status *int) ([]*entity.Menu, []*entity.Menu, int64, error) {
	var (
		list     []*entity.Menu
		allMenus []*entity.Menu
		total    int64
		tx       = r.db.Model(&entity.Menu{})
	)
	if title != "" {
		tx = tx.Where("title LIKE ?", "%"+title+"%")
	}
	if status != nil {
		tx = tx.Where("status = ?", *status)
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, nil, 0, err
	}
	if err := tx.Offset(offset).Limit(limit).Order("sort ASC, id ASC").Find(&list).Error; err != nil {
		return nil, nil, 0, err
	}
	// 获取全部菜单用于构建树
	if err := r.db.Order("sort ASC, id ASC").Find(&allMenus).Error; err != nil {
		return nil, nil, 0, err
	}
	return list, allMenus, total, nil
}

// Create 新建菜单
func (r *menuRepository) Create(menu *entity.Menu) error {
	return r.db.Create(menu).Error
}

// Update 更新菜单字段
func (r *menuRepository) Update(id int, updates map[string]interface{}) error {
	return r.db.Model(&entity.Menu{}).Where("id = ?", id).Updates(updates).Error
}

// Delete 删除菜单
func (r *menuRepository) Delete(id int) error {
	return r.db.Delete(&entity.Menu{}, id).Error
}

// BatchDelete 批量删除菜单
func (r *menuRepository) BatchDelete(ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	return r.db.Where("id IN ?", ids).Delete(&entity.Menu{}).Error
}

// ExistsByTitle 判断菜单名称是否存在
func (r *menuRepository) ExistsByTitle(title string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Menu{}).
		Where("title = ?", title).
		Count(&count).Error
	return count > 0, err
}

// ExistsByURI 判断菜单URI是否存在
func (r *menuRepository) ExistsByURI(uri string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Menu{}).
		Where("uri = ?", uri).
		Count(&count).Error
	return count > 0, err
}
