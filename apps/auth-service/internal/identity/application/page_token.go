package application

import (
	"encoding/base64"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// A page token is the id to continue after. Strict decoding gives each id exactly one token.
var pageTokens = base64.RawURLEncoding.Strict()

// parsePageToken returns the zero id for the first page.
func parsePageToken(token string) (uuid.UUID, error) {
	if token == "" {
		return uuid.Nil, nil
	}
	raw, err := pageTokens.DecodeString(token)
	if err == nil {
		if id, err := uuid.FromBytes(raw); err == nil && id != uuid.Nil {
			return id, nil
		}
	}
	return uuid.Nil, domain.ValidationError{Message: "page token is not valid"}
}

func pageTokenFor(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return pageTokens.EncodeToString(id[:])
}
