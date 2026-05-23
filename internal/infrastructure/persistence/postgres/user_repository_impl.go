package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"nongma-connect.com/api_v2/internal/domain/entity"
	"nongma-connect.com/api_v2/internal/domain/repository"
)

type userRepositoryImpl struct {
	db     *pgxpool.Pool
	logger *zap.Logger
}

// GetProfileByUserID implements [repository.UserRepository].
func (r *userRepositoryImpl) GetProfileByUserID(ctx context.Context, userID string) (*entity.UserProfile, error) {
	query := `
		SELECT 
			u.id AS uid, 
			u.email,
			g.display_name,
			ut.name AS user_type_name
		FROM profile.general g
		JOIN account.users u ON g.user_id = u.id
		JOIN public.user_types ut ON ut.id = u.user_type_id
		WHERE u.id = $1
	`
	result := &entity.UserProfile{}
	err := r.db.QueryRow(ctx, query, userID).Scan(&result.Uid, &result.Email, &result.DisplayName, &result.UserTypeName)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return result, nil
}

// CreateUserWithProfile implements [repository.UserRepository].
func (r *userRepositoryImpl) CreateUserFormSocial(ctx context.Context, profile *entity.SocialProfile) (*entity.UserProfile, error) {
	// ตรวจสอบก่อนว่า profile ที่ส่งมาเป็น nil หรือไม่
	if profile == nil {
		return nil, fmt.Errorf("social profile is nil")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// ระบุ user_type_id ไปด้วยหาก DB กำหนดเป็น NOT NULL
	// ตรวจสอบว่า email ซ้ำหรือไม่ก่อนทำการ Insert (ซึ่งทำ Unique Constraint ไว้แล้้ว หากซ้ำจะ Error)
	createUserQuery := `INSERT INTO account.users (email, user_type_id) VALUES ($1, (SELECT id FROM public.user_types WHERE name = 'user' LIMIT 1)) RETURNING id`
	var uid string

	if err := tx.QueryRow(ctx, createUserQuery, profile.Email).Scan(&uid); err != nil {
		r.logger.Error("failed to insert user", zap.Error(err))
		return nil, err
	}

	createSocialQuery := `INSERT INTO account.social (user_id, provider_name, provider_id_hash, provider_id_mask) VALUES ($1, $2, $3, $4)`
	// ตรวจสอบค่า profile.ID และ ProviderName ว่าไม่เป็น nil
	if _, err := tx.Exec(ctx, createSocialQuery, uid, profile.ProviderName, profile.ID, "123456"); err != nil {
		r.logger.Error("failed to insert social", zap.Error(err))
		return nil, err
	}

	createProfileQuery := `INSERT INTO profile.general (user_id, display_name, email, avatar) 
                           VALUES ($1, $2, $3, $4) 
                           ON CONFLICT (user_id) 
                           DO UPDATE SET display_name = EXCLUDED.display_name, email = EXCLUDED.email, avatar = EXCLUDED.avatar`

	if _, err := tx.Exec(ctx, createProfileQuery, uid, profile.Name, profile.Email, profile.Picture); err != nil {
		r.logger.Error("failed to insert profile", zap.Error(err))
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &entity.UserProfile{
		Uid:          uid,
		DisplayName:  profile.Name,
		UserTypeName: "user",
		Email:        profile.Email,
	}, nil
}

func (r *userRepositoryImpl) GetByEmail(ctx context.Context, email string) (*entity.UserProfile, error) {
	query := `
        SELECT JSONB_BUILD_OBJECT(
            'uid', u.id,
            'email', u.email,
            'password', u.password,
            'user_type_name', ut.name,
            'display_name', pg.display_name
        )
        FROM account.users u
        INNER JOIN public.user_types ut ON ut.id = u.user_type_id
        INNER JOIN profile.general pg ON pg.user_id = u.id 
        WHERE u.email = $1
    `
	var user entity.UserProfile

	// 📍 pgx v5 จะ Unmarshal JSON ลง Struct ให้ทันที (ถ้า Tag json ใน Struct ตรงกับ Key)
	err := r.db.QueryRow(ctx, query, email).Scan(&user)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("have no user with email %s", email)
		}
		return nil, err
	}
	return &user, nil
}
func NewUserRepository(db *pgxpool.Pool, logger *zap.Logger) repository.UserRepository {
	return &userRepositoryImpl{db: db, logger: logger}
}
