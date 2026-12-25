//go:build integration

package infrastructure_test

import (
	"context"
	"strings"
	"testing"
)

func TestQueriesUseTheirIndexes(t *testing.T) {
	db, _ := setup(t)
	for query, index := range map[string]string{
		"SELECT * FROM users WHERE email = 'a@b.c' AND status <> 'rejected'": "users_email_key",
		"SELECT * FROM users ORDER BY id DESC LIMIT 20":                      "users_pkey",
		"DELETE FROM idempotency_keys WHERE expires_at < now()":              "idempotency_keys_expires_at_idx",
	} {
		var plan []string
		err := db.InTx(t.Context(), func(ctx context.Context) error {
			// Tables are nearly empty here, so ask which index could serve the query.
			if err := db.From(ctx).Exec("SET LOCAL enable_seqscan = off").Error; err != nil {
				return err
			}
			return db.From(ctx).Raw("EXPLAIN " + query).Scan(&plan).Error
		})
		if err != nil || !strings.Contains(strings.Join(plan, "\n"), index) {
			t.Errorf("%s\nwant %s, err %v, plan:\n%s", query, index, err, strings.Join(plan, "\n"))
		}
	}
}
