package service

import (
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
)

// AuthService 认证服务接口
type AuthService interface {
	// Login 用户登录
	Login(req *request.LoginRequest) (*dto.LoginResponse, error)
	// RefreshToken 刷新 Token
	RefreshToken(token string) (string, error)
	// SendEmailCode 发送邮箱验证码
	SendEmailCode(email string) error
	// ResetPassword 重置密码
	ResetPassword(req *request.ResetPasswordRequest) error
	// Register 用户注册
	Register(req *request.RegisterRequest) error
	// Logout 用户登出
	Logout(userID int) error
}
