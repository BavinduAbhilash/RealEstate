package database

import (
	"context"
	"testing"
	"time"
)

func TestOpenRequiresDatabaseURL(t *testing.T) {
	_, err := Open(context.Background(), Config{})
	if err == nil {
		t.Fatal("expected missing URL error")
	}
}

func TestApplyPoolDefaultsBoundsConnections(t *testing.T) {
	cfg := Config{}
	applyPoolDefaults(&cfg)
	if cfg.MaxOpenConns != 25 || cfg.MaxIdleConns != 10 {
		t.Fatalf("unexpected pool defaults: %+v", cfg)
	}
	if cfg.ConnMaxLifetime != 30*time.Minute || cfg.ConnMaxIdleTime != 5*time.Minute {
		t.Fatalf("unexpected connection lifetime defaults: %+v", cfg)
	}

	cfg = Config{MaxOpenConns: 4, MaxIdleConns: 20}
	applyPoolDefaults(&cfg)
	if cfg.MaxIdleConns != 4 {
		t.Fatalf("idle connections = %d, want 4", cfg.MaxIdleConns)
	}
}
