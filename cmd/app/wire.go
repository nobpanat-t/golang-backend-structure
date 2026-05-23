//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"nongma-connect.com/api_v2/internal/handler/http"
	"nongma-connect.com/api_v2/internal/infrastructure/config"
	"nongma-connect.com/api_v2/internal/infrastructure/database"

	"nongma-connect.com/api_v2/internal/infrastructure/logger"
	"nongma-connect.com/api_v2/internal/infrastructure/persistence/postgres"
	"nongma-connect.com/api_v2/internal/infrastructure/persistence/redis"
	"nongma-connect.com/api_v2/internal/infrastructure/persistence/social"
	"nongma-connect.com/api_v2/internal/usecase/auth"
	meterwater "nongma-connect.com/api_v2/internal/usecase/meter_water"
	"nongma-connect.com/api_v2/internal/usecase/user"
)

func provideJWTSecret(cfg *config.Config) auth.JWTSecret {
	return auth.JWTSecret(cfg.JWTSecret)
}

func InitializeApp(cfg *config.Config) (*http.Server, error) {
	wire.Build(
		logger.NewLogger,

		database.NewPostgresPool,

		database.NewRedisClient,
		database.NewRedisHelper,

		redis.NewAuthCacheRepository,
		redis.NewUserCacheRepository,

		postgres.NewUserRepository,
		postgres.NewMeterWaterRepository,
		social.NewSocialRepository,

		auth.NewAuthUsecase,
		user.NewUserUsecase,
		meterwater.NewMeterWaterUsecase,

		http.NewAuthHandler,
		http.NewUserHandler,
		http.NewMeterWaterHandler,

		http.NewServer,
		provideJWTSecret,
	)
	return &http.Server{}, nil
}
