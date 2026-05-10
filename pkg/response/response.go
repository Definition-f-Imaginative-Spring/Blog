package response

import (
	appErr "Blog/pkg/errors"
	"errors"
	"math"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"msg"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Code:    appErr.CodeSuccess,
		Message: appErr.GetMessage(appErr.CodeSuccess),
		Data:    data,
	})
}

// SuccessWithMessage 成功响应（自定义消息）
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(200, Response{
		Code:    appErr.CodeSuccess,
		Message: message,
		Data:    data,
	})
}

// PageRequest 分页请求参数
type PageRequest struct {
	Page int `form:"page" json:"page" binding:"required,min=1"`          // 页码，从1开始
	Size int `form:"size" json:"size" binding:"required,min=1,max=1000"` // 每页大小，最大100
}

// PageResponse 分页响应结构
type PageResponse struct {
	List     interface{} `json:"list"`     // 数据列表
	Total    int64       `json:"total"`    // 总记录数
	Page     int         `json:"page"`     // 当前页码
	PageSize int         `json:"pageSize"` // 每页大小
	Pages    int         `json:"pages"`    // 总页数
}

// NewPageResponse 创建分页响应
func NewPageResponse(list interface{}, total int64, page, pageSize int) *PageResponse {
	pages := int(math.Ceil(float64(total) / float64(pageSize)))
	return &PageResponse{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
	}
}

// Error 错误响应
func Error(c *gin.Context, code int, message string) {
	c.JSON(code, Response{
		Code:    code,
		Message: message,
	})
}

// BizError 业务错误响应
func BizError(c *gin.Context, err error) {
	var bizErr *appErr.BizError
	if errors.As(err, &bizErr) {
		c.JSON(200, Response{
			Code:    bizErr.Code,
			Message: bizErr.Message,
		})
		return
	}
	// 其他错误类型
	Error(c, appErr.CodeInternalError, appErr.GetMessage(appErr.CodeInternalError))
}

// BadRequest 400 错误
func BadRequest(c *gin.Context, message string) {
	Error(c, appErr.CodeBadRequest, message)
}

// Unauthorized 401 错误
func Unauthorized(c *gin.Context, message string) {
	Error(c, appErr.CodeUnauthorized, message)
}

// Forbidden 403 错误
func Forbidden(c *gin.Context, message string) {
	Error(c, appErr.CodeForbidden, message)
}

// NotFound 404 错误
func NotFound(c *gin.Context, message string) {
	Error(c, appErr.CodeNotFound, message)
}

// InternalError 500 错误
func InternalError(c *gin.Context, message string) {
	Error(c, appErr.CodeInternalError, message)
}
