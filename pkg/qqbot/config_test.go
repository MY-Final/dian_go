package qqbot

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadConfigYamlAndEnvironmentOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("app_id: yaml-app\nclient_secret: yaml-secret\nhttp_timeout: 2s\nqueue:\n  capacity: 8\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("QQBOT_APP_ID", "env-app")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppID != "env-app" || cfg.ClientSecret != "yaml-secret" || cfg.HTTPTimeout.Duration() != 2*time.Second || cfg.Queue.Capacity != 8 {
		t.Fatalf("config = %#v", cfg)
	}
}

func TestConfigValidationRequiresCredentials(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); err == nil {
		t.Fatal("empty credentials were accepted")
	}
}
