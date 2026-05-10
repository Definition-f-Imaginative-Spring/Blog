package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	bizerrors "Blog/pkg/errors"
	"Blog/pkg/logger"
	"Blog/pkg/response"
)

type tagService struct {
	tagRepo repository.TagRepository
}

func NewTagService(tagRepo repository.TagRepository) TagService {
	return &tagService{tagRepo: tagRepo}
}

func (s *tagService) CreateTag(req *request.CreateTagRequest) (*entity.Tag, error) {
	if req.Name == "" {
		return nil, bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}

	exists, err := s.tagRepo.ExistsByName(req.Name)
	if err != nil {
		logger.Errorf("检查标签名称是否重复失败: name=%s, err=%v", req.Name, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "检查标签名称是否重复失败", err)
	} else if exists {
		return nil, bizerrors.New(bizerrors.CodeResourceAlreadyExists, "标签名称已存在")
	}

	tag := &entity.Tag{
		Name:   req.Name,
		Status: req.Status,
	}

	if err := s.tagRepo.Create(tag); err != nil {
		logger.Errorf("创建标签失败: req=%+v, err=%v", req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "创建标签失败", err)
	}

	created, err := s.tagRepo.FindByID(tag.ID)
	if err != nil {
		logger.Errorf("创建后查询标签失败: id=%d, err=%v", tag.ID, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查询标签失败", err)
	}
	return created, nil
}

func (s *tagService) UpdateTag(id int, req *request.UpdateTagRequest) (*entity.Tag, error) {
	tag, err := s.tagRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找标签失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找标签失败", err)
	}
	if tag == nil {
		return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if req.Name != nil && *req.Name != tag.Name {
		exists, err := s.tagRepo.ExistsByName(*req.Name)
		if err != nil {
			logger.Errorf("检查标签名称是否重复失败: name=%s, err=%v", *req.Name, err)
			return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "检查标签名称是否重复失败", err)
		} else if exists {
			return nil, bizerrors.New(bizerrors.CodeResourceAlreadyExists, "标签名称已存在")
		}
		tag.Name = *req.Name
	}
	if req.Status != nil {
		tag.Status = *req.Status
	}

	if err := s.tagRepo.Update(tag); err != nil {
		logger.Errorf("更新标签失败: id=%d, req=%+v, err=%v", id, req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "更新标签失败", err)
	}

	updated, err := s.tagRepo.FindByID(id)
	if err != nil {
		logger.Errorf("更新后查询标签失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查询标签失败", err)
	}
	return updated, nil
}

func (s *tagService) DeleteTag(id int) error {
	tag, err := s.tagRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找标签失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找标签失败", err)
	}
	if tag == nil {
		return bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if err := s.tagRepo.Delete(id); err != nil {
		logger.Errorf("删除标签失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "删除标签失败", err)
	}
	return nil
}

func (s *tagService) GetTagByID(id int) (*entity.Tag, error) {
	tag, err := s.tagRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找标签失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找标签失败", err)
	}
	if tag == nil {
		return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}
	return tag, nil
}

func (s *tagService) ListTags(req *request.TagListRequest) (*response.PageResponse, error) {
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

	list, total, err := s.tagRepo.List(offset, size, req.Name)
	if err != nil {
		logger.Errorf("分页获取标签列表失败: req=%+v, err=%v", req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "分页获取标签列表失败", err)
	}
	return response.NewPageResponse(list, total, page, size), nil
}

func (s *tagService) FindAllTags() ([]*entity.Tag, error) {
	tags, err := s.tagRepo.FindAll()
	if err != nil {
		logger.Errorf("获取所有标签失败: err=%v", err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取所有标签失败", err)
	}
	return tags, nil
}
