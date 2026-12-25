//go:build integration

package infrastructure

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

var fullTables = []string{
	"SET LOCAL session_replication_role = replica", // the tokens belong to no user
	"INSERT INTO recovery_requests (id, user_id) SELECT gen_random_uuid(), gen_random_uuid() FROM generate_series(1, 5000)",
	`INSERT INTO recovery_tokens (user_id, token_hash, created_at, expires_at)
SELECT gen_random_uuid(), sha256(n::text::bytea), now() - n * interval '1 minute', now() + n * interval '1 minute' FROM generate_series(1, 5000) n`,
	"ANALYZE recovery_requests, recovery_tokens",
	"SET LOCAL enable_seqscan = off", // users has few rows
}

func assertPlans(t *testing.T, cases []struct{ query, index string }) {
	t.Helper()
	db, err := postgres.Open(os.Getenv("AUTH_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	undo := errors.New("roll back")
	err = db.InTx(t.Context(), func(ctx context.Context) error {
		// With hardly any rows every index costs the same, so the plans are taken over full tables.
		for _, prepare := range fullTables {
			if err := db.From(ctx).Exec(prepare).Error; err != nil {
				return err
			}
		}
		for _, c := range cases {
			var plan []string
			if err := db.From(ctx).Raw("EXPLAIN " + c.query).Scan(&plan).Error; err != nil {
				return err
			}
			if !strings.Contains(strings.Join(plan, "\n"), c.index) {
				t.Errorf("%s\nwant %s, plan:\n%s", c.query, c.index, strings.Join(plan, "\n"))
			}
		}
		return undo
	})
	if !errors.Is(err, undo) {
		t.Fatal(err)
	}
}

func TestRecoveryQueriesUseTheirIndexes(t *testing.T) {
	const id = "'00000000-0000-0000-0000-000000000000'"
	assertPlans(t, []struct{ query, index string }{
		{"SELECT id FROM users WHERE email = 'a@b.c' AND status = 'active'", "users_email_key"},
		{"SELECT id, user_id FROM recovery_requests ORDER BY id LIMIT 1", "recovery_requests_pkey"},
		{"DELETE FROM recovery_requests WHERE user_id = " + id, "recovery_requests_user_id_idx"},
		{"UPDATE recovery_tokens SET used_at = now() WHERE user_id = " + id + " AND used_at IS NULL", "recovery_tokens_user_id_created_at_idx"},
		{"SELECT 1 FROM recovery_tokens WHERE user_id = " + id + " AND created_at > now() - interval '5 minutes'", "recovery_tokens_user_id_created_at_idx"},
		{"DELETE FROM recovery_tokens WHERE expires_at < now()", "recovery_tokens_expires_at_idx"},
		{strings.ReplaceAll(usableToken, "?", "'\\x00'"), "recovery_tokens_pkey"},
		{strings.Replace(lockToken, "?", "'\\x00'", 1), "recovery_tokens_pkey"},
	})
}
