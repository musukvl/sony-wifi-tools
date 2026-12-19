// Package config loads camera connection settings.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

const (
	EnvHost        = "SONY_CAMERA_HOST"
	EnvUser        = "SONY_CAMERA_USER"
	EnvPassword    = "SONY_CAMERA_PASSWORD"
	EnvFingerprint = "SONY_CAMERA_FINGERPRINT"
	EnvConfigPath  = "SONY_WIFI_TOOLS_CONFIG"
)

// Config holds camera connection settings after file loading.
type Config struct {
	Host        string
	User        string
	Password    string
	Fingerprint string
	ConfigPath  string // highest-priority config file that was read, if any
}

// DefaultPath returns ~/.config/sony-wifi-tools/config.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "sony-wifi-tools", "config"), nil
}

// Load merges config files in ascending precedence and falls back to the
// process environment for any key still empty.
//
// File precedence (highest wins among files):
//  1. --config / SONY_WIFI_TOOLS_CONFIG
//  2. ~/.config/sony-wifi-tools/config
//  3. cwd .env
//
// CLI flags are applied by the caller after Load.
func Load(explicitConfig string) (Config, error) {
	vals := map[string]string{}
	used := ""

	if err := mergeFile(vals, ".env", false); err != nil {
		return Config{}, err
	}
	if _, err := os.Stat(".env"); err == nil {
		used = ".env"
	}

	def, err := DefaultPath()
	if err != nil {
		return Config{}, fmt.Errorf("resolve default config path: %w", err)
	}
	if err := mergeFile(vals, def, false); err != nil {
		return Config{}, err
	}
	if _, err := os.Stat(def); err == nil {
		used = def
	}

	path := explicitConfig
	if path == "" {
		path = os.Getenv(EnvConfigPath)
	}
	if path != "" {
		if err := mergeFile(vals, path, true); err != nil {
			return Config{}, err
		}
		used = path
	}

	get := func(key string) string {
		if v := vals[key]; v != "" {
			return v
		}
		return os.Getenv(key)
	}
	return Config{
		Host:        get(EnvHost),
		User:        get(EnvUser),
		Password:    get(EnvPassword),
		Fingerprint: get(EnvFingerprint),
		ConfigPath:  used,
	}, nil
}

func mergeFile(dst map[string]string, path string, required bool) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			if required {
				return fmt.Errorf("config file not found: %s", path)
			}
			return nil
		}
		return fmt.Errorf("open config %s: %w", path, err)
	}
	defer f.Close()
	parsed, err := godotenv.Parse(f)
	if err != nil {
		return fmt.Errorf("parse config %s: %w", path, err)
	}
	for k, v := range parsed {
		dst[k] = v
	}
	return nil
}
