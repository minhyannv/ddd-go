package impl

import (
	"context"
	"ddd-go/biz/bo"
	"ddd-go/biz/do"
	"ddd-go/biz/repository"
	"ddd-go/data/cache"
	"ddd-go/data/db"
	"fmt"

	"gorm.io/gorm"
)

// UserRepositoryImpl 用户仓库实现
type UserRepositoryImpl struct {
	db        *gorm.DB
	userCache *cache.UserCache
}

func NewUserRepository(db *gorm.DB, userCache *cache.UserCache) repository.UserRepository {
	return &UserRepositoryImpl{
		db:        db,
		userCache: userCache,
	}
}

func (r *UserRepositoryImpl) Save(ctx context.Context, user *bo.UserBO) error {
	// 开启事务
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 转换为数据模型
		userDO := &do.UserDO{}
		userDO.FromBO(user)

		// 保存到数据库
		if err := tx.Create(userDO).Error; err != nil {
			return fmt.Errorf("failed to save user: %w", err)
		}

		// 更新BO的ID
		user.ID = userDO.ID

		// 保存到缓存
		if err := r.userCache.SetUser(ctx, user); err != nil {
			// 缓存失败不影响主流程，记录日志即可
			// log.Printf("Failed to cache user: %v", err)
		}

		// 保存用户名映射
		if err := r.userCache.SetUsernameMapping(ctx, user.Username, user.ID); err != nil {
			// log.Printf("Failed to cache username mapping: %v", err)
		}

		return nil
	})
}

func (r *UserRepositoryImpl) Update(ctx context.Context, user *bo.UserBO) error {
	// 清理缓存
	if err := r.userCache.DeleteUser(ctx, user.ID); err != nil {
		// log.Printf("Failed to delete user cache: %v", err)
	}
	if err := r.userCache.DeleteUsernameMapping(ctx, user.Username); err != nil {
		// log.Printf("Failed to delete username mapping cache: %v", err)
	}

	// 更新数据库
	userDO := &do.UserDO{}
	userDO.FromBO(user)

	if err := r.db.WithContext(ctx).Save(userDO).Error; err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (r *UserRepositoryImpl) Delete(ctx context.Context, id int64) error {
	// 先查询用户信息
	user, err := r.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// 清理缓存
	if err := r.userCache.DeleteUser(ctx, id); err != nil {
		// log.Printf("Failed to delete user cache: %v", err)
	}
	if user != nil {
		if err := r.userCache.DeleteUsernameMapping(ctx, user.Username); err != nil {
			// log.Printf("Failed to delete username mapping cache: %v", err)
		}
	}

	// 软删除
	if err := r.db.WithContext(ctx).Delete(&db.UserModel{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

func (r *UserRepositoryImpl) FindByID(ctx context.Context, id int64) (*bo.UserBO, error) {
	// 先查缓存
	if user, err := r.userCache.GetUserByID(ctx, id); err == nil && user != nil {
		return user, nil
	}

	// 缓存未命中，查数据库
	var userModel db.UserModel
	if err := r.db.WithContext(ctx).First(&userModel, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find user by id: %w", err)
	}

	// 转换为BO
	userDO := userModel.ToDO()
	userBO := userDO.ToBO()

	// 异步更新缓存
	go func() {
		if err := r.userCache.SetUser(context.Background(), userBO); err != nil {
			// log.Printf("Failed to cache user: %v", err)
		}
		if err := r.userCache.SetUsernameMapping(context.Background(), userBO.Username, userBO.ID); err != nil {
			// log.Printf("Failed to cache username mapping: %v", err)
		}
	}()

	return userBO, nil
}

func (r *UserRepositoryImpl) FindByUsername(ctx context.Context, username string) (*bo.UserBO, error) {
	// 先查缓存
	if user, err := r.userCache.GetUserByUsername(ctx, username); err == nil && user != nil {
		return user, nil
	}

	// 缓存未命中，查数据库
	var userModel db.UserModel
	if err := r.db.WithContext(ctx).
		Where("username = ?", username).
		First(&userModel).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find user by username: %w", err)
	}

	// 转换为BO
	userDO := userModel.ToDO()
	userBO := userDO.ToBO()

	// 异步更新缓存
	go func() {
		if err := r.userCache.SetUser(context.Background(), userBO); err != nil {
			// log.Printf("Failed to cache user: %v", err)
		}
		if err := r.userCache.SetUsernameMapping(context.Background(), username, userBO.ID); err != nil {
			// log.Printf("Failed to cache username mapping: %v", err)
		}
	}()

	return userBO, nil
}

func (r *UserRepositoryImpl) FindByEmail(ctx context.Context, email string) (*bo.UserBO, error) {
	var userModel db.UserModel
	if err := r.db.WithContext(ctx).
		Where("email = ?", email).
		First(&userModel).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}

	userDO := userModel.ToDO()
	return userDO.ToBO(), nil
}

func (r *UserRepositoryImpl) FindByPhone(ctx context.Context, phone string) (*bo.UserBO, error) {
	var userModel db.UserModel
	if err := r.db.WithContext(ctx).
		Where("phone = ?", phone).
		First(&userModel).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find user by phone: %w", err)
	}

	userDO := userModel.ToDO()
	return userDO.ToBO(), nil
}

func (r *UserRepositoryImpl) FindAll(ctx context.Context, page, size int) ([]*bo.UserBO, int64, error) {
	var userModels []db.UserModel
	var total int64

	// 计算偏移量
	offset := (page - 1) * size

	// 查询总数
	if err := r.db.WithContext(ctx).Model(&db.UserModel{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// 分页查询
	if err := r.db.WithContext(ctx).
		Offset(offset).
		Limit(size).
		Order("id DESC").
		Find(&userModels).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to find users: %w", err)
	}

	// 转换为BO列表
	userBOs := make([]*bo.UserBO, len(userModels))
	for i, model := range userModels {
		userDO := model.ToDO()
		userBOs[i] = userDO.ToBO()
	}

	return userBOs, total, nil
}

func (r *UserRepositoryImpl) FindByStatus(ctx context.Context, status int8, page, size int) ([]*bo.UserBO, int64, error) {
	var userModels []db.UserModel
	var total int64

	offset := (page - 1) * size

	// 查询总数
	if err := r.db.WithContext(ctx).
		Model(&db.UserModel{}).
		Where("status = ?", status).
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users by status: %w", err)
	}

	// 分页查询
	if err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Offset(offset).
		Limit(size).
		Order("id DESC").
		Find(&userModels).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to find users by status: %w", err)
	}

	// 转换为BO列表
	userBOs := make([]*bo.UserBO, len(userModels))
	for i, model := range userModels {
		userDO := model.ToDO()
		userBOs[i] = userDO.ToBO()
	}

	return userBOs, total, nil
}

func (r *UserRepositoryImpl) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&db.UserModel{}).
		Where("username = ?", username).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check username exists: %w", err)
	}
	return count > 0, nil
}

func (r *UserRepositoryImpl) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&db.UserModel{}).
		Where("email = ?", email).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check email exists: %w", err)
	}
	return count > 0, nil
}

func (r *UserRepositoryImpl) ExistsByPhone(ctx context.Context, phone string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&db.UserModel{}).
		Where("phone = ?", phone).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check phone exists: %w", err)
	}
	return count > 0, nil
}

func (r *UserRepositoryImpl) BatchSave(ctx context.Context, users []*bo.UserBO) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, user := range users {
			userDO := &do.UserDO{}
			userDO.FromBO(user)

			if err := tx.Create(userDO).Error; err != nil {
				return fmt.Errorf("failed to batch save user: %w", err)
			}

			user.ID = userDO.ID
		}
		return nil
	})
}

func (r *UserRepositoryImpl) BatchUpdate(ctx context.Context, users []*bo.UserBO) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, user := range users {
			userDO := &do.UserDO{}
			userDO.FromBO(user)

			if err := tx.Save(userDO).Error; err != nil {
				return fmt.Errorf("failed to batch update user: %w", err)
			}
		}
		return nil
	})
}
