package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/pkg/response"
)

type ArticleService interface {
	CreateArticle(userID int, req *request.CreateArticleRequest) (*entity.Article, error)
	UpdateArticle(userID int, id int, req *request.UpdateArticleRequest) (*entity.Article, error)
	DeleteArticle(userID int, id int) error
	GetArticleByID(id int) (*entity.Article, error)
	ListArticles(req *request.ArticleListRequest) (*response.PageResponse, error)
	GetUserArticleStats(userID int) (articleCount, commentCount, receivedLikeCount int, err error)
}
