package infrastructure

import (
	"crypto/ecdsa"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
)

const (
	tokenIssuer   = "auth-service"
	tokenAudience = "api-gateway"
	tokenLifetime = time.Hour
)

// Tokens signs access tokens with ES256.
type Tokens struct {
	key  *ecdsa.PrivateKey
	kid  string
	jwks []byte
	now  func() time.Time
}

// NewTokens loads the signing key from its PKCS#8 PEM form.
func NewTokens(pemKey string, now func() time.Time) (Tokens, error) {
	key, err := parseSigningKey(pemKey)
	if err != nil {
		return Tokens{}, err
	}
	jwk, err := newPublicJWK(&key.PublicKey)
	if err != nil {
		return Tokens{}, err
	}
	jwks, err := jwksDocument(jwk)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{key: key, kid: jwk.Kid, jwks: jwks, now: now}, nil
}

// Issue implements application.TokenIssuer.
func (t Tokens) Issue(userID uuid.UUID, sessionVersion int32) (application.AccessToken, error) {
	// JWT times have whole seconds, and the reported expiry must match the claim.
	issuedAt := t.now().Truncate(time.Second)
	expiresAt := issuedAt.Add(tokenLifetime)
	// MapClaims keeps aud a plain string, as the contract states it.
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": tokenIssuer, "aud": tokenAudience, "sub": userID.String(),
		"iat": issuedAt.Unix(), "exp": expiresAt.Unix(), "sv": sessionVersion,
	})
	token.Header["kid"] = t.kid
	signed, err := token.SignedString(t.key)
	if err != nil {
		return application.AccessToken{}, fmt.Errorf("sign access token: %w", err)
	}
	return application.AccessToken{Value: signed, ExpiresAt: expiresAt}, nil
}

// JWKS returns the public keys that verify the tokens.
func (t Tokens) JWKS() []byte { return t.jwks }
