package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/pkg/response"
)

type CategoryService interface {
	CreateCategory(req *request.CreateCategoryRequest) (*entity.Category, error)
	UpdateCategory(id int, req *request.UpdateCategoryRequest) (*entity.Category, error)
	DeleteCategory(id int) error
	GetCategoryByID(id int) (*entity.Category, error)
	ListCategories(req *request.CategoryListRequest) (*response.PageResponse, error)
	FindAllCategories() ([]*entity.Category, error)
}
