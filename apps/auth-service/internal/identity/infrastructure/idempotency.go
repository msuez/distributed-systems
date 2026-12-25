package infrastructure

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

const lockNotAvailable = "55P03"

// claimKey waits for a concurrent holder of the key, up to the lock timeout, and also takes over
// expired keys. It affects no row when the key already has a stored response.
const claimKey = `
INSERT INTO idempotency_keys AS k (method, key, fingerprint, expires_at)
VALUES (?, ?, ?, now() + interval '24 hours')
ON CONFLICT (method, key) DO UPDATE
SET fingerprint = excluded.fingerprint, response = NULL, expires_at = excluded.expires_at
WHERE k.expires_at < now()`

type storedCall struct {
	Fingerprint []byte
	Response    []byte
}

// Idempotency stores keys next to the data they protect.
type Idempotency struct {
	DB     *postgres.DB
	Secret []byte
}

// Once implements application.Idempotency.
func (i Idempotency) Once(ctx context.Context, call application.KeyedCall, result any, effect func(context.Context) error) (replayed bool, err error) {
	fingerprint, err := i.fingerprint(call.Request)
	if err != nil {
		return false, err
	}
	err = i.DB.InTx(ctx, func(ctx context.Context) error {
		tx := i.DB.From(ctx)
		if err := tx.Exec("SET LOCAL lock_timeout = '800ms'").Error; err != nil {
			return fmt.Errorf("set lock timeout: %w", err)
		}
		claim := tx.Exec(claimKey, call.Method, call.Key, fingerprint)
		if claim.Error != nil {
			if postgres.IsCode(claim.Error, lockNotAvailable) {
				return application.ErrInProgress
			}
			return fmt.Errorf("claim key: %w", claim.Error)
		}
		// The limit is only for a busy key. The effect may wait for its own locks.
		if err := tx.Exec("SET LOCAL lock_timeout = 0").Error; err != nil {
			return fmt.Errorf("reset lock timeout: %w", err)
		}
		if claim.RowsAffected == 0 {
			replayed = true
			return i.load(ctx, call, fingerprint, result)
		}
		if err := effect(ctx); err != nil {
			return err
		}
		return i.store(ctx, call, result)
	})
	if postgres.IsUnavailable(err) {
		return false, fmt.Errorf("%w: %w", application.ErrUnavailable, err)
	}
	return replayed, err
}

func (i Idempotency) load(ctx context.Context, call application.KeyedCall, fingerprint []byte, result any) error {
	var stored storedCall
	err := i.DB.From(ctx).
		Raw("SELECT fingerprint, response FROM idempotency_keys WHERE method = ? AND key = ?", call.Method, call.Key).
		Scan(&stored).Error
	if err != nil {
		return fmt.Errorf("load response: %w", err)
	}
	if !bytes.Equal(stored.Fingerprint, fingerprint) {
		return application.ErrKeyReused
	}
	return json.Unmarshal(stored.Response, result)
}

func (i Idempotency) store(ctx context.Context, call application.KeyedCall, result any) error {
	response, err := json.Marshal(result)
	if err != nil {
		return err
	}
	err = i.DB.From(ctx).
		Exec("UPDATE idempotency_keys SET response = ?::jsonb WHERE method = ? AND key = ?", string(response), call.Method, call.Key).Error
	if err != nil {
		return fmt.Errorf("store response: %w", err)
	}
	return nil
}

// fingerprint is keyed because requests contain passwords, which a plain hash would expose to guessing.
func (i Idempotency) fingerprint(request any) ([]byte, error) {
	encoded, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	mac := hmac.New(sha256.New, i.Secret)
	mac.Write(encoded)
	return mac.Sum(nil), nil
}

// RemoveExpired deletes keys nobody can replay any more.
func (i Idempotency) RemoveExpired(ctx context.Context) error {
	return i.DB.From(ctx).Exec("DELETE FROM idempotency_keys WHERE expires_at < now()").Error
}
