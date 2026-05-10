package tag

import (
	"Blog/internal/model/dto/request"
	"Blog/internal/service"
	"Blog/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	tagService service.TagService
}

func NewController(tagService service.TagService) *Controller {
	return &Controller{tagService: tagService}
}

func (ctrl *Controller) ListTags(c *gin.Context) {
	var req request.TagListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	pageResp, err := ctrl.tagService.ListTags(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, pageResp)
}

func (ctrl *Controller) GetTagByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	tag, err := ctrl.tagService.GetTagByID(int(id))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, tag)
}

func (ctrl *Controller) CreateTag(c *gin.Context) {
	var req request.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	tag, err := ctrl.tagService.CreateTag(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, tag)
}

func (ctrl *Controller) UpdateTag(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	var req request.UpdateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	tag, err := ctrl.tagService.UpdateTag(int(id), &req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, tag)
}

func (ctrl *Controller) DeleteTag(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	if err := ctrl.tagService.DeleteTag(int(id)); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

func (ctrl *Controller) FindAllTags(c *gin.Context) {
	tags, err := ctrl.tagService.FindAllTags()
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, tags)
}
