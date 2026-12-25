//go:build integration

package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

// ownDatabase creates and migrates a database for this test alone: the running service relays and
// sweeps whatever it finds, which would disturb the tests of other packages.
func ownDatabase(t *testing.T) string {
	t.Helper()
	target, err := url.Parse(os.Getenv("AUTH_DATABASE_URL"))
	if err != nil {
		t.Fatal("AUTH_DATABASE_URL is not a URL")
	}
	admin, err := postgres.Open(target.String())
	if err != nil {
		t.Fatal(err)
	}
	name := "auth_run_" + strings.ToLower(rand.Text())
	if err := admin.From(t.Context()).Exec("CREATE DATABASE " + name).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.From(context.Background()).Exec("DROP DATABASE " + name + " WITH (FORCE)") })
	target.Path = "/" + name
	db, err := postgres.Open(target.String())
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("../../migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatal("no migrations", err)
	}
	for _, file := range files {
		content, err := os.ReadFile(file) //nolint:gosec // the names come from the migrations folder
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(content), "-- migrate:down")
		if err := db.From(t.Context()).Exec(up).Error; err != nil {
			t.Fatal(file, err)
		}
	}
	return target.String()
}

func signingKey(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}
