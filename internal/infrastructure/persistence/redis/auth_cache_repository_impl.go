package redis

import (
	"context"
	"fmt"
	"time"

	"nongma-connect.com/api_v2/internal/domain/repository"
	"nongma-connect.com/api_v2/internal/infrastructure/database"
)

const (
	// กำหนด Constant Key แยกตามหมวดหมู่
	PrefixUserSession = "user:session:%s"
)

type authCacheRepositoryImpl struct {
	helper *database.RedisHelper
}

func NewAuthCacheRepository(helper *database.RedisHelper) repository.AuthCacheRepository {
	return &authCacheRepositoryImpl{helper: helper}
}

func (r *authCacheRepositoryImpl) SaveSession(ctx context.Context, userID string, tokenData interface{}) error {
	key := fmt.Sprintf(PrefixUserSession, userID)
	return r.helper.Set(ctx, key, tokenData, 24*time.Hour)
}
