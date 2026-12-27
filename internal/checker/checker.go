package checker

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Result represents the outcome of a single HTTP probe.
type Result struct {
	Target     string        `json:"target"`
	Up         bool          `json:"up"`
	StatusCode int           `json:"status_code"`
	Duration   time.Duration `json:"duration_ns"`
	Error      string        `json:"error,omitempty"`
	CheckedAt  time.Time     `json:"checked_at"`
}

// Checker periodically probes HTTP endpoints and records Prometheus metrics.
type Checker struct {
	targets  []string
	interval time.Duration
	client   *http.Client
	logger   *slog.Logger

	mu      sync.RWMutex
	results map[string]Result
	ready   bool

	probeUp       *prometheus.GaugeVec
	probeDuration *prometheus.HistogramVec
	probeTotal    *prometheus.CounterVec
}

// New constructs a Checker and registers its metrics with reg.
func New(targets []string, interval, timeout time.Duration, reg prometheus.Registerer, logger *slog.Logger) *Checker {
	if logger == nil {
		logger = slog.Default()
	}

	c := &Checker{
		targets:  append([]string(nil), targets...),
		interval: interval,
		client: &http.Client{
			Timeout: timeout,
		},
		logger:  logger,
		results: make(map[string]Result, len(targets)),
		probeUp: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "warden_probe_up",
			Help: "Whether the last synthetic HTTP probe succeeded (1 = up, 0 = down).",
		}, []string{"target"}),
		probeDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "warden_probe_duration_seconds",
			Help:    "Duration of synthetic HTTP probes in seconds.",
			Buckets: []float64{0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		}, []string{"target"}),
		probeTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "warden_probe_total",
			Help: "Total number of synthetic HTTP probes executed, labeled by target and status class.",
		}, []string{"target", "status"}),
	}

	if reg != nil {
		reg.MustRegister(c.probeUp, c.probeDuration, c.probeTotal)
	}
	return c
}

// Run performs an initial sweep and continues probing until ctx is canceled.
func (c *Checker) Run(ctx context.Context) {
	c.sweep(ctx)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("checker stopping", "reason", ctx.Err().Error())
			return
		case <-ticker.C:
			c.sweep(ctx)
		}
	}
}

// Ready reports whether at least one full probe sweep has completed.
func (c *Checker) Ready() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ready
}

// Snapshot returns a copy of the latest probe result for each target.
func (c *Checker) Snapshot() map[string]Result {
	c.mu.RLock()
	defer c.mu.RUnlock()

	out := make(map[string]Result, len(c.results))
	for k, v := range c.results {
		out[k] = v
	}
	return out
}

func (c *Checker) sweep(ctx context.Context) {
	var wg sync.WaitGroup
	for _, target := range c.targets {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()
			res := c.probeOnce(ctx, t)
			c.record(res)
		}(target)
	}
	wg.Wait()

	c.mu.Lock()
	c.ready = true
	c.mu.Unlock()
}

func (c *Checker) probeOnce(ctx context.Context, target string) Result {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return Result{
			Target:    target,
			Up:        false,
			Duration:  time.Since(start),
			Error:     err.Error(),
			CheckedAt: time.Now().UTC(),
		}
	}
	req.Header.Set("User-Agent", "warden/1.0")

	resp, err := c.client.Do(req)
	duration := time.Since(start)
	if err != nil {
		return Result{
			Target:    target,
			Up:        false,
			Duration:  duration,
			Error:     err.Error(),
			CheckedAt: time.Now().UTC(),
		}
	}
	// Drain and close so the underlying connection can be reused.
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	up := resp.StatusCode >= 200 && resp.StatusCode < 400
	return Result{
		Target:     target,
		Up:         up,
		StatusCode: resp.StatusCode,
		Duration:   duration,
		CheckedAt:  time.Now().UTC(),
	}
}

func (c *Checker) record(res Result) {
	c.mu.Lock()
	c.results[res.Target] = res
	c.mu.Unlock()

	if res.Up {
		c.probeUp.WithLabelValues(res.Target).Set(1)
	} else {
		c.probeUp.WithLabelValues(res.Target).Set(0)
	}
	c.probeDuration.WithLabelValues(res.Target).Observe(res.Duration.Seconds())
	c.probeTotal.WithLabelValues(res.Target, statusClass(res.StatusCode, res.Error)).Inc()

	if res.Up {
		c.logger.Debug("probe succeeded",
			"target", res.Target,
			"status_code", res.StatusCode,
			"duration_ms", res.Duration.Milliseconds(),
		)
	} else {
		c.logger.Warn("probe failed",
			"target", res.Target,
			"status_code", res.StatusCode,
			"duration_ms", res.Duration.Milliseconds(),
			"error", res.Error,
		)
	}
}

func statusClass(code int, errMsg string) string {
	if errMsg != "" || code == 0 {
		return "error"
	}
	return fmt.Sprintf("%dxx", code/100)
}