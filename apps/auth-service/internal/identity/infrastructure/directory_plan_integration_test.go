//go:build integration

package infrastructure

import (
	"context"
	"os"
	"strings"
	"testing"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

func TestDirectoryReadsUseThePrimaryKey(t *testing.T) {
	db, err := postgres.Open(os.Getenv("AUTH_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	const id = "'00000000-0000-0000-0000-000000000000'"
	for _, query := range []string{
		strings.NewReplacer("id < ?", "id < "+id, "LIMIT ?", "LIMIT 21").Replace(listActive),
		strings.Replace(findPublic, "?", id, 1),
	} {
		var plan []string
		err := db.InTx(t.Context(), func(ctx context.Context) error {
			// Tables are nearly empty here, so ask whether the index could serve the query in order.
			for _, scan := range []string{"seqscan", "bitmapscan"} {
				if err := db.From(ctx).Exec("SET LOCAL enable_" + scan + " = off").Error; err != nil {
					return err
				}
			}
			return db.From(ctx).Raw("EXPLAIN " + query).Scan(&plan).Error
		})
		got := strings.Join(plan, "\n")
		// A sort would mean reading every user before returning a page.
		if err != nil || !strings.Contains(got, "users_pkey") || strings.Contains(got, "Sort") {
			t.Errorf("%s\nerr %v, plan:\n%s", query, err, got)
		}
	}
}
