// Package postgres opens the database and shares transactions through the context.
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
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
	config, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	config.Tracer = tracer{}
	sqlDB := stdlib.OpenDB(*config)
	pool, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger:                 logger.Discard, // GORM would log parameters, which include emails
		SkipDefaultTransaction: true,
	})
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	sqlDB.SetMaxOpenConns(maxConnections)
	sqlDB.SetMaxIdleConns(maxConnections)
	sqlDB.SetConnMaxLifetime(maxConnAge)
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

// Close closes the pool, after which no handle from From works.
func (d *DB) Close() error {
	conns, err := d.pool.DB()
	if err != nil {
		return err
	}
	return conns.Close()
}
