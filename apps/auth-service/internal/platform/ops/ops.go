// Package ops serves the operational HTTP endpoints.
package ops

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const readyTimeout = time.Second

// Route is an extra read-only endpoint served next to the health checks.
type Route struct {
	Path    string
	Handler gin.HandlerFunc
}

// NewServer reports liveness, readiness according to ready, and serves routes.
func NewServer(addr string, ready func(context.Context) error, routes ...Route) *http.Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), readyTimeout)
		defer cancel()
		if err := ready(ctx); err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.Status(http.StatusOK)
	})
	for _, route := range routes {
		r.GET(route.Path, observe(route.Path), route.Handler)
	}
	return &http.Server{
		Addr: addr, Handler: r,
		ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 5 * time.Second, IdleTimeout: time.Minute,
	}
}
