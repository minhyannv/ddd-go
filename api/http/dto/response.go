package dto

import (
	"ddd-go/biz/bo"
	"time"
)

// UserResponse 用户响应
type UserResponse struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Status    int8      `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// UserListResponse 用户列表响应
type UserListResponse struct {
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
	Users []UserResponse `json:"users"`
}

// SuccessResponse 简单响应
type SuccessResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// FromBO 从BO转换
func FromBO(bo *bo.UserBO) UserResponse {
	return UserResponse{
		ID:        bo.ID,
		Username:  bo.Username,
		Email:     bo.Email,
		Phone:     bo.Phone,
		Status:    bo.Status,
		CreatedAt: bo.CreatedAt,
		UpdatedAt: bo.UpdatedAt,
	}
}
