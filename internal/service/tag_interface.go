package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/pkg/response"
)

type TagService interface {
	CreateTag(req *request.CreateTagRequest) (*entity.Tag, error)
	UpdateTag(id int, req *request.UpdateTagRequest) (*entity.Tag, error)
	DeleteTag(id int) error
	GetTagByID(id int) (*entity.Tag, error)
	ListTags(req *request.TagListRequest) (*response.PageResponse, error)
	FindAllTags() ([]*entity.Tag, error)
}
