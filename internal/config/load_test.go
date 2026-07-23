package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDefaultMissingIsEmpty(t *testing.T) {
	dir := t.TempDir()
	result, err := Load(LoadOptions{LookupEnv: func(string) (string, bool) { return "", false }, UserConfigDir: func() (string, error) { return dir, nil }})
	if err != nil || !result.Empty || !result.Config.IsEmpty() {
		t.Fatalf("Load() = (%v, %v), want empty config", result, err)
	}
}

func TestLoadRejectsUnknownField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("version: 1\nunknown: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(LoadOptions{ExplicitPath: path, FlagSet: true, LookupEnv: func(string) (string, bool) { return "", false }})
	if err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Errorf("Load() error = %v, want unknown-field error", err)
	}
}
