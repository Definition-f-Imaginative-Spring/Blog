package request

import "Blog/pkg/response"

type ArticleListRequest struct {
	response.PageRequest
	Title      string `form:"title" json:"title"`
	Summary    string `form:"summary" json:"summary"`
	Content    string `form:"content" json:"content"`
	Author     string `form:"author" json:"author"`
	Status     *int   `form:"status" json:"status" binding:"omitempty,oneof=0 1 2"`
	CategoryID *int   `form:"category_id" json:"category_id" binding:"omitempty,min=1"`
	TagID      *int   `form:"tag_id" json:"tag_id" binding:"omitempty,min=1"`
}

type CreateArticleRequest struct {
	Title      string `json:"title" binding:"required,min=1,max=255"`
	Content    string `json:"content" binding:"required,min=1"`
	Status     int    `json:"status" binding:"omitempty,oneof=0 1 2"`
	CategoryID int    `json:"category_id" binding:"required,min=1"`
	Cover      string `json:"cover" binding:"omitempty,max=500"`
	Summary    string `json:"summary" binding:"omitempty,max=500"`
	TagIDs     []int  `json:"tag_ids"`
}

type UpdateArticleRequest struct {
	Title      *string `json:"title" binding:"omitempty,min=1,max=255"`
	Content    *string `json:"content" binding:"omitempty,min=1"`
	Status     *int    `json:"status" binding:"omitempty,oneof=0 1 2"`
	CategoryID *int    `json:"category_id" binding:"omitempty,min=1"`
	Cover      *string `json:"cover" binding:"omitempty,max=500"`
	Summary    *string `json:"summary" binding:"omitempty,max=500"`
	TagIDs     *[]int  `json:"tag_ids"`
}

type UserStatsRequest struct {
	UserID int `form:"user_id" json:"user_id" binding:"required,min=1"`
}
