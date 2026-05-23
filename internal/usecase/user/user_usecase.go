package user

import (
	"context"

	"nongma-connect.com/api_v2/internal/domain/entity"
	"nongma-connect.com/api_v2/internal/domain/repository"
)

type UserUsecase interface {
	GetUserByEmail(ctx context.Context, email string) (*entity.UserProfile, error)
	GetProfileByUserID(ctx context.Context, userID string) (*entity.UserProfile, error)
}

type userUsecaseImpl struct {
	userRepo  repository.UserRepository
	cacheRepo repository.UserCacheRepository
}

// GetProfileByUserID implements [UserUsecase].
func (u *userUsecaseImpl) GetProfileByUserID(ctx context.Context, userID string) (*entity.UserProfile, error) {

	profile := &entity.UserProfile{}

	// 1. ลองดึงจาก Cache ก่อน (Cache Hit?)
	err := u.cacheRepo.GetProfile(ctx, userID, profile)
	if err == nil {
		// ถ้า err เป็น nil แปลว่าเจอใน Cache คืนค่าได้เลยค่ะ เร็วปรี๊ด!
		return profile, nil
	}

	// 2. ถ้าไม่เจอใน Cache (Cache Miss) ค่อยไปหาใน DB
	profile, err = u.userRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		// ถ้าใน DB ก็ไม่มี หรือมี Error อื่นๆ ให้ return error ออกไปเลยค่ะ
		return nil, err
	}

	_ = u.cacheRepo.SetProfile(ctx, userID, profile)

	return profile, nil
}

// Get User by Email implements [UserUsecase].
func (u *userUsecaseImpl) GetUserByEmail(ctx context.Context, email string) (*entity.UserProfile, error) {
	return u.userRepo.GetByEmail(ctx, email)
}

func NewUserUsecase(repo repository.UserRepository, cache repository.UserCacheRepository) UserUsecase {
	return &userUsecaseImpl{userRepo: repo, cacheRepo: cache}
}
