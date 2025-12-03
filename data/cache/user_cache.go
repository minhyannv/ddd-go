package cache

import (
	"context"
	"ddd-go/biz/bo"
	"encoding/json"
	"fmt"
	"github.com/go-redis/redis/v8"
	"time"
)

const (
	UserCachePrefix = "user:"
	UserTTL         = 30 * time.Minute
)

// UserCache 用户缓存
type UserCache struct {
	redisClient *redis.Client
}

func NewUserCache(redisClient *redis.Client) *UserCache {
	return &UserCache{redisClient: redisClient}
}

func (c *UserCache) GetUserByID(ctx context.Context, id int64) (*bo.UserBO, error) {
	key := fmt.Sprintf("%s%d", UserCachePrefix, id)

	data, err := c.redisClient.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var user bo.UserBO
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (c *UserCache) SetUser(ctx context.Context, user *bo.UserBO) error {
	key := fmt.Sprintf("%s%d", UserCachePrefix, user.ID)

	data, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return c.redisClient.Set(ctx, key, data, UserTTL).Err()
}

func (c *UserCache) DeleteUser(ctx context.Context, id int64) error {
	key := fmt.Sprintf("%s%d", UserCachePrefix, id)
	return c.redisClient.Del(ctx, key).Err()
}

func (c *UserCache) GetUserByUsername(ctx context.Context, username string) (*bo.UserBO, error) {
	// 可以通过二级缓存实现
	key := fmt.Sprintf("%susername:%s", UserCachePrefix, username)
	userID, err := c.redisClient.Get(ctx, key).Int64()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	return c.GetUserByID(ctx, userID)
}

func (c *UserCache) SetUsernameMapping(ctx context.Context, username string, userID int64) error {
	key := fmt.Sprintf("%susername:%s", UserCachePrefix, username)
	return c.redisClient.Set(ctx, key, userID, UserTTL).Err()
}

func (c *UserCache) DeleteUsernameMapping(ctx context.Context, username string) error {
	key := fmt.Sprintf("%susername:%s", UserCachePrefix, username)
	return c.redisClient.Del(ctx, key).Err()
}
