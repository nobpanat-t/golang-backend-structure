package repository

import "context"

type AuditRepository interface {
	SaveAction(ctx context.Context, userID int, action string, details string) error
}
