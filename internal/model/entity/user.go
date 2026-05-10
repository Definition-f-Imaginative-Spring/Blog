package entity

import (
	"time"
)

type User struct {
	BaseEntity
	Username string `gorm:"type:varchar(50);uniqueIndex;not null;comment:登录账号" json:"username"`
	Password string `gorm:"type:varchar(255);not null;comment:加密后的密码" json:"-"`
	Avatar   string `gorm:"type:varchar(255);comment:用户头像" json:"avatar"`
	Email    string `gorm:"type:varchar(100);comment:邮箱" json:"email"`
	Status   int    `gorm:"type:int;default:1;comment:账号状态" json:"status"`
	Roles    []Role `gorm:"many2many:role_users;joinForeignKey:user_id;JoinReferences:role_id" json:"roles"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

type UserRole struct {
	RoleID    int       `gorm:"primaryKey;comment:角色ID" json:"role_id"`
	UserID    int       `gorm:"primaryKey;comment:用户ID" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (UserRole) TableName() string {
	return "role_users"
}
