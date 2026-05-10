package comment

import (
	"Blog/internal/middleware"
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/mapper"
	"Blog/internal/repository"
	"Blog/internal/service"
	"Blog/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	commentService service.CommentService
	roleRepo       repository.RoleRepository
	commentRepo    repository.CommentRepository
}

func NewController(commentService service.CommentService, roleRepo repository.RoleRepository, commentRepo repository.CommentRepository) *Controller {
	return &Controller{
		commentService: commentService,
		roleRepo:       roleRepo,
		commentRepo:    commentRepo,
	}
}

// ListByArticle 根据文章分页查评论
func (ctrl *Controller) ListByArticle(c *gin.Context) {
	var req request.CommentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	list, err := ctrl.commentService.ListCommentsByArticle(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, mapper.CommentsToResponse(list))
}

// CountByArticle 根据文章查评论数
func (ctrl *Controller) CountByArticle(c *gin.Context) {
	var req request.CommentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	count, err := ctrl.commentService.CountCommentsByArticle(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, gin.H{"count": count})
}

// GetComment 根据ID获取评论
func (ctrl *Controller) GetComment(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		response.BadRequest(c, "不存在的id")
		return
	}

	comment, err := ctrl.commentService.GetCommentByID(id)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, mapper.CommentToResponse(comment))
}

// CreateComment 创建评论
func (ctrl *Controller) CreateComment(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	msgID, err := ctrl.commentService.CreateComment(userID, &req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.AsyncTaskResponse{Queued: true, MsgID: msgID})
}

// UpdateComment 编辑评论
func (ctrl *Controller) UpdateComment(c *gin.Context) {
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

	var req request.UpdateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	msgID, err := ctrl.commentService.UpdateComment(userID, id, &req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.AsyncTaskResponse{Queued: true, MsgID: msgID})
}

func (ctrl *Controller) DeleteComment(c *gin.Context) {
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

	msgID, err := ctrl.commentService.DeleteComment(userID, id)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.AsyncTaskResponse{Queued: true, MsgID: msgID})
}
