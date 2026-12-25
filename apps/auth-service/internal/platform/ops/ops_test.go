package ops_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"distributed-systems/apps/auth-service/internal/platform/ops"
)

func TestReadinessFollowsDependencies(t *testing.T) {
	for want, dependency := range map[int]error{http.StatusOK: nil, http.StatusServiceUnavailable: errors.New("down")} {
		h := ops.NewServer("", func(context.Context) error { return dependency }).Handler
		for path, code := range map[string]int{"/healthz": http.StatusOK, "/readyz": want} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
			if w.Code != code {
				t.Errorf("%s with dependency %v = %d, want %d", path, dependency, w.Code, code)
			}
		}
	}
}
