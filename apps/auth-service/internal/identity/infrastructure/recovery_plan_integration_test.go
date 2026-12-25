//go:build integration

package infrastructure

import (
	"context"
	"os"
	"strings"
	"testing"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

func assertPlans(t *testing.T, cases []struct{ query, index string }) {
	t.Helper()
	db, err := postgres.Open(os.Getenv("AUTH_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, c := range cases {
		var plan []string
		err := db.InTx(t.Context(), func(ctx context.Context) error {
			// Tables are nearly empty here, so ask which index could serve the query.
			if err := db.From(ctx).Exec("SET LOCAL enable_seqscan = off").Error; err != nil {
				return err
			}
			return db.From(ctx).Raw("EXPLAIN " + c.query).Scan(&plan).Error
		})
		if err != nil || !strings.Contains(strings.Join(plan, "\n"), c.index) {
			t.Errorf("%s\nwant %s, err %v, plan:\n%s", c.query, c.index, err, strings.Join(plan, "\n"))
		}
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
