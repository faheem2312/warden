package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/faheem2312/warden/internal/checker"
	"github.com/prometheus/client_golang/prometheus"
)

type fakeStatus struct {
	ready   bool
	results map[string]checker.Result
}

func (f fakeStatus) Ready() bool                           { return f.ready }
func (f fakeStatus) Snapshot() map[string]checker.Result { return f.results }

func TestHealthzAndRequestID(t *testing.T) {
	h := NewHandler(fakeStatus{}, prometheus.NewRegistry(), nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Error("expected X-Request-ID header to be set")
	}
}

func TestReadyz(t *testing.T) {
	tests := []struct {
		name     string
		ready    bool
		wantCode int
	}{
		{"not ready returns 503", false, http.StatusServiceUnavailable},
		{"ready returns 200", true, http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(fakeStatus{ready: tc.ready}, nil, nil)
			req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("expected %d, got %d", tc.wantCode, rec.Code)
			}
		})
	}
}

func TestStatusEndpoint(t *testing.T) {
	sample := map[string]checker.Result{
		"https://example.com": {
			Target:     "https://example.com",
			Up:         true,
			StatusCode: 200,
			CheckedAt:  time.Now().UTC(),
		},
	}
	h := NewHandler(fakeStatus{ready: true, results: sample}, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Targets map[string]checker.Result `json:"targets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if !payload.Targets["https://example.com"].Up {
		t.Error("expected example.com target to be up")
	}
}