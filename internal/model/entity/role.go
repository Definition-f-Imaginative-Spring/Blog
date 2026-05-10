package entity

import "time"

type Role struct {
	BaseEntity
	Name        string       `gorm:"type:varchar(50);uniqueIndex;not null;comment:角色名称" json:"name"`
	Status      int          `gorm:"type:int;comment:0-禁用 1-启用" json:"status"`
	Slug        string       `gorm:"type:varchar(50);uniqueIndex;not null;comment:角色唯一标识" json:"slug"`
	Permissions []Permission `gorm:"many2many:role_permissions;joinForeignKey:role_id;JoinReferences:permission_id" json:"permissions"`
	Menus       []Menu       `gorm:"many2many:role_menu;joinForeignKey:role_id;JoinReferences:menu_id" json:"menus"`
}

func (Role) TableName() string {
	return "roles"
}

type RoleMenu struct {
	RoleID    int       `gorm:"primaryKey;comment:角色ID" json:"role_id"`
	MenuID    int       `gorm:"primaryKey;comment:菜单ID" json:"menu_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (RoleMenu) TableName() string {
	return "role_menu"
}
