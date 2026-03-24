package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSaveAndLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := AppConfig{
		Name:      "demo",
		Port:      9090,
		UpdatedAt: time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	}

	if err := saveConfig(path, cfg); err != nil {
		t.Fatalf("saveConfig() error = %v", err)
	}

	got, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}

	if got.Name != cfg.Name || got.Port != cfg.Port || !got.UpdatedAt.Equal(cfg.UpdatedAt) {
		t.Fatalf("loaded config mismatch: %+v", got)
	}
}
