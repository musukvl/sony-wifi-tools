package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joho/godotenv"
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

func TestInitAndSet(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Init(); err == nil {
		t.Fatal("init must not overwrite an existing config")
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("file mode: %v %v", info, err)
	}
	initial, err := godotenv.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{EnvHost, EnvUser, EnvPassword, EnvFingerprint} {
		if value, ok := initial[key]; !ok || value != "" {
			t.Fatalf("initial %s = %q, present %t", key, value, ok)
		}
	}
	if len(initial) != 4 {
		t.Fatalf("unexpected initial config: %#v", initial)
	}
	if err := os.WriteFile(path, []byte("# keep this comment\nOTHER=existing\nSONY_CAMERA_USER=old\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"00123", "a b=$value#\\\"", "single'quote", ""} {
		if err := Set(EnvPassword, v); err != nil {
			t.Fatalf("value %q: %v", v, err)
		}
		values, err := godotenv.Read(path)
		if err != nil {
			t.Fatal(err)
		}
		if values[EnvPassword] != v || values["OTHER"] != "existing" || values[EnvUser] != "old" {
			t.Fatalf("unexpected values: %#v", values)
		}
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(contents), "# keep this comment") {
		t.Fatal("comment lost")
	}
	if err := Set("BAD KEY", "x"); err == nil {
		t.Fatal("expected invalid key error")
	}
}
