package repository

import (
	"context"

	"nongma-connect.com/api_v2/internal/domain/entity"
)

type UserCacheRepository interface {
	GetById(ctx context.Context, id string, userData any) error
	GetProfile(ctx context.Context, uid string, profile *entity.UserProfile) error
	SetProfile(ctx context.Context, uid string, profile *entity.UserProfile) error
}
