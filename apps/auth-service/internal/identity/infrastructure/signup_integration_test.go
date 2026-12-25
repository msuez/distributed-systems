//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

func setup(t *testing.T) (*postgres.DB, application.Signup) {
	t.Helper()
	db, err := postgres.Open(os.Getenv("AUTH_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	return db, application.Signup{
		Listings:    noListings{},
		Users:       infrastructure.Users{DB: db},
		Hasher:      infrastructure.NewArgon2(),
		Idempotency: infrastructure.Idempotency{DB: db, Secret: []byte("test-secret")},
	}
}

type noListings struct{}

func (noListings) Expire(context.Context) {}

func input() application.SignupInput {
	return application.SignupInput{Name: "Ada", Email: uuid.NewString() + "@example.com", Password: "correct horse"}
}

func countUsers(t *testing.T, db *postgres.DB, email string) (n int64) {
	t.Helper()
	if err := db.From(t.Context()).Table("users").Where("email = ?", email).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestConcurrentSignupsWithOneKeyCreateOneUser(t *testing.T) {
	db, signup := setup(t)
	in, key := input(), uuid.NewString()
	const calls = 50
	ids, replays, errs := make([]uuid.UUID, calls), make([]bool, calls), make([]error, calls)
	var wg sync.WaitGroup
	for i := range calls {
		wg.Go(func() {
			var res application.SignupResult
			res, replays[i], errs[i] = signup.Execute(context.Background(), key, in)
			ids[i] = res.UserID
		})
	}
	wg.Wait()
	first := 0
	for i := range calls {
		if errs[i] != nil {
			t.Fatalf("call %d: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Errorf("call %d returned another user", i)
		}
		if !replays[i] {
			first++
		}
	}
	if n := countUsers(t, db, in.Email); n != 1 || first != 1 {
		t.Errorf("users = %d, original responses = %d, want 1 and 1", n, first)
	}
}

func TestKeyReusedWithAnotherRequest(t *testing.T) {
	_, signup := setup(t)
	in, key := input(), uuid.NewString()
	if _, _, err := signup.Execute(t.Context(), key, in); err != nil {
		t.Fatal(err)
	}
	in.Password = "another password"
	if _, _, err := signup.Execute(t.Context(), key, in); !errors.Is(err, application.ErrKeyReused) {
		t.Fatalf("got %v", err)
	}
}

func TestExpiredKeyCanBeUsedAgain(t *testing.T) {
	db, signup := setup(t)
	key := uuid.NewString()
	if _, _, err := signup.Execute(t.Context(), key, input()); err != nil {
		t.Fatal(err)
	}
	db.From(t.Context()).Exec("UPDATE idempotency_keys SET expires_at = now() - interval '1 second' WHERE key = ?", key)
	if _, replayed, err := signup.Execute(t.Context(), key, input()); err != nil || replayed {
		t.Fatalf("replayed=%v err=%v", replayed, err)
	}
}

func TestFailureIsNotStored(t *testing.T) {
	db, signup := setup(t)
	in, key := input(), uuid.NewString()
	if _, _, err := signup.Execute(t.Context(), uuid.NewString(), in); err != nil {
		t.Fatal(err)
	}
	if _, _, err := signup.Execute(t.Context(), key, in); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("got %v, want ErrEmailTaken", err)
	}
	// Once the email is free, the same key succeeds.
	db.From(t.Context()).Exec("UPDATE users SET status = 'rejected' WHERE email = ?", in.Email)
	if _, replayed, err := signup.Execute(t.Context(), key, in); err != nil || replayed {
		t.Fatalf("replayed=%v err=%v", replayed, err)
	}
}

func TestBusyKeyReportsInProgress(t *testing.T) {
	db, signup := setup(t)
	key := uuid.NewString()
	err := db.InTx(t.Context(), func(ctx context.Context) error {
		if err := db.From(ctx).Exec(`INSERT INTO idempotency_keys (method, key, fingerprint, expires_at)
			VALUES ('signup', ?, '', now() + interval '1 hour')`, key).Error; err != nil {
			return err
		}
		_, _, err := signup.Execute(t.Context(), key, input())
		return err
	})
	if !errors.Is(err, application.ErrInProgress) {
		t.Fatalf("got %v", err)
	}
}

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
