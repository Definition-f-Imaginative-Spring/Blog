package entity

import "time"

type Article struct {
	BaseEntity
	Title      string `gorm:"type:varchar(255);not null;comment:文章标题" json:"title"`
	Content    string `gorm:"type:longtext;not null;comment:Markdown 内容" json:"content"`
	UserID     int    `gorm:"type:int;not null;index:idx_user_id;comment:作者ID" json:"user_id"`
	Status     int    `gorm:"type:int;not null;default:1;comment:1发布 0草稿 2待审核" json:"status"`
	CategoryID int    `gorm:"column:category_id;type:int;not null;comment:分类ID" json:"category_id"`
	Cover      string `gorm:"type:varchar(500);default:'';comment:封面图" json:"cover"`
	Summary    string `gorm:"type:varchar(500);default:'';comment:摘要" json:"summary"`

	Tags     []Tag    `gorm:"many2many:article_tag;joinForeignKey:article_id;joinReferences:tag_id" json:"tags"`
	Category Category `json:"category"`
	User     User     `json:"user"`
}

func (Article) TableName() string {
	return "article"
}

type ArticleTag struct {
	ArticleID int       `gorm:"column:article_id;primaryKey;comment:文章ID" json:"article_id"`
	TagID     int       `gorm:"column:tag_id;primaryKey;comment:标签ID" json:"tag_id"`
	CreatedAt time.Time `gorm:"column:create_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:update_at;type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间" json:"updated_at"`
}

func (ArticleTag) TableName() string {
	return "article_tag"
}
