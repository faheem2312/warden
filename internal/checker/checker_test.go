package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func TestCheckerSweepAndSnapshot(t *testing.T) {
	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer healthy.Close()

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failing.Close()

	reg := prometheus.NewRegistry()
	c := New(
		[]string{healthy.URL, failing.URL},
		time.Second,
		500*time.Millisecond,
		reg,
		nil,
	)

	if c.Ready() {
		t.Fatal("expected checker not to be ready before first sweep")
	}

	c.sweep(context.Background())

	if !c.Ready() {
		t.Fatal("expected checker to be ready after first sweep")
	}

	snap := c.Snapshot()
	if len(snap) != 2 {
		t.Fatalf("expected 2 results, got %d", len(snap))
	}
	if !snap[healthy.URL].Up || snap[healthy.URL].StatusCode != http.StatusOK {
		t.Errorf("expected healthy target to be up with 200, got %+v", snap[healthy.URL])
	}
	if snap[failing.URL].Up || snap[failing.URL].StatusCode != http.StatusInternalServerError {
		t.Errorf("expected failing target to be down with 500, got %+v", snap[failing.URL])
	}

	// Ensure Prometheus metrics were collected.
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("failed to gather metrics: %v", err)
	}
	if len(families) < 3 {
		t.Fatalf("expected at least 3 metric families, got %d", len(families))
	}
}