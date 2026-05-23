package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"nongma-connect.com/api_v2/internal/domain/entity"
	"nongma-connect.com/api_v2/internal/domain/repository"
)

type JWTSecret string

type AuthUsecase interface {
	Login(ctx context.Context, username, password string) (string, error)
	SocialLogin(ctx context.Context, provider string, code string) (string, error)
}

type authUsecaseImpl struct {
	userRepo   repository.UserRepository
	cacheRepo  repository.AuthCacheRepository
	googleRepo repository.GoogleRepository
	jwtSecret  string
}

// SocialLogin implements [AuthUsecase].
func (u *authUsecaseImpl) SocialLogin(ctx context.Context, provider string, code string) (string, error) {

	var socialProfile *entity.SocialProfile
	var err error

	// Get Social Profile
	switch provider {
	case "google":
		socialProfile, err = u.googleRepo.GetProfile(ctx, code)

	default:
		return "", errors.New("unsupported provider")
	}

	if socialProfile == nil || err != nil {
		return "", err
	}

	// Check if user already exists
	user, err := u.userRepo.GetByEmail(ctx, socialProfile.Email)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			user, err = u.userRepo.CreateUserFormSocial(ctx, socialProfile)
			if err != nil {

				return "", err
			}
		} else {
			return "", fmt.Errorf("database error: %w", err)
		}
	}

	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":      user.Uid,
		"user_type":    user.UserTypeName,
		"display_name": user.DisplayName,
		"exp":          time.Now().Add(time.Hour * 24).Unix(),
	})

	return token.SignedString([]byte(u.jwtSecret))
}

func (u *authUsecaseImpl) Login(ctx context.Context, email, password string) (string, error) {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil || user == nil {
		return "", errors.New("invalid credentials")
	}

	// Compare Bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":   user.Uid,
		"user_type": user.UserTypeName,
		"exp":       time.Now().Add(time.Hour * 24).Unix(),
	})

	return token.SignedString([]byte(u.jwtSecret))
}

func NewAuthUsecase(repo repository.UserRepository, cache repository.AuthCacheRepository, secret JWTSecret, googleRepo repository.GoogleRepository) AuthUsecase {
	return &authUsecaseImpl{userRepo: repo, cacheRepo: cache, jwtSecret: string(secret), googleRepo: googleRepo}
}
