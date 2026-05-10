package entity

type Comment struct {
	BaseEntity
	Content   string `gorm:"type:text;not null;comment:评论内容" json:"content"`
	Sort      int    `gorm:"type:int;not null;default:0;comment:排序序号，数字越大越靠前" json:"sort"`
	ParentID  int    `gorm:"column:parent_id;type:int;not null;default:0;index:idx_parent_id;comment:父评论ID，0=顶级评论" json:"parent_id"`
	ArticleID int    `gorm:"column:article_id;type:int;not null;index:idx_article_id;comment:关联文章ID" json:"article_id"`
	Status    int    `gorm:"type:int;not null;default:1;comment:评论状态：1=正常，0=禁用，2=待审核" json:"status"`
	UserID    int    `gorm:"column:user_id;type:bigint;not null;index:idx_user_id;comment:评论用户ID" json:"user_id"`

	// 关联
	Article Article `gorm:"foreignKey:ArticleID" json:"article"`
	User    User    `gorm:"foreignKey:UserID" json:"user"`
}

func (Comment) TableName() string {
	return "comment"
}
