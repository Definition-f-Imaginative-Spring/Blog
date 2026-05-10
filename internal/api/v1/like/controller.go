package like

import (
	"Blog/internal/middleware"
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/service"
	"Blog/pkg/response"
	"github.com/gin-gonic/gin"
	"strconv"
)

type Controller struct {
	likeService service.LikeService
}

func NewController(likeService service.LikeService) *Controller {
	return &Controller{likeService: likeService}
}

func (ctrl *Controller) ToggleLike(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.ToggleLikeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	liked, err := ctrl.likeService.ToggleLike(userID, req.ArticleID)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.ToggleLikeResponse{Liked: liked})
}

func (ctrl *Controller) GetLikeCount(c *gin.Context) {
	articleID, err := strconv.Atoi(c.Param("article_id"))
	if err != nil || articleID <= 0 {
		response.BadRequest(c, "不存在的article_id")
		return
	}

	count, err := ctrl.likeService.GetLikeCount(articleID)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.LikeCountResponse{ArticleID: articleID, LikeCount: count})
}

func (ctrl *Controller) IsLiked(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	articleID, err := strconv.Atoi(c.Param("article_id"))
	if err != nil || articleID <= 0 {
		response.BadRequest(c, "不存在的article_id")
		return
	}

	liked, err := ctrl.likeService.IsLiked(userID, articleID)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.LikeStatusResponse{ArticleID: articleID, Liked: liked})
}

func (ctrl *Controller) BatchGetLikeCounts(c *gin.Context) {
	var req request.BatchLikeCountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	counts, err := ctrl.likeService.BatchGetLikeCounts(req.ArticleIDs)
	if err != nil {
		response.BizError(c, err)
		return
	}
	items := make([]dto.LikeCountItem, 0, len(req.ArticleIDs))
	for _, id := range req.ArticleIDs {
		items = append(items, dto.LikeCountItem{
			ArticleID: id,
			LikeCount: counts[id],
		})
	}
	response.Success(c, dto.BatchLikeCountResponse{Items: items})
}

func (ctrl *Controller) BatchCheckLiked(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.BatchCheckLikedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	likedMap, err := ctrl.likeService.BatchCheckLiked(userID, req.ArticleIDs)
	if err != nil {
		response.BizError(c, err)
		return
	}
	items := make([]dto.LikeStatusItem, 0, len(req.ArticleIDs))
	for _, id := range req.ArticleIDs {
		items = append(items, dto.LikeStatusItem{
			ArticleID: id,
			Liked:     likedMap[id],
		})
	}
	response.Success(c, dto.BatchLikeStatusResponse{Items: items})
}
