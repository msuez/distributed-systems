//go:build integration

package infrastructure

import (
	"context"
	"os"
	"strings"
	"testing"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

func TestAccountReadsUseTheirIndexes(t *testing.T) {
	db, err := postgres.Open(os.Getenv("AUTH_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ query, argument, index string }{
		{findByEmail, "'a@b.c'", "users_email_key"},
		{findByID, "'00000000-0000-0000-0000-000000000000'", "users_pkey"},
	} {
		var plan []string
		err := db.InTx(t.Context(), func(ctx context.Context) error {
			// Tables are nearly empty here, so ask which index could serve the query.
			if err := db.From(ctx).Exec("SET LOCAL enable_seqscan = off").Error; err != nil {
				return err
			}
			return db.From(ctx).Raw("EXPLAIN " + strings.Replace(c.query, "?", c.argument, 1)).Scan(&plan).Error
		})
		if err != nil || !strings.Contains(strings.Join(plan, "\n"), c.index) {
			t.Errorf("%s\nwant %s, err %v, plan:\n%s", c.query, c.index, err, strings.Join(plan, "\n"))
		}
	}
}
