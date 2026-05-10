package service

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/model/entity"
	"Blog/internal/repository"
	bizerrors "Blog/pkg/errors"
	"Blog/pkg/logger"
	"Blog/pkg/response"
)

type articleService struct {
	articleRepo  repository.ArticleRepository
	categoryRepo repository.CategoryRepository
	tagRepo      repository.TagRepository
}

func NewArticleService(
	articleRepo repository.ArticleRepository,
	categoryRepo repository.CategoryRepository,
	tagRepo repository.TagRepository,
) ArticleService {
	return &articleService{
		articleRepo:  articleRepo,
		categoryRepo: categoryRepo,
		tagRepo:      tagRepo,
	}
}

// CreateArticle 创建文章
func (s *articleService) CreateArticle(userID int, req *request.CreateArticleRequest) (*entity.Article, error) {
	if req.Title == "" || req.Content == "" || req.CategoryID <= 0 {
		return nil, bizerrors.New(bizerrors.CodeMissingParam, "缺少必要参数")
	}
	if userID <= 0 {
		return nil, bizerrors.New(bizerrors.CodeUnauthorized, "未登录")
	}

	category, err := s.categoryRepo.FindByID(req.CategoryID)
	if err != nil {
		logger.Errorf("查找分类失败: category_id=%d, err=%v", req.CategoryID, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找分类失败", err)
	}
	if category == nil {
		return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if len(req.TagIDs) > 0 {
		for _, tagID := range req.TagIDs {
			if tagID <= 0 {
				return nil, bizerrors.New(bizerrors.CodeInvalidParam, "tag_ids 参数错误")
			}
			tag, err := s.tagRepo.FindByID(tagID)
			if err != nil {
				logger.Errorf("查找标签失败: tag_id=%d, err=%v", tagID, err)
				return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找标签失败", err)
			}
			if tag == nil {
				return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
			}
		}
	}

	article := &entity.Article{
		Title:      req.Title,
		Content:    req.Content,
		UserID:     userID,
		Status:     req.Status,
		CategoryID: req.CategoryID,
		Cover:      req.Cover,
		Summary:    req.Summary,
	}

	if err := s.articleRepo.Create(article); err != nil {
		logger.Errorf("创建文章失败: req=%+v, err=%v", req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "创建文章失败", err)
	}

	if err := s.articleRepo.ReplaceTags(article.ID, req.TagIDs); err != nil {
		logger.Errorf("绑定文章标签失败: article_id=%d, tag_ids=%v, err=%v", article.ID, req.TagIDs, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "绑定文章标签失败", err)
	}

	created, err := s.articleRepo.FindByID(article.ID)
	if err != nil {
		logger.Errorf("创建后查询文章失败: id=%d, err=%v", article.ID, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查询文章失败", err)
	}
	return created, nil
}

// UpdateArticle 更新文章
func (s *articleService) UpdateArticle(userID int, id int, req *request.UpdateArticleRequest) (*entity.Article, error) {
	article, err := s.articleRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找文章失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找文章失败", err)
	}
	if article == nil {
		return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if req.Title != nil {
		article.Title = *req.Title
	}
	if req.Content != nil {
		article.Content = *req.Content
	}
	if req.Status != nil {
		article.Status = *req.Status
	}
	if req.Cover != nil {
		article.Cover = *req.Cover
	}
	if req.Summary != nil {
		article.Summary = *req.Summary
	}
	if req.CategoryID != nil {
		category, err := s.categoryRepo.FindByID(*req.CategoryID)
		if err != nil {
			logger.Errorf("查找分类失败: category_id=%d, err=%v", *req.CategoryID, err)
			return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找分类失败", err)
		}
		if category == nil {
			return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
		}
		article.CategoryID = *req.CategoryID
	}

	if err := s.articleRepo.Update(article); err != nil {
		logger.Errorf("更新文章失败: id=%d, req=%+v, err=%v", id, req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "更新文章失败", err)
	}

	if req.TagIDs != nil {
		for _, tagID := range *req.TagIDs {
			if tagID <= 0 {
				return nil, bizerrors.New(bizerrors.CodeInvalidParam, "tag_ids 参数错误")
			}
			tag, err := s.tagRepo.FindByID(tagID)
			if err != nil {
				logger.Errorf("查找标签失败: tag_id=%d, err=%v", tagID, err)
				return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找标签失败", err)
			}
			if tag == nil {
				return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
			}
		}

		if err := s.articleRepo.ReplaceTags(id, *req.TagIDs); err != nil {
			logger.Errorf("更新文章标签失败: article_id=%d, tag_ids=%v, err=%v", id, *req.TagIDs, err)
			return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "更新文章标签失败", err)
		}
	}

	updated, err := s.articleRepo.FindByID(id)
	if err != nil {
		logger.Errorf("更新后查询文章失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查询文章失败", err)
	}
	return updated, nil
}

// DeleteArticle 删除文章
func (s *articleService) DeleteArticle(userID int, id int) error {
	article, err := s.articleRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找文章失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找文章失败", err)
	}
	if article == nil {
		return bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}

	if err := s.articleRepo.Delete(id); err != nil {
		logger.Errorf("删除文章失败: id=%d, err=%v", id, err)
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "删除文章失败", err)
	}
	return nil
}

// GetArticleByID 根据ID查文章
func (s *articleService) GetArticleByID(id int) (*entity.Article, error) {
	article, err := s.articleRepo.FindByID(id)
	if err != nil {
		logger.Errorf("查找文章失败: id=%d, err=%v", id, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "查找文章失败", err)
	}
	if article == nil {
		return nil, bizerrors.NewDefault(bizerrors.CodeResourceNotFound)
	}
	return article, nil
}

// ListArticles 分页查文章
func (s *articleService) ListArticles(req *request.ArticleListRequest) (*response.PageResponse, error) {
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

	list, total, err := s.articleRepo.List(offset, size, req.Title, req.Summary, req.Content, req.Author, req.Status, req.CategoryID, req.TagID)
	if err != nil {
		logger.Errorf("分页获取文章列表失败: req=%+v, err=%v", req, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "分页获取文章列表失败", err)
	}
	return response.NewPageResponse(list, total, page, size), nil
}

func (s *articleService) GetUserArticleStats(userID int) (articleCount, commentCount, receivedLikeCount int, err error) {
	articleCount, err = s.articleRepo.CountByUserID(userID)
	if err != nil {
		logger.Errorf("统计用户文章总数失败: user_id=%d, err=%v", userID, err)
		return 0, 0, 0, bizerrors.NewWithErr(bizerrors.CodeInternalError, "统计文章总数失败", err)
	}

	commentCount, err = s.articleRepo.CountCommentsByAuthorID(userID)
	if err != nil {
		logger.Errorf("统计用户文章评论数失败: user_id=%d, err=%v", userID, err)
		return 0, 0, 0, bizerrors.NewWithErr(bizerrors.CodeInternalError, "统计文章评论总数失败", err)
	}

	receivedLikeCount, err = s.articleRepo.CountReceivedLikesByAuthorID(userID)
	if err != nil {
		logger.Errorf("统计用户收到点赞数失败: user_id=%d, err=%v", userID, err)
		return 0, 0, 0, bizerrors.NewWithErr(bizerrors.CodeInternalError, "统计收到点赞总数失败", err)
	}

	return articleCount, commentCount, receivedLikeCount, nil
}
