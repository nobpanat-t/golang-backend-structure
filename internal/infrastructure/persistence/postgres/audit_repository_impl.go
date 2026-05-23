package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"nongma-connect.com/api_v2/internal/domain/repository"
)

type auditRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewAuditRepository(db *pgxpool.Pool) repository.AuditRepository {
	return &auditRepositoryImpl{db: db}
}

// SaveAction implements [repository.AuditRepository].
func (a *auditRepositoryImpl) SaveAction(ctx context.Context, userID int, action string, details string) error {
	panic("unimplemented")
}
