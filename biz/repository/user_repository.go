package repository

import (
	"context"
	"ddd-go/biz/bo"
)

// UserRepository 用户仓库接口
type UserRepository interface {
	// 基础CRUD操作
	Save(ctx context.Context, user *bo.UserBO) error
	Update(ctx context.Context, user *bo.UserBO) error
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*bo.UserBO, error)

	// 查询操作
	FindByUsername(ctx context.Context, username string) (*bo.UserBO, error)
	FindByEmail(ctx context.Context, email string) (*bo.UserBO, error)
	FindByPhone(ctx context.Context, phone string) (*bo.UserBO, error)

	// 分页查询
	FindAll(ctx context.Context, page, size int) ([]*bo.UserBO, int64, error)
	FindByStatus(ctx context.Context, status int8, page, size int) ([]*bo.UserBO, int64, error)

	// 判断是否存在
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByPhone(ctx context.Context, phone string) (bool, error)

	// 批量操作
	BatchSave(ctx context.Context, users []*bo.UserBO) error
	BatchUpdate(ctx context.Context, users []*bo.UserBO) error
}
