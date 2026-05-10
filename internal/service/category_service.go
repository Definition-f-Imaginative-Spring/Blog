package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	bizerrors "Blog/pkg/errors"
	"Blog/pkg/logger"
	"Blog/pkg/response"
)

type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo: categoryRepo}
}

func (s *categoryService) CreateCategory(req *request.CreateCategoryRequest) (*entity.Category, error) {
	if req.Name == "" {
		return nil, bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}

	exists, err := s.categoryRepo.ExistsByName(req.Name)
	if err != nil {
		logger.Errorf("检查分类名称是否重复失败: name=%s, err=%v", req.Name, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "检查分类名称是否重复失败", err)
	} else if exists {
		return nil, bizerrors.New(bizerrors.CodeResourceAlreadyExists, "分类名称已存在")
	}

	category := &entity.Category{
		Name:   req.Name,
		Status: req.Status,
	}

	if err := s.categoryRepo.Create(category); err != nil {
		logger.Errorf("创建分类失败: req=%+v, err=%v", req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "创建分类失败", err)
	}

	created, err := s.categoryRepo.FindByID(category.ID)
	if err != nil {
		logger.Errorf("创建后查询分类失败: id=%d, err=%v", category.ID, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查询分类失败", err)
	}
	return created, nil
}

func (s *categoryService) UpdateCategory(id int, req *request.UpdateCategoryRequest) (*entity.Category, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找分类失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找分类失败", err)
	}
	if category == nil {
		return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if req.Name != nil && *req.Name != category.Name {
		exists, err := s.categoryRepo.ExistsByName(*req.Name)
		if err != nil {
			logger.Errorf("检查分类名称是否重复失败: name=%s, err=%v", *req.Name, err)
			return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "检查分类名称是否重复失败", err)
		} else if exists {
			return nil, bizerrors.New(bizerrors.CodeResourceAlreadyExists, "分类名称已存在")
		}
		category.Name = *req.Name
	}
	if req.Status != nil {
		category.Status = *req.Status
	}

	if err := s.categoryRepo.Update(category); err != nil {
		logger.Errorf("更新分类失败: id=%d, req=%+v, err=%v", id, req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "更新分类失败", err)
	}

	updated, err := s.categoryRepo.FindByID(id)
	if err != nil {
		logger.Errorf("更新后查询分类失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查询分类失败", err)
	}
	return updated, nil
}

func (s *categoryService) DeleteCategory(id int) error {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找分类失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找分类失败", err)
	}
	if category == nil {
		return bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if err := s.categoryRepo.Delete(id); err != nil {
		logger.Errorf("删除分类失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "删除分类失败", err)
	}
	return nil
}

func (s *categoryService) GetCategoryByID(id int) (*entity.Category, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找分类失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找分类失败", err)
	}
	if category == nil {
		return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}
	return category, nil
}

func (s *categoryService) ListCategories(req *request.CategoryListRequest) (*response.PageResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	size := req.Size
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	offset := (page - 1) * size

	list, total, err := s.categoryRepo.List(offset, size, req.Name)
	if err != nil {
		logger.Errorf("分页获取分类列表失败: req=%+v, err=%v", req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "分页获取分类列表失败", err)
	}
	return response.NewPageResponse(list, total, page, size), nil
}

func (s *categoryService) FindAllCategories() ([]*entity.Category, error) {
	categories, err := s.categoryRepo.FindAll()
	if err != nil {
		logger.Errorf("获取所有分类失败: err=%v", err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取所有分类失败", err)
	}
	return categories, nil
}
