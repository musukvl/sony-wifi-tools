package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPrecedence(t *testing.T) {
	dir := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	if err := os.WriteFile(".env", []byte("SONY_CAMERA_HOST=from-dotenv\nSONY_CAMERA_USER=dotenv-user\n"), 0600); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	defDir := filepath.Join(home, ".config", "sony-wifi-tools")
	if err := os.MkdirAll(defDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(defDir, "config"), []byte("SONY_CAMERA_HOST=from-home\nSONY_CAMERA_PASSWORD=secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	explicit := filepath.Join(dir, "explicit.env")
	if err := os.WriteFile(explicit, []byte("SONY_CAMERA_HOST=from-explicit\nSONY_CAMERA_FINGERPRINT=SHA256:abc\n"), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "from-explicit" {
		t.Fatalf("host=%q", cfg.Host)
	}
	if cfg.User != "dotenv-user" {
		t.Fatalf("user=%q", cfg.User)
	}
	if cfg.Password != "secret" {
		t.Fatalf("password=%q", cfg.Password)
	}
	if cfg.Fingerprint != "SHA256:abc" {
		t.Fatalf("fingerprint=%q", cfg.Fingerprint)
	}
	if cfg.ConfigPath != explicit {
		t.Fatalf("config path=%q", cfg.ConfigPath)
	}
}
