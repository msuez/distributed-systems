//go:build integration

package infrastructure_test

import (
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"sync"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

// cuttableDB connects through a local proxy, so the test can take the database away.
func cuttableDB(t *testing.T) (db *postgres.DB, cut func()) {
	t.Helper()
	target, err := url.Parse(os.Getenv("AUTH_DATABASE_URL"))
	if err != nil {
		t.Fatal("AUTH_DATABASE_URL is not a URL")
	}
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var open []net.Conn
	upstreamAddr := target.Host
	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			server, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", upstreamAddr)
			if err != nil {
				_ = client.Close()
				continue
			}
			mu.Lock()
			open = append(open, client, server)
			mu.Unlock()
			go func() { _, _ = io.Copy(server, client) }()
			go func() { _, _ = io.Copy(client, server) }()
		}
	}()
	proxied := *target
	proxied.Host = listener.Addr().String()
	db, err = postgres.Open(proxied.String())
	if err != nil {
		t.Fatal(err)
	}
	cut = func() {
		_ = listener.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, conn := range open {
			_ = conn.Close()
		}
	}
	t.Cleanup(cut)
	return db, cut
}

func TestReadsReportADatabaseOutage(t *testing.T) {
	db, cut := cuttableDB(t)
	cut()
	users := infrastructure.Users{DB: db}
	_, byEmail := users.FindByEmail(t.Context(), "a@b.c")
	_, byID := users.FindByID(t.Context(), uuid.New())
	for _, err := range []error{byEmail, byID} {
		if !errors.Is(err, application.ErrUnavailable) {
			t.Errorf("got %v, want ErrUnavailable", err)
		}
	}
}
