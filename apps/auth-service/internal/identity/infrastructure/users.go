package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

const uniqueViolation = "23505"

type userRow struct {
	ID           uuid.UUID `gorm:"primaryKey"`
	Name         string
	Email        string
	PasswordHash string
	Status       string
}

func (userRow) TableName() string { return "users" }

// Users stores accounts in PostgreSQL.
type Users struct{ DB *postgres.DB }

// Add inserts a new account.
func (r Users) Add(ctx context.Context, u domain.User) error {
	row := userRow{ID: u.ID, Name: u.Name, Email: u.Email, PasswordHash: u.PasswordHash, Status: string(u.Status)}
	err := r.DB.From(ctx).Create(&row).Error
	if postgres.IsCode(err, uniqueViolation) {
		return domain.ErrEmailTaken
	}
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}
