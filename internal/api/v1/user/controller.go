package user

import (
	"Blog/internal/middleware"
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/mapper"
	"Blog/internal/repository"
	"Blog/internal/service"
	"Blog/pkg/response"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	userService service.UserService
	authService service.AuthService
	roleRepo    repository.RoleRepository
}

func NewController(
	userService service.UserService,
	authService service.AuthService,
	roleRepo repository.RoleRepository,
) *Controller {
	return &Controller{
		userService: userService,
		authService: authService,
		roleRepo:    roleRepo,
	}
}

// CreateUser 创建用户
func (ctrl *Controller) CreateUser(c *gin.Context) {
	var req request.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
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

	if err := ctrl.userService.CreateUser(&req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// DeleteUser 删除用户
func (ctrl *Controller) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	if err := ctrl.userService.DeleteUser(int(id)); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// UpdateUser 更新用户
func (ctrl *Controller) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "不存在的id")
		return
	}

	var req request.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求格式错误")
		return
	}

	if err := ctrl.userService.UpdateUser(int(id), &req); err != nil {
		response.BizError(c, err)
		return
	}
	response.Success(c, nil)
}

// GetProfile 获取当前用户信息
func (ctrl *Controller) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	user, err := ctrl.userService.GetUserByID(userID)
	if err != nil {
		response.BizError(c, err)
		return
	}

	userResp := mapper.UserToResponse(user)
	response.Success(c, userResp)
}

// UpdateUsername 修改用户名
func (ctrl *Controller) UpdateUsername(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.UpdateUsernameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	var regexpNoSpace = regexp.MustCompile(`^\S+$`)
	if !regexpNoSpace.MatchString(*req.Username) {
		response.BadRequest(c, "用户名不能包含空格")
		return
	}

	if err := ctrl.userService.UpdateUsername(userID, *req.Username); err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, nil)
}

// ChangePassword 修改密码
func (ctrl *Controller) ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	if req.NewPassword != req.ConfirmPassword {
		response.BadRequest(c, "两次输入的密码不一致")
	}

	if err := ctrl.userService.ChangePassword(userID, &req); err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, nil)
}

// UpdateEmail 修改邮箱
func (ctrl *Controller) UpdateEmail(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req request.UpdateEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	if err := ctrl.userService.UpdateEmail(userID, &req); err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, nil)
}

// UploadAvatar 更新头像
func (ctrl *Controller) UploadAvatar(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "用户未登录")
		return
	}
	file, err := c.FormFile("avatar")
	if err != nil {
		response.BadRequest(c, "缺少文件")
		return
	}

	// 检查文件扩展名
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

	// 检查 Content-Type
	contentType := file.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") {
		response.BadRequest(c, "只允许上传图片文件")
		return
	}

	dir := filepath.Join("uploads", "avatars")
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
	if err := ctrl.userService.UpdateAvatar(userID, filepath.ToSlash(dst)); err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, dto.FilePathResponse{Path: "/" + filepath.ToSlash(dst)})
}

// GetUserMenuPermission 获取用户菜单树和权限
func (ctrl *Controller) GetUserMenuPermission(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "未登录")
		return
	}
	userID := userIDInterface.(int)

	resp, err := ctrl.userService.GetUserMenuPermission(userID)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, resp)
}

// ListUsers 分页查用户
func (ctrl *Controller) ListUsers(c *gin.Context) {
	var req request.UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "数据格式有误")
		return
	}

	pageResp, err := ctrl.userService.ListUsers(&req)
	if err != nil {
		response.BizError(c, err)
		return
	}

	response.Success(c, pageResp)
}
