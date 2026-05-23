package repository

import (
	"context"

	"nongma-connect.com/api_v2/internal/domain/entity"
)

type GoogleRepository interface {
	GetProfile(ctx context.Context, authCode string) (*entity.SocialProfile, error)
}
