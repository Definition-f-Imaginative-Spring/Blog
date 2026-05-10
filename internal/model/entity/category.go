package entity

type Category struct {
	BaseEntity
	Name   string `gorm:"type:varchar(64);not null;comment:分类名称" json:"name"`
	Status int    `gorm:"type:int;not null;default:1;comment:状态：1启用 0禁用" json:"status"`
}

func (Category) TableName() string {
	return "category"
}
