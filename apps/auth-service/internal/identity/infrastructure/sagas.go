package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

const (
	startSaga = `INSERT INTO signup_sagas (user_id, status, deadline_at) VALUES (?, 'started', now() + make_interval(secs => ?))`
	// The status is written in the query so the planner can match the partial index.
	overdueSagas = `SELECT user_id FROM signup_sagas WHERE status = 'started' AND deadline_at <= now() ORDER BY deadline_at LIMIT ?`
	finishSaga   = `UPDATE signup_sagas SET status = ?, updated_at = now() WHERE user_id = ? AND status = 'started'`
)

// Sagas stores registration state in PostgreSQL.
type Sagas struct{ DB *postgres.DB }

// Start implements application.Sagas. The deadline is set and judged by the database's clock.
func (s Sagas) Start(ctx context.Context, userID uuid.UUID, timeout time.Duration) error {
	err := s.DB.From(ctx).Exec(startSaga, userID, timeout.Seconds()).Error
	if err != nil {
		return fmt.Errorf("start saga: %w", err)
	}
	return nil
}

// Finish implements application.Sagas. The status in the condition makes concurrent endings
// wait for each other, and only the first one changes the row.
func (s Sagas) Finish(ctx context.Context, userID uuid.UUID, status domain.SagaStatus) (bool, error) {
	result := s.DB.From(ctx).Exec(finishSaga, string(status), userID)
	if result.Error != nil {
		return false, fmt.Errorf("finish saga: %w", result.Error)
	}
	return result.RowsAffected == 1, nil
}

// Overdue implements application.Sagas.
func (s Sagas) Overdue(ctx context.Context, limit int) (users []uuid.UUID, err error) {
	if err := s.DB.From(ctx).Raw(overdueSagas, limit).Scan(&users).Error; err != nil {
		return nil, fmt.Errorf("select overdue sagas: %w", err)
	}
	return users, nil
}
