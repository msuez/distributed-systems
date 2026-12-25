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

// Both reads walk the primary key. Ids are UUIDv7, so descending ids are newest first.
const (
	publicColumns = `id, status, name, created_at`
	listActive    = `SELECT ` + publicColumns + ` FROM users WHERE status = 'active' AND id < ? ORDER BY id DESC LIMIT ?`
	findPublic    = `SELECT ` + publicColumns + ` FROM users WHERE id = ?`
)

type publicRow struct {
	ID        uuid.UUID
	Status    string
	Name      string
	CreatedAt time.Time
}

func (r publicRow) user() domain.PublicUser {
	return domain.NewPublicUser(r.ID, domain.Status(r.Status), r.Name, r.CreatedAt)
}

// Directory reads public profiles from PostgreSQL.
type Directory struct{ DB *postgres.DB }

// ListActive implements application.Directory.
func (d Directory) ListActive(ctx context.Context, after uuid.UUID, limit int) (application.UserPage, error) {
	if after == uuid.Nil {
		after = uuid.Max
	}
	var rows []publicRow
	// One row more than asked for tells whether there is a next page.
	if err := d.DB.From(ctx).Raw(listActive, after, limit+1).Scan(&rows).Error; err != nil {
		return application.UserPage{}, readError("list users", err)
	}
	var page application.UserPage
	if len(rows) > limit {
		rows = rows[:limit]
		page.Next = rows[limit-1].ID
	}
	for _, row := range rows {
		page.Users = append(page.Users, row.user())
	}
	return page, nil
}

// Find implements application.Directory.
func (d Directory) Find(ctx context.Context, id uuid.UUID) (domain.PublicUser, error) {
	var row publicRow
	result := d.DB.From(ctx).Raw(findPublic, id).Scan(&row)
	if result.Error != nil {
		return domain.PublicUser{}, readError("select user", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.PublicUser{}, domain.ErrUserNotFound
	}
	return row.user(), nil
}

// readError marks the failures that are worth another attempt.
func readError(operation string, err error) error {
	if postgres.IsUnavailable(err) {
		return fmt.Errorf("%w: %w", application.ErrUnavailable, err)
	}
	return fmt.Errorf("%s: %w", operation, err)
}
