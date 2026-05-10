package auth

import (
	"Blog/internal/middleware"
	"Blog/internal/model/dto/request"
	"Blog/internal/service"
	"Blog/pkg/captcha"
	"Blog/pkg/response"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	authService service.AuthService
}

// NewController 创建认证控制器
func NewController(
	authService service.AuthService,
) *Controller {
	return &Controller{
		authService: authService,
	}
}

// Register 注册
func (ctrl *Controller) Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	if req.Password != req.ConfirmPassword {
		response.BadRequest(c, "两次输入的密码不一致")
		return
	}

	qqEmailRegex := regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9_.]{2,14})[a-zA-Z0-9]@qq\.com$`)
	if qqEmailRegex.MatchString(req.Email) == false {
		response.BadRequest(c, "目前仅支持qq邮箱")
		return
	}

	var regexpNoSpace = regexp.MustCompile(`^\S+$`)
	if !regexpNoSpace.MatchString(req.Username) {
		response.BadRequest(c, "用户名不能包含空格")
		return
	}

	if err := ctrl.authService.Register(&req); err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, nil)
}

// Login 用户登录
func (ctrl *Controller) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	var regexpNoSpace = regexp.MustCompile(`^\S+$`)
	if !regexpNoSpace.MatchString(req.Username) {
		response.BadRequest(c, "用户名不能包含空格")
		return
	}

	resp, err := ctrl.authService.Login(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, resp)
}

// ResetPassword 重置密码
func (ctrl *Controller) ResetPassword(c *gin.Context) {
	var req request.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if req.NewPassword != req.ConfirmPassword {
		response.BadRequest(c, "两次输入的密码不一致")
	}
	if err := ctrl.authService.ResetPassword(&req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// RefreshToken 刷新token
func (ctrl *Controller) RefreshToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		response.Unauthorized(c, "缺少Authorization")
		return
	}

	//分割获取原始token
	token := authHeader
	parts := strings.Fields(authHeader)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		token = parts[1]
	}
	if token == "" {
		response.Unauthorized(c, "缺少token")
		return
	}

	newToken, err := ctrl.authService.RefreshToken(token)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, map[string]string{
		"token": newToken,
	})
}

// Logout 登出
func (ctrl *Controller) Logout(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID <= 0 {
		response.Unauthorized(c, "未登录")
		return
	}
	if err := ctrl.authService.Logout(userID); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// SendEmailCode 发送邮箱验证码
func (ctrl *Controller) SendEmailCode(c *gin.Context) {
	var req request.SendEmailCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "邮箱格式错误")
		return
	}

	if err := ctrl.authService.SendEmailCode(req.Email); err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, nil)
}

// GetCaptcha 获取图形验证码
func (ctrl *Controller) GetCaptcha(c *gin.Context) {
	id, b64s, err := captcha.Generate()
	if err != nil {
		response.InternalError(c, "生成图形验证码失败，请刷新重试")
		return
	}
	response.Success(c, map[string]string{
		"captcha_id":  id,
		"captcha_val": b64s,
	})
}
