package message

import (
	"Blog/internal/middleware"
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/repository"
	"Blog/internal/service"
	"Blog/pkg/response"
	"github.com/gin-gonic/gin"
	"strconv"
)

type Controller struct {
	messageService service.MessageService
	roleRepo       repository.RoleRepository
}

func NewController(messageService service.MessageService, roleRepo repository.RoleRepository) *Controller {
	return &Controller{messageService: messageService, roleRepo: roleRepo}
}

// SendMessage 发送消息
func (ctrl *Controller) SendMessage(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	msgID, err := ctrl.messageService.SendMessage(int64(userID), &req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.AsyncTaskResponse{Queued: true, MsgID: msgID})
}

func (ctrl *Controller) SendSystemMessage(c *gin.Context) {
	var req request.SendSystemMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	msgID, err := ctrl.messageService.SendSystemMessage(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.AsyncTaskResponse{Queued: true, MsgID: msgID})
}

func (ctrl *Controller) GetMessage(c *gin.Context) {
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

	msg, err := ctrl.messageService.GetMessageByID(id, int64(userID))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, msg)
}

// ListReceivedMessages 分页获取接受消息
func (ctrl *Controller) ListReceivedMessages(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.MessageListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	pageResp, err := ctrl.messageService.ListReceivedMessages(int64(userID), &req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, pageResp)
}

// ListSentMessages 获取所有发送的信息
func (ctrl *Controller) ListSentMessages(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.MessageListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	pageResp, err := ctrl.messageService.ListSentMessages(int64(userID), &req)
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, pageResp)
}

func (ctrl *Controller) MarkAsRead(c *gin.Context) {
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

	err = ctrl.messageService.MarkAsRead(id, int64(userID))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

func (ctrl *Controller) MarkAllAsRead(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	err := ctrl.messageService.MarkAllAsRead(int64(userID))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

func (ctrl *Controller) DeleteMessage(c *gin.Context) {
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

	msgID, err := ctrl.messageService.DeleteMessage(id, int64(userID))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.AsyncTaskResponse{Queued: true, MsgID: msgID})
}

func (ctrl *Controller) GetUnreadCount(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	count, err := ctrl.messageService.GetUnreadCount(int64(userID))
	if err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, dto.UnreadCountResponse{UnreadCount: count})
}
