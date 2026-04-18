package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_JSONThenEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path, []byte(`{"addr": ":1111", "max_keys": 3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KITEKV_ADDR", ":2222")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":2222" {
		t.Fatalf("env should override file addr: got %q", cfg.Addr)
	}
	if cfg.MaxKeys != 3 {
		t.Fatalf("max_keys from file: got %d", cfg.MaxKeys)
	}
}

func TestLoad_EmptyPath(t *testing.T) {
	t.Parallel()
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr == "" {
		t.Fatal("expected default addr")
	}
}
