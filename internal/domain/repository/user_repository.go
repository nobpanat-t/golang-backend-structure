package repository

import (
	"context"

	"nongma-connect.com/api_v2/internal/domain/entity"
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*entity.UserProfile, error)
	GetProfileByUserID(ctx context.Context, userID string) (*entity.UserProfile, error)
	CreateUserFormSocial(ctx context.Context, profile *entity.SocialProfile) (*entity.UserProfile, error)
}
