package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

// The status predicate is the one of the partial index users_email_key, and it is written in the
// query, not passed as a parameter, so the planner can match it.
//
// Columns are named because a cached "SELECT *" fails once after a migration adds one.
const (
	accountColumns = `id, name, email, password_hash, status, session_version, created_at`
	findByEmail    = `SELECT ` + accountColumns + ` FROM users WHERE email = ? AND status <> 'rejected'`
	findByID       = `SELECT ` + accountColumns + ` FROM users WHERE id = ? AND status <> 'rejected'`
)

// accountRow is read only, so inserting a user leaves the column defaults to the database.
type accountRow struct {
	User           userRow `gorm:"embedded"`
	SessionVersion int32
	CreatedAt      time.Time
}

// FindByEmail implements application.Accounts.
func (r Users) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return r.find(ctx, findByEmail, email)
}

// FindByID implements application.Accounts.
func (r Users) FindByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return r.find(ctx, findByID, id)
}

func (r Users) find(ctx context.Context, query string, argument any) (domain.User, error) {
	var row accountRow
	result := r.DB.From(ctx).Raw(query, argument).Scan(&row)
	if postgres.IsUnavailable(result.Error) {
		return domain.User{}, fmt.Errorf("%w: %w", application.ErrUnavailable, result.Error)
	}
	if result.Error != nil {
		return domain.User{}, fmt.Errorf("select user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.User{}, domain.ErrUserNotFound
	}
	return domain.User{
		ID: row.User.ID, Name: row.User.Name, Email: row.User.Email, PasswordHash: row.User.PasswordHash,
		Status: domain.Status(row.User.Status), SessionVersion: row.SessionVersion, CreatedAt: row.CreatedAt,
	}, nil
}
