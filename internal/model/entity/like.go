package entity

// Like 点赞记录
type Like struct {
	BaseEntity
	ArticleID int `gorm:"column:article_id;type:int;not null;index:idx_article_id;comment:文章ID" json:"article_id"`
	UserID    int `gorm:"column:user_id;type:int;not null;index:idx_user_id;comment:用户ID" json:"user_id"`
	Status    int `gorm:"column:status;type:tinyint;not null;default:1;comment:1-点赞 0-取消" json:"status"`
}

func (Like) TableName() string {
	return "like"
}
