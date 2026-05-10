package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
)

type CommentService interface {
	CreateComment(userID int, req *request.CreateCommentRequest) (string, error)
	UpdateComment(userID int, id int, req *request.UpdateCommentRequest) (string, error)
	DeleteComment(userID int, id int) (string, error)
	GetCommentByID(id int) (*entity.Comment, error)
	ListCommentsByArticle(req *request.CommentListRequest) ([]*entity.Comment, error)
	CountCommentsByArticle(req *request.CommentListRequest) (int64, error)
}
