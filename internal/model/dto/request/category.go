package request

import "Blog/pkg/response"

type CategoryListRequest struct {
	response.PageRequest
	Name   string `form:"name" json:"name" binding:"omitempty,max=64"`
	Status *int   `form:"status" json:"status" binding:"omitempty,oneof=0 1"`
}

type CreateCategoryRequest struct {
	Name   string `json:"name" binding:"required,min=1,max=64"`
	Status int    `json:"status" binding:"omitempty,oneof=0 1"`
}

type UpdateCategoryRequest struct {
	Name   *string `json:"name" binding:"omitempty,min=1,max=64"`
	Status *int    `json:"status" binding:"omitempty,oneof=0 1"`
}
