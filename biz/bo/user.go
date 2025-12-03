package bo

import (
	"errors"
	"strings"
	"time"
)

// UserBO 用户业务对象
type UserBO struct {
	ID        int64
	Username  string
	Email     string
	Password  string // 加密后的密码
	Phone     string
	Status    int8 // 用户状态：0-禁用，1-正常
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewUserBO 创建用户业务对象
func NewUserBO(username, email, password string) *UserBO {
	return &UserBO{
		Username:  username,
		Email:     email,
		Password:  password,
		Status:    1,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// ChangePassword 修改密码
func (u *UserBO) ChangePassword(newPassword string) {
	u.Password = newPassword
	u.UpdatedAt = time.Now()
}

// Disable 禁用用户
func (u *UserBO) Disable() {
	u.Status = 0
	u.UpdatedAt = time.Now()
}

// Enable 启用用户
func (u *UserBO) Enable() {
	u.Status = 1
	u.UpdatedAt = time.Now()
}

// IsActive 用户是否活跃
func (u *UserBO) IsActive() bool {
	return u.Status == 1
}

// Validate 验证用户信息
func (u *UserBO) Validate() error {
	if len(u.Username) < 3 || len(u.Username) > 50 {
		return errors.New("用户名长度必须在3-50个字符之间")
	}

	// 邮箱格式验证
	if !isValidEmail(u.Email) {
		return errors.New("邮箱格式不正确")
	}

	// 密码强度验证
	if !isValidPassword(u.Password) {
		return errors.New("密码必须包含字母和数字，长度6-20位")
	}

	return nil
}

// 辅助验证函数
func isValidEmail(email string) bool {
	// 简化的邮箱验证，实际项目中应使用正则表达式
	return len(email) > 0 && len(email) < 255 &&
		strings.Contains(email, "@") &&
		strings.Contains(email, ".")
}

func isValidPassword(password string) bool {
	if len(password) < 6 || len(password) > 20 {
		return false
	}

	hasLetter := false
	hasDigit := false
	for _, c := range password {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			hasLetter = true
		}
		if c >= '0' && c <= '9' {
			hasDigit = true
		}
	}

	return hasLetter && hasDigit
}
