package redis

import (
	"context"
	"fmt"
	"time"

	"nongma-connect.com/api_v2/internal/domain/entity"
	"nongma-connect.com/api_v2/internal/domain/repository"
	"nongma-connect.com/api_v2/internal/infrastructure/database"
)

const (
	PrefixUserData = "user:data:%s"
)

type userCacheRepositoryImpl struct {
	redis *database.RedisHelper
}

// GetProfileByUserID implements [repository.UserCacheRepository].
func (u *userCacheRepositoryImpl) GetProfile(ctx context.Context, uid string, profile *entity.UserProfile) error {
	key := "user:profile:" + uid
	return u.redis.Get(ctx, key, profile)

}
func (u *userCacheRepositoryImpl) SetProfile(ctx context.Context, uid string, profile *entity.UserProfile) error {
	key := "user:profile:" + uid
	return u.redis.Set(ctx, key, profile, 15*time.Minute)
}

// GetById implements [repository.UserCacheRepository].
func (u *userCacheRepositoryImpl) GetById(ctx context.Context, id string, userData any) error {
	key := fmt.Sprintf(PrefixUserData, id)
	return u.redis.Get(ctx, key, userData)
}

func NewUserCacheRepository(redis *database.RedisHelper) repository.UserCacheRepository {
	return &userCacheRepositoryImpl{redis: redis}
}
