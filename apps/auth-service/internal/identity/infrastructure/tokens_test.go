package infrastructure_test

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

func pemOf(t *testing.T, key crypto.PrivateKey) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func newKey(t *testing.T, curve elliptic.Curve) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// coordinates returns x and y as RFC 7518 encodes them: 32 bytes each, base64url.
func coordinates(t *testing.T, key *ecdsa.PrivateKey) (x, y string) {
	t.Helper()
	point, err := key.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	return encode(point[1:33]), encode(point[33:])
}

// thumbprint is the RFC 7638 identifier: required members in order, without spaces.
func thumbprint(t *testing.T, key *ecdsa.PrivateKey) string {
	x, y := coordinates(t, key)
	sum := sha256.Sum256(fmt.Appendf(nil, `{"crv":"P-256","kty":"EC","x":"%s","y":"%s"}`, x, y))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func TestIssuedTokenCarriesTheContractClaims(t *testing.T) {
	key := newKey(t, elliptic.P256())
	now := time.Date(2026, 1, 2, 3, 4, 5, 600_000_000, time.UTC)
	tokens, err := infrastructure.NewTokens(pemOf(t, key), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	userID := uuid.New()
	token, err := tokens.Issue(userID, 7)
	if err != nil {
		t.Fatal(err)
	}
	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(token.Value, claims,
		func(*jwt.Token) (any, error) { return &key.PublicKey, nil },
		jwt.WithValidMethods([]string{"ES256"}), jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("token does not verify: %v", err)
	}
	iat := float64(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC).Unix())
	want := jwt.MapClaims{
		"iss": "auth-service", "aud": "api-gateway", "sub": userID.String(),
		"iat": iat, "exp": iat + 3600, "sv": float64(7),
	}
	if !maps.Equal(claims, want) {
		t.Errorf("claims = %v, want %v", claims, want)
	}
	if parsed.Header["kid"] != thumbprint(t, key) {
		t.Errorf("kid = %v, want the thumbprint", parsed.Header["kid"])
	}
	if !token.ExpiresAt.Equal(time.Unix(int64(iat)+3600, 0)) {
		t.Errorf("expires at %v, want the exp claim", token.ExpiresAt)
	}
}

func TestJWKSPublishesOnlyThePublicKey(t *testing.T) {
	key := newKey(t, elliptic.P256())
	tokens, err := infrastructure.NewTokens(pemOf(t, key), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	var set struct{ Keys []map[string]string }
	if err := json.Unmarshal(tokens.JWKS(), &set); err != nil || len(set.Keys) != 1 {
		t.Fatalf("document %q: %v", tokens.JWKS(), err)
	}
	x, y := coordinates(t, key)
	want := map[string]string{
		"kty": "EC", "crv": "P-256", "x": x, "y": y, "kid": thumbprint(t, key), "use": "sig", "alg": "ES256",
	}
	// Comparing the whole key proves that no private member, such as d, is there.
	if !maps.Equal(set.Keys[0], want) {
		t.Errorf("members %v, want %v", slices.Sorted(maps.Keys(set.Keys[0])), want)
	}
}

func TestSigningKeyMustBeAPKCS8P256Key(t *testing.T) {
	sec1, err := x509.MarshalECPrivateKey(newKey(t, elliptic.P256()))
	if err != nil {
		t.Fatal(err)
	}
	_, other, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	valid := pemOf(t, newKey(t, elliptic.P256()))
	for name, value := range map[string]string{
		"empty":         "",
		"not PEM":       "hunter2-secret-value",
		"bad DER":       "-----BEGIN PRIVATE KEY-----\naHVudGVyMg==\n-----END PRIVATE KEY-----\n",
		"SEC1":          string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: sec1})),
		"another curve": pemOf(t, newKey(t, elliptic.P384())),
		"another type":  pemOf(t, other),
		"two keys":      valid + valid,
	} {
		_, err := infrastructure.NewTokens(value, time.Now)
		if err == nil {
			t.Errorf("%s: accepted", name)
			continue
		}
		if !strings.Contains(err.Error(), "JWT_PRIVATE_KEY") {
			t.Errorf("%s: error %q does not name the variable", name, err)
		}
		body := strings.Split(value, "\n")
		if len(body) > 1 && strings.Contains(err.Error(), body[1]) || value != "" && strings.Contains(err.Error(), value) {
			t.Errorf("%s: error prints the value", name)
		}
	}
}
