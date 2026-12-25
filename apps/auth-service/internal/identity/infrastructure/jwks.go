package infrastructure

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

const coordinateLength = 32

// publicJWK has public members only, so the private key cannot leak through it.
type publicJWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
}

func newPublicJWK(key *ecdsa.PublicKey) (publicJWK, error) {
	// The uncompressed point is one marker byte followed by x and y.
	point, err := key.Bytes()
	if err != nil {
		return publicJWK{}, fmt.Errorf("encode public key: %w", err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	jwk := publicJWK{
		Kty: "EC", Crv: "P-256", Use: "sig", Alg: "ES256",
		X: encode(point[1 : 1+coordinateLength]), Y: encode(point[1+coordinateLength:]),
	}
	// RFC 7638: hash the required members, in this order and without spaces.
	sum := sha256.Sum256(fmt.Appendf(nil, `{"crv":%q,"kty":%q,"x":%q,"y":%q}`, jwk.Crv, jwk.Kty, jwk.X, jwk.Y))
	jwk.Kid = encode(sum[:])
	return jwk, nil
}

func jwksDocument(key publicJWK) ([]byte, error) {
	return json.Marshal(map[string][]publicJWK{"keys": {key}})
}
