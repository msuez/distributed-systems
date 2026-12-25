// Package postgres opens the database and shares transactions through the context.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	maxConnections = 20
	maxConnAge     = 30 * time.Minute
)

type txKey struct{}

// DB hands out the transaction of the current context, or the pool.
type DB struct{ pool *gorm.DB }

// Open connects to url.
func Open(url string) (*DB, error) {
	pool, err := gorm.Open(postgres.Open(url), &gorm.Config{
		Logger:                 logger.Discard, // GORM would log parameters, which include emails
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, err
	}
	conns, err := pool.DB()
	if err != nil {
		return nil, err
	}
	conns.SetMaxOpenConns(maxConnections)
	conns.SetMaxIdleConns(maxConnections)
	conns.SetConnMaxLifetime(maxConnAge)
	return &DB{pool: pool}, nil
}

// From returns the handle to use for ctx.
func (d *DB) From(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return d.pool.WithContext(ctx)
}

// InTx runs fn in a transaction that From finds through the context.
func (d *DB) InTx(ctx context.Context, fn func(context.Context) error) error {
	return d.From(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// Ping checks that the database answers.
func (d *DB) Ping(ctx context.Context) error {
	conns, err := d.pool.DB()
	if err != nil {
		return err
	}
	return conns.PingContext(ctx)
}

// IsCode reports whether err is a PostgreSQL error with the given SQLSTATE.
func IsCode(err error, code string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == code
}
