package do

import (
	"ddd-go/biz/bo"
	"time"
)

// UserDO 用户领域对象（用于数据持久化）
type UserDO struct {
	ID        int64     `gorm:"primaryKey"`
	Username  string    `gorm:"uniqueIndex;size:50;not null"`
	Email     string    `gorm:"uniqueIndex;size:100;not null"`
	Password  string    `gorm:"size:255;not null"`
	Phone     string    `gorm:"size:20"`
	Status    int8      `gorm:"default:1"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// ToBO 转换为业务对象
func (do *UserDO) ToBO() *bo.UserBO {
	return &bo.UserBO{
		ID:        do.ID,
		Username:  do.Username,
		Email:     do.Email,
		Password:  do.Password,
		Phone:     do.Phone,
		Status:    do.Status,
		CreatedAt: do.CreatedAt,
		UpdatedAt: do.UpdatedAt,
	}
}

// FromBO 从业务对象转换
func (do *UserDO) FromBO(bo *bo.UserBO) {
	do.ID = bo.ID
	do.Username = bo.Username
	do.Email = bo.Email
	do.Password = bo.Password
	do.Phone = bo.Phone
	do.Status = bo.Status
	do.CreatedAt = bo.CreatedAt
	do.UpdatedAt = bo.UpdatedAt
}
