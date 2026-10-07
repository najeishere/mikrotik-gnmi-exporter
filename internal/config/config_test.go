package config

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := Default()
	if cfg.Port != 57400 {
		t.Errorf("Default port = %d, want 57400", cfg.Port)
	}
	if cfg.Interval != 30*time.Second {
		t.Errorf("Default interval = %v, want 30s", cfg.Interval)
	}
	if cfg.ListenAddr != ":9443" {
		t.Errorf("Default listen addr = %q, want :9443", cfg.ListenAddr)
	}
	if cfg.MetricsPath != "/metrics" {
		t.Errorf("Default metrics path = %q, want /metrics", cfg.MetricsPath)
	}
	if !cfg.Insecure {
		t.Error("Default insecure should be true")
	}
}