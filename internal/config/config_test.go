package config

import (
	"os"
	"testing"
)

func TestInvalidConfigurationIsNeverOverwritten(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	original := []byte(`{"remote_enabled":false,`)
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrInit(); err == nil {
		t.Fatal("invalid configuration accepted")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(original) {
		t.Fatal("invalid configuration was modified")
	}
}

func TestNewConfigurationDoesNotEnableRemoteControl(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, err := LoadOrInit()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IsRemoteEnabled() {
		t.Fatal("new installation enabled remote execution without opt-in")
	}
	cfg.SetRemoteEnabled(true)
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	reloaded, err := LoadOrInit()
	if err != nil || !reloaded.IsRemoteEnabled() {
		t.Fatal("explicit existing remote setting was not preserved")
	}
}
