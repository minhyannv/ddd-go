package service

import (
	"context"
	"ddd-go/biz/bo"
	"ddd-go/biz/repository"
	"ddd-go/common/utils"
	"errors"

	"github.com/sirupsen/logrus"
	"strings"
	"time"
)

// UserService 用户服务
type UserService struct {
	userRepo       repository.UserRepository
	passwordHasher PasswordHasher
	logger         *logrus.Logger
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hashedPassword, password string) bool
}

type BCryptHasher struct{}

func (b BCryptHasher) Hash(password string) (string, error) {
	return utils.HashPassword(password)
}

func (b BCryptHasher) Verify(hashedPassword, password string) bool {
	return utils.VerifyPassword(hashedPassword, password)
}

func NewUserService(userRepo repository.UserRepository, logger *logrus.Logger) *UserService {
	return &UserService{
		userRepo:       userRepo,
		passwordHasher: BCryptHasher{},
		logger:         logger,
	}
}

// Register 用户注册
func (s *UserService) Register(ctx context.Context,
	username, email, password, phone string) (*bo.UserBO, error) {

	// 1. 验证参数
	if strings.TrimSpace(username) == "" {
		return nil, errors.New("用户名不能为空")
	}
	if strings.TrimSpace(email) == "" {
		return nil, errors.New("邮箱不能为空")
	}
	if strings.TrimSpace(password) == "" {
		return nil, errors.New("密码不能为空")
	}

	// 2. 检查用户名是否已存在
	exists, err := s.userRepo.ExistsByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("用户名已存在")
	}

	// 3. 检查邮箱是否已存在
	exists, err = s.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("邮箱已存在")
	}

	// 4. 如果提供了手机号，检查是否已存在
	if phone != "" {
		exists, err = s.userRepo.ExistsByPhone(ctx, phone)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("手机号已存在")
		}
	}

	// 5. 密码加密
	hashedPassword, err := s.passwordHasher.Hash(password)
	if err != nil {
		return nil, err
	}

	// 6. 创建业务对象
	user := bo.NewUserBO(username, email, hashedPassword)
	user.Phone = phone

	// 7. 验证业务规则
	if err := user.Validate(); err != nil {
		return nil, err
	}

	// 8. 保存到数据库
	if err := s.userRepo.Save(ctx, user); err != nil {
		s.logger.WithError(err).WithFields(logrus.Fields{
			"username": username,
			"email":    email,
		}).Error("Failed to save user")
		return nil, err
	}

	s.logger.WithFields(logrus.Fields{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
	}).Info("User registered successfully")

	return user, nil
}

// Login 用户登录
func (s *UserService) Login(ctx context.Context,
	identifier, password string) (*bo.UserBO, error) {

	var user *bo.UserBO
	var err error

	// 判断登录标识是用户名还是邮箱
	if strings.Contains(identifier, "@") {
		user, err = s.userRepo.FindByEmail(ctx, identifier)
	} else {
		user, err = s.userRepo.FindByUsername(ctx, identifier)
	}

	if err != nil {
		s.logger.WithError(err).WithField("identifier", identifier).Error("Failed to find user")
		return nil, err
	}
	if user == nil {
		s.logger.WithField("identifier", identifier).Warn("User not found")
		return nil, errors.New("用户不存在")
	}
	if !user.IsActive() {
		s.logger.WithField("user_id", user.ID).Warn("User is disabled")
		return nil, errors.New("用户已被禁用")
	}

	// 验证密码
	if !s.passwordHasher.Verify(user.Password, password) {
		s.logger.WithField("user_id", user.ID).Warn("Invalid password")
		return nil, errors.New("密码错误")
	}

	s.logger.WithFields(logrus.Fields{
		"user_id":  user.ID,
		"username": user.Username,
	}).Info("User logged in successfully")

	return user, nil
}

// GetUserInfo 获取用户信息
func (s *UserService) GetUserInfo(ctx context.Context, userID int64) (*bo.UserBO, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("用户不存在")
	}

	// 敏感信息脱敏
	user.Password = ""
	return user, nil
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(ctx context.Context,
	userID int64, oldPassword, newPassword string) error {

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("用户不存在")
	}
	if !user.IsActive() {
		return errors.New("用户已被禁用")
	}

	// 验证旧密码
	if !s.passwordHasher.Verify(user.Password, oldPassword) {
		return errors.New("原密码错误")
	}

	// 加密新密码
	hashedPassword, err := s.passwordHasher.Hash(newPassword)
	if err != nil {
		return err
	}

	// 修改密码
	user.ChangePassword(hashedPassword)

	// 更新到数据库
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.WithError(err).WithField("user_id", userID).Error("Failed to update password")
		return err
	}

	s.logger.WithField("user_id", userID).Info("Password changed successfully")
	return nil
}

// UpdateUserInfo 更新用户信息
func (s *UserService) UpdateUserInfo(ctx context.Context,
	userID int64, email, phone string) (*bo.UserBO, error) {

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("用户不存在")
	}
	if !user.IsActive() {
		return nil, errors.New("用户已被禁用")
	}

	// 检查邮箱是否已存在（如果修改了邮箱）
	if email != "" && email != user.Email {
		exists, err := s.userRepo.ExistsByEmail(ctx, email)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("邮箱已存在")
		}
		user.Email = email
	}

	// 检查手机号是否已存在（如果修改了手机号）
	if phone != "" && phone != user.Phone {
		exists, err := s.userRepo.ExistsByPhone(ctx, phone)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("手机号已存在")
		}
		user.Phone = phone
	}

	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// DisableUser 禁用用户
func (s *UserService) DisableUser(ctx context.Context, userID int64) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("用户不存在")
	}

	user.Disable()

	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.WithError(err).WithField("user_id", userID).Error("Failed to disable user")
		return err
	}

	s.logger.WithField("user_id", userID).Info("User disabled successfully")
	return nil
}

// EnableUser 启用用户
func (s *UserService) EnableUser(ctx context.Context, userID int64) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("用户不存在")
	}

	user.Enable()

	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.WithError(err).WithField("user_id", userID).Error("Failed to enable user")
		return err
	}

	s.logger.WithField("user_id", userID).Info("User enabled successfully")
	return nil
}

// GetUserList 获取用户列表
func (s *UserService) GetUserList(ctx context.Context,
	page, size int, status *int8) ([]*bo.UserBO, int64, error) {

	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	if status != nil {
		return s.userRepo.FindByStatus(ctx, *status, page, size)
	}

	return s.userRepo.FindAll(ctx, page, size)
}
