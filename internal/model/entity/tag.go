package entity

type Tag struct {
	BaseEntity
	Name   string `gorm:"type:varchar(64);not null;comment:标签名称" json:"name"`
	Status int    `gorm:"type:int;not null;default:1;comment:1正常 0禁用" json:"status"`
}

func (Tag) TableName() string {
	return "tag"
}
