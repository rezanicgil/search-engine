package middleware

import (
	"testing"
	"time"
)

func TestLimitRefillsWithTimeAndIsPerClient(t *testing.T) {
	limiter := newIPLimiter(2)
	start := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

	for _, step := range []struct {
		ip    string
		after time.Duration
		want  bool
	}{
		{"10.0.0.1", 0, true},
		{"10.0.0.1", 0, true},
		{"10.0.0.1", time.Second, false},
		{"10.0.0.2", time.Second, true},
		{"10.0.0.1", 31 * time.Second, true},
		{"10.0.0.1", 32 * time.Second, false},
	} {
		if got := limiter.allow(step.ip, start.Add(step.after)); got != step.want {
			t.Errorf("%s after %s: allowed = %v, want %v", step.ip, step.after, got, step.want)
		}
	}
}

func TestIdleClientsAreForgotten(t *testing.T) {
	limiter := newIPLimiter(60)
	start := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	for _, ip := range []string{"10.0.0.1", "10.0.0.2", "10.0.0.3"} {
		limiter.allow(ip, start)
	}
	limiter.allow("10.0.0.4", start.Add(2*time.Minute))
	if len(limiter.buckets) != 1 {
		t.Errorf("%d clients in memory, want 1", len(limiter.buckets))
	}
}
