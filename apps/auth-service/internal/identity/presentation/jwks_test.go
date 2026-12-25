package presentation_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/identity/presentation"
	"distributed-systems/apps/auth-service/internal/platform/ops"
)

func TestJWKSEndpointServesThePublicKeys(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	private := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	tokens, err := infrastructure.NewTokens(private, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	var routes []ops.Route
	if route := presentation.JWKSRoute(tokens.JWKS()); route.Handler != nil {
		routes = append(routes, route)
	}
	server := ops.NewServer("", func(context.Context) error { return nil }, routes...)
	w := httptest.NewRecorder()
	server.Handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/.well-known/jwks.json", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if cache, kind := w.Header().Get("Cache-Control"), w.Header().Get("Content-Type"); cache != "public, max-age=300" ||
		kind != "application/json" {
		t.Errorf("Cache-Control %q, Content-Type %q", cache, kind)
	}
	var set struct{ Keys []map[string]any }
	if err := json.Unmarshal(w.Body.Bytes(), &set); err != nil || len(set.Keys) != 1 {
		t.Fatalf("body %s: %v", w.Body, err)
	}
	for _, private := range []string{"d", "p", "q", "dp", "dq", "qi", "k"} {
		if _, found := set.Keys[0][private]; found {
			t.Errorf("private member %q is published", private)
		}
	}
}
