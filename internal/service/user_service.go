package service

import (
	"Blog/internal/model/dto/request"
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
	"Blog/internal/model/mapper"
	"Blog/internal/repository"
	bizerrors "Blog/pkg/errors"
	"Blog/pkg/response"
	"Blog/pkg/util"
	"fmt"
	"github.com/bytedance/gopkg/util/logger"
	"golang.org/x/crypto/bcrypt"
	"os"
	"strconv"
	"strings"
)

type userService struct {
	userRepo  repository.UserRepository
	redisRepo repository.RedisRepository
	roleRepo  repository.RoleRepository
}

func NewUserService(userRepo repository.UserRepository, redisRepo repository.RedisRepository, roleRepo repository.RoleRepository) UserService {
	return &userService{
		userRepo:  userRepo,
		redisRepo: redisRepo,
		roleRepo:  roleRepo,
	}

}

// GetUserByID 根据 ID 获取用户
func (s *userService) GetUserByID(id int) (*entity.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, bizerrors.ErrUserNotFound
	}
	return user, nil
}

// GetUserByUsername 根据用户名获取用户
func (s *userService) GetUserByUsername(username string) (*entity.User, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, bizerrors.ErrUserNotFound
	}
	return user, nil
}

// UpdateAvatar 更新头像
func (s *userService) UpdateAvatar(id int, avatarPath string) error {
	user, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	if user.Avatar != "" && user.Avatar != avatarPath {
		if err := os.Remove(user.Avatar); err != nil {
			if !os.IsNotExist(err) {
				logger.Error(fmt.Sprintf("删除旧头像失败: %s, error: %v", user.Avatar, err))
			}
		}
	}

	user.Avatar = avatarPath
	return s.userRepo.Update(user)
}

// UpdateUsername 修改用户名
func (s *userService) UpdateUsername(id int, username string) error {
	user, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	if user.Username == username {
		return nil
	}

	exists, err := s.userRepo.ExistsByUsername(username)
	if err != nil {
		return err
	}
	if exists {
		return bizerrors.ErrUserAlreadyExists
	}

	user.Username = username
	return s.userRepo.Update(user)
}

// ChangePassword 修改密码
func (s *userService) ChangePassword(id int, req *request.ChangePasswordRequest) error {
	user, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return bizerrors.ErrInvalidCredentials
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)
	if err := s.userRepo.Update(user); err != nil {
		return err
	}

	return nil
}

// ListUsers 分页获取用户列表
func (s *userService) ListUsers(req *request.UserListRequest) (*response.PageResponse, error) {
	// 参数标准化
	page := req.Page
	if page < 1 {
		page = 1
	}
	size := req.Size
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	// 计算偏移量
	offset := (page - 1) * size

	// 查询数据
	var status *int
	if req.Status != "" {
		v, _ := strconv.Atoi(req.Status)
		status = &v
	}
	users, total, err := s.userRepo.List(offset, size, req.Username, req.Email, status)
	if err != nil {
		return nil, err
	}

	list := make([]*dto.UserResponse, 0, len(users))
	for _, user := range users {
		list = append(list, mapper.UserToResponse(user))
	}

	return response.NewPageResponse(list, total, page, size), nil
}

// CreateUser 创建新用户
func (s *userService) CreateUser(req *request.CreateRequest) error {
	exists, err := s.userRepo.ExistsByUsername(req.Username)
	if err != nil {
		return err
	}
	if exists {
		return bizerrors.ErrUserAlreadyExists
	}

	exists, err = s.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return err
	}
	if exists {
		return bizerrors.New(bizerrors.CodeUserAlreadyExists, "邮箱已被注册")
	}

	if req.Password != req.ConfirmPassword {
		return bizerrors.New(bizerrors.CodeInvalidParam, "两次输入的密码不一致")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &entity.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Email:    req.Email,
		Status:   req.Status,
	}
	err = s.userRepo.Create(user)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") ||
			strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return bizerrors.NewDefault(bizerrors.CodeResourceAlreadyExists)
		}
		return bizerrors.NewWithErr(bizerrors.CodeInternalError, "创建用户失败!", err)
	}

	// 根据传入的角色标识赋予角色；未传则默认赋予普通用户
	if req.Roles != nil && len(*req.Roles) > 0 {
		if err := s.userRepo.ReplaceRolesByNames(user.ID, *req.Roles); err != nil {
			return err
		}
	} else {
		if err := s.userRepo.AssignRoleBySlug(user.ID, "user"); err != nil {
			return err
		}
	}

	return nil
}

// DeleteUser 删除用户
func (s *userService) DeleteUser(id int) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return bizerrors.ErrUserNotFound
	}

	if err := s.userRepo.ClearRoles(id); err != nil {
		return err
	}
	return s.userRepo.Delete(id)
}

// UpdateUser 编辑用户
func (s *userService) UpdateUser(id int, req *request.UpdateUserRequest) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return bizerrors.ErrUserNotFound
	}

	if req.Username != nil && *req.Username != user.Username {
		exists, err := s.userRepo.ExistsByUsername(*req.Username)
		if err != nil {
			return err
		}
		if exists {
			return bizerrors.ErrUserAlreadyExists
		}
		user.Username = *req.Username
	}

	if req.Email != nil {
		existing, err := s.userRepo.FindByEmail(*req.Email)
		if err != nil {
			return err
		}
		if existing != nil && existing.ID != id {
			return bizerrors.New(bizerrors.CodeUserAlreadyExists, "邮箱已被注册")
		}
		user.Email = *req.Email
	}

	if req.Status != nil {
		user.Status = *req.Status
	}

	if req.Password != nil && *req.Password != "" {

		if req.ConfirmPassword == nil || *req.Password != *req.ConfirmPassword {
			return bizerrors.New(bizerrors.CodeInvalidParam, "两次输入的密码不一致")
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		user.Password = string(hashedPassword)
	}

	if req.Roles != nil {
		if err := s.userRepo.ReplaceRolesByNames(id, *req.Roles); err != nil {
			return err
		}
	}

	return s.userRepo.Update(user)
}

// UpdateEmail 修改邮箱
func (s *userService) UpdateEmail(id int, req *request.UpdateEmailRequest) error {
	user, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return bizerrors.ErrInvalidCredentials
	}

	// 检查邮箱是否已被使用
	existing, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return err
	}
	if existing != nil && existing.ID != id {
		return bizerrors.New(bizerrors.CodeUserAlreadyExists, "邮箱已被注册")
	}

	// 更新邮箱
	user.Email = req.Email
	return s.userRepo.Update(user)
}

// GetUserMenuPermission 获取用户菜单和权限
func (s *userService) GetUserMenuPermission(userID int) (*dto.UserMenuPermissionResponse, error) {
	// 查找用户并校验存在性
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		logger.Errorf("按ID查找用户失败: userID=%d, err=%v", userID, err)
		return nil, bizerrors.NewWithErr(bizerrors.CodeInternalError, "按ID查找用户失败", err)
	}
	if user == nil {
		return nil, bizerrors.ErrUserNotFound
	}

	// 聚合权限和菜单
	permsDTO, menus := util.AggregateUserPermissionsAndMenus(s.roleRepo, user)
	// 构建菜单树
	menuNodes := mapper.BuildMenuTreeFromEntities(menus)

	return &dto.UserMenuPermissionResponse{
		Permissions: permsDTO,
		MenusTree:   menuNodes,
	}, nil
}
