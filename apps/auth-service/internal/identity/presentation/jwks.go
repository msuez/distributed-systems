package presentation

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"distributed-systems/apps/auth-service/internal/platform/ops"
)

// JWKSRoute publishes the keys that verify access tokens. Verifiers may cache them for 5 minutes.
func JWKSRoute(document []byte) ops.Route {
	return ops.Route{Path: "/.well-known/jwks.json", Handler: func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=300")
		c.Data(http.StatusOK, "application/json", document)
	}}
}
