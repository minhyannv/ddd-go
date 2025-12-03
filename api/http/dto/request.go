package dto

import "github.com/go-playground/validator/v10"

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email,max=100"`
	Password string `json:"password" binding:"required,min=6,max=20"`
	Phone    string `json:"phone" binding:"omitempty,len=11"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"` // 用户名或邮箱
	Password   string `json:"password" binding:"required"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=20"`
}

// UpdateUserRequest 更新用户信息请求
type UpdateUserRequest struct {
	Email string `json:"email" binding:"omitempty,email,max=100"`
	Phone string `json:"phone" binding:"omitempty,len=11"`
}

// UserListRequest 用户列表请求
type UserListRequest struct {
	Page   int   `form:"page" binding:"omitempty,min=1"`
	Size   int   `form:"size" binding:"omitempty,min=1,max=100"`
	Status *int8 `form:"status" binding:"omitempty,oneof=0 1"`
}

// Validate 自定义验证
func (r *RegisterRequest) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}

func (r *LoginRequest) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}
