package service

import (
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
	"Blog/internal/model/mapper"
	"Blog/internal/repository"
	"Blog/pkg/captcha"
	"Blog/pkg/config"
	"Blog/pkg/email"
	bizerrors "Blog/pkg/errors"
	"Blog/pkg/jwt"
	"Blog/pkg/util"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	userRepo  repository.UserRepository
	roleRepo  repository.RoleRepository
	redisRepo repository.RedisRepository
	menuRepo  repository.MenuRepository
}

func NewAuthService(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	redisRepo repository.RedisRepository,
	menuRepo repository.MenuRepository,
) AuthService {
	return &authService{
		userRepo:  userRepo,
		roleRepo:  roleRepo,
		redisRepo: redisRepo,
		menuRepo:  menuRepo,
	}
}

// RefreshToken 刷新 Token
func (s *authService) RefreshToken(token string) (string, error) {
	claims, err := jwt.ParseTokenAllowExpired(token)
	if err != nil {
		return "", err
	}

	ctx := context.Background()
	key := fmt.Sprintf("refresh_token:%d", claims.UserID)
	refreshToken, err := s.redisRepo.Get(ctx, key)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", bizerrors.New(bizerrors.CodeInvalidToken, "refresh token不存在或已过期")
		}
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取refresh token失败", err)
	}
	uid, err := jwt.RefreshToken(refreshToken)
	if err != nil {
		return "", err
	}
	user, err := s.userRepo.FindByID(uid)
	if err != nil {
		return "", bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取用户信息失败", err)
	}
	if user == nil {
		return "", bizerrors.New(bizerrors.CodeUserNotFound, "用户不存在")
	}
	roles := util.BuildRoles(user)
	newAccessToken, err := jwt.GenerateAccessToken(user.ID, user.Username, roles)
	if err != nil {
		return "", err
	}
	return newAccessToken, nil
}

// SendEmailCode 发送邮箱验证码
func (s *authService) SendEmailCode(emailStr string) error {
	// 1. 生成6位随机数字
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	code := fmt.Sprintf("%06d", rnd.Intn(1000000))

	// 2. 存储到 Redis (有效期5分钟)
	ctx := context.Background()
	key := fmt.Sprintf("email_code:%s", emailStr)
	err := s.redisRepo.Set(ctx, key, code, 5*time.Minute)
	if err != nil {
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "缓存验证码失败", err)
	}

	// 3. 发送邮件
	subject := "您的验证码"
	body := fmt.Sprintf("<h1>您的验证码是: %s</h1><p>有效期5分钟，请勿泄露给他人。</p>", code)
	if err := email.SendEmail(emailStr, subject, body); err != nil {
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "发送邮件失败", err)
	}

	return nil
}

// ResetPassword 重置密码
func (s *authService) ResetPassword(req *request.ResetPasswordRequest) error {
	ctx := context.Background()
	codeKey := fmt.Sprintf("email_code:%s", req.Email)
	cacheCode, err := s.redisRepo.Get(ctx, codeKey)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return bizerrors.New(bizerrors.CodeInvalidParam, "验证码已过期或未发送，请重新获取")
		}
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取验证码缓存失败", err)
	}
	if req.EmailCaptcha != cacheCode {
		return bizerrors.New(bizerrors.CodeInvalidParam, "验证码输入错误，请重新核对")
	}

	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return err
	}
	if user == nil {
		return bizerrors.New(bizerrors.CodeUserNotFound, "该邮箱未注册用户")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)

	if err := s.userRepo.Update(user); err != nil {
		return err
	}
	err = s.redisRepo.Del(ctx, codeKey)
	if err != nil {
		logger.Info("验证码删除失败")
	}

	return nil
}

// Register 用户注册
func (s *authService) Register(req *request.RegisterRequest) error {
	// 检查用户名是否存在
	exists, err := s.userRepo.ExistsByUsername(req.Username)
	if err != nil {
		return err
	}
	if exists {
		return bizerrors.ErrUserAlreadyExists
	}

	// 检查邮箱是否存在
	exists, err = s.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return err
	}
	if exists {
		return bizerrors.New(bizerrors.CodeUserAlreadyExists, "邮箱已被注册")
	}

	//验证邮箱验证码
	ctx := context.Background()
	codeKey := fmt.Sprintf("email_code:%s", req.Email)
	cacheCode, err := s.redisRepo.Get(ctx, codeKey)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return bizerrors.New(bizerrors.CodeInvalidParam, "验证码已过期或未发送，请重新获取")
		}
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "获取验证码缓存失败", err)
	}

	if req.EmailCaptcha != cacheCode {
		return bizerrors.New(bizerrors.CodeInvalidParam, "验证码输入错误，请重新核对")
	}
	if delErr := s.redisRepo.Del(ctx, codeKey); delErr != nil {
		logger.Info("删除验证码失败")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 创建用户
	user := &entity.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Email:    req.Email,
		Status:   1, // 默认正常
	}

	if err := s.userRepo.Create(user); err != nil {
		return err
	}
	// 为注册用户赋默认角色：普通用户（使用角色标识）
	if err := s.userRepo.AssignRoleBySlug(user.ID, "user"); err != nil {
		return err
	}

	return nil
}

// Logout 用户登出
func (s *authService) Logout(userID int) error {
	if userID <= 0 {
		return bizerrors.New(bizerrors.CodeInvalidParam, "无效的用户ID")
	}

	ctx := context.Background()
	key := fmt.Sprintf("logout_at:%d", userID)
	expiration := time.Duration(config.Get().JWT.RefreshHours) * time.Hour

	if err := s.redisRepo.Set(ctx, key, time.Now().Unix(), expiration); err != nil {
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "登出失败", err)
	}

	refreshKey := fmt.Sprintf("refresh_token:%d", userID)
	if err := s.redisRepo.Del(ctx, refreshKey); err != nil {
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "清理refresh token失败", err)
	}
	return nil
}

// Login 用户登录
func (s *authService) Login(req *request.LoginRequest) (*dto.LoginResponse, error) {
	// 校验验证码
	if !captcha.Verify(req.CaptchaID, req.Captcha) {
		return nil, bizerrors.ErrInvalidCaptcha
	}

	// 查找用户并校验存在性
	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		logger.Errorf("按用户名查找用户失败: username=%s, err=%v", req.Username, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "按用户名查找用户失败", err)
	}
	if user == nil {
		return nil, bizerrors.ErrInvalidCredentials
	}

	// 检查用户状态是否启用
	if user.Status != 1 {
		return nil, bizerrors.ErrUserDisabled
	}

	// 验证数据库密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		logger.Errorf("密码验证失败: username=%s, err=%v", req.Username, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInvalidCredentials, "登录失败：密码错误", err)
	}

	// 构建角色列表
	roles := util.BuildRoles(user)
	// 聚合权限和菜单
	permsDTO, menus := util.AggregateUserPermissionsAndMenus(s.roleRepo, user)
	// 构建菜单树
	menuNodes := mapper.BuildMenuTreeFromEntities(menus)

	// 生成 JWT
	token, reToken, err := jwt.GenerateToken(user.ID, user.Username, roles)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	refreshKey := fmt.Sprintf("refresh_token:%d", user.ID)
	refreshExpiration := time.Duration(config.Get().JWT.RefreshHours) * time.Hour
	if err := s.redisRepo.Set(ctx, refreshKey, reToken, refreshExpiration); err != nil {
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "保存refresh token失败", err)
	}

	userResp := mapper.UserToResponse(user)
	// 返回登录响应数据
	return &dto.LoginResponse{
		Token:       token,
		User:        *userResp,
		Permissions: permsDTO,
		MenusTree:   menuNodes,
	}, nil
}
