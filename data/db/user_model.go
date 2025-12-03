package db

import (
	"ddd-go/biz/do"
	"gorm.io/gorm"
	"time"
)

// UserModel GORM数据模型
type UserModel struct {
	ID        int64          `gorm:"primaryKey"`
	Username  string         `gorm:"uniqueIndex;size:50;not null"`
	Email     string         `gorm:"uniqueIndex;size:100;not null"`
	Password  string         `gorm:"size:255;not null"`
	Phone     string         `gorm:"size:20"`
	Status    int8           `gorm:"default:1"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// TableName 指定表名
func (UserModel) TableName() string {
	return "users"
}

// ToDO 转换为领域对象
func (m *UserModel) ToDO() *do.UserDO {
	return &do.UserDO{
		ID:        m.ID,
		Username:  m.Username,
		Email:     m.Email,
		Password:  m.Password,
		Phone:     m.Phone,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

// FromDO 从领域对象转换
func (m *UserModel) FromDO(do *do.UserDO) {
	m.ID = do.ID
	m.Username = do.Username
	m.Email = do.Email
	m.Password = do.Password
	m.Phone = do.Phone
	m.Status = do.Status
	m.CreatedAt = do.CreatedAt
	m.UpdatedAt = do.UpdatedAt
}
