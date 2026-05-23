package social

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	googleapi "google.golang.org/api/oauth2/v2"

	"google.golang.org/api/option"
	"nongma-connect.com/api_v2/internal/domain/entity"
	"nongma-connect.com/api_v2/internal/domain/repository"
	"nongma-connect.com/api_v2/internal/infrastructure/config"
)

type googleRepositoryImpl struct {
	config *config.Config
	db     *pgxpool.Pool
	logger *zap.Logger
}

func (s *googleRepositoryImpl) GetProfile(ctx context.Context, authCode string) (*entity.SocialProfile, error) {

	var googleOauthConfig = &oauth2.Config{
		ClientID:     s.config.GOOGLE_CLIENT_ID,
		ClientSecret: s.config.GOOGLE_CLIENT_SECRET,
		Endpoint:     google.Endpoint,
		RedirectURL:  "",
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
	}

	// 1. แลกเปลี่ยน authCode เป็น Token
	token, err := googleOauthConfig.Exchange(ctx, authCode)
	if err != nil {
		return nil, fmt.Errorf("token exchange failed: %w", err)
	}

	// 2. ใช้ googleapi (Alias)
	oauth2Service, err := googleapi.NewService(ctx, option.WithTokenSource(googleOauthConfig.TokenSource(ctx, token)))
	if err != nil {
		return nil, fmt.Errorf("failed to create service: %w", err)
	}

	userInfo, err := oauth2Service.Userinfo.Get().Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	return &entity.SocialProfile{
		ID:           userInfo.Id,
		Email:        userInfo.Email,
		Name:         userInfo.Name,
		Picture:      userInfo.Picture,
		ProviderName: "google",
	}, nil
}

func NewSocialRepository(cfg *config.Config, db *pgxpool.Pool, logger *zap.Logger) repository.GoogleRepository {
	return &googleRepositoryImpl{config: cfg, db: db, logger: logger}
}
