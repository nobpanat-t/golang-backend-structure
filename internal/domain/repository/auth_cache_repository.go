package repository

import "context"

type AuthCacheRepository interface {
	SaveSession(ctx context.Context, userID string, tokenData any) error
}
