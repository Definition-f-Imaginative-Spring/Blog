package article

import (
	"Blog/internal/middleware"
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/repository"
	"Blog/internal/service"
	"Blog/pkg/response"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	articleService service.ArticleService
	roleRepo       repository.RoleRepository
	articleRepo    repository.ArticleRepository
}

func NewController(articleService service.ArticleService, roleRepo repository.RoleRepository, articleRepo repository.ArticleRepository) *Controller {
	return &Controller{
		articleService: articleService,
		roleRepo:       roleRepo,
		articleRepo:    articleRepo,
	}
}

// ListArticles 分页查ID
func (ctrl *Controller) ListArticles(c *gin.Context) {
	var req request.ArticleListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	pageResp, err := ctrl.articleService.ListArticles(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, pageResp)
}

// GetStats 获取指定用户文章统计
func (ctrl *Controller) GetStats(c *gin.Context) {
	var req request.UserStatsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	articleCount, commentCount, receivedLikeCount, err := ctrl.articleService.GetUserArticleStats(req.UserID)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, dto.ArticleStatsResponse{
		ArticleCount:      articleCount,
		CommentCount:      commentCount,
		ReceivedLikeCount: receivedLikeCount,
	})
}

// GetArticle 根据ID查文章
func (ctrl *Controller) GetArticle(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		response.BadRequest(c, "不存在的id")
		return
	}

	article, err := ctrl.articleService.GetArticleByID(id)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, article)
}

// CreateArticle 创建文章
func (ctrl *Controller) CreateArticle(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	article, err := ctrl.articleService.CreateArticle(userID, &req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, article)
}

// UpdateArticle 更新文章
func (ctrl *Controller) UpdateArticle(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		response.BadRequest(c, "不存在的id")
		return
	}

	var req request.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	article, err := ctrl.articleService.UpdateArticle(userID, id, &req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, article)
}

// DeleteArticle 删除文章
func (ctrl *Controller) DeleteArticle(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		response.BadRequest(c, "不存在的id")
		return
	}

	if err := ctrl.articleService.DeleteArticle(userID, id); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// UploadImage 上传图片
func (ctrl *Controller) UploadImage(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		response.BadRequest(c, "缺少文件")
		return
	}
	if file.Size <= 0 || file.Size > 10*1024*1024 {
		response.BadRequest(c, "图片大小需在 10MB 以内")
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExits := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".bmp":  true,
		".webp": true,
	}
	if !allowedExits[ext] {
		response.BadRequest(c, "只允许上传图片文件 (jpg, jpeg, png, gif, bmp, webp)")
		return
	}

	contentType := file.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") {
		response.BadRequest(c, "只允许上传图片文件")
		return
	}

	dir := filepath.Join("uploads", "articles", time.Now().Format("20060102"))
	if err := os.MkdirAll(dir, 0755); err != nil {
		response.BizError(c, err)
		return
	}

	name := fmt.Sprintf("%d_%d%s", userID, time.Now().UnixNano(), ext)
	dst := filepath.Join(dir, name)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, dto.FilePathResponse{Path: "/" + filepath.ToSlash(dst)})
}
