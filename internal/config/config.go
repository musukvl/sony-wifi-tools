// Package config loads camera connection settings.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/joho/godotenv"
)

var validKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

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

// Init creates the default config with empty connection settings.
func Init() (string, error) {
	path, err := DefaultPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", fmt.Errorf("create config directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", fmt.Errorf("create config %s: %w", path, err)
	}
	if _, err := fmt.Fprintf(f, "%s=\n%s=\n%s=\n%s=\n", EnvHost, EnvUser, EnvPassword, EnvFingerprint); err != nil {
		f.Close()
		os.Remove(path)
		return "", fmt.Errorf("write config: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return "", fmt.Errorf("close config: %w", err)
	}
	return path, nil
}

// Set updates a dotenv property while preserving other entries and comments.
func Set(key, value string) error {
	if !validKey.MatchString(key) {
		return fmt.Errorf("invalid config key %q", key)
	}
	if strings.ContainsAny(value, "\r\n") {
		return fmt.Errorf("config values must be on one line")
	}
	path, err := DefaultPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read home config (run config init first): %w", err)
	}
	before, err := godotenv.Unmarshal(string(data))
	if err != nil {
		return fmt.Errorf("parse home config: %w", err)
	}
	// Marshal a single non-numeric value using dotenv escaping; numeric strings
	// are quoted explicitly to preserve leading zeroes.
	encoded, err := godotenv.Marshal(map[string]string{key: "x" + value})
	if err != nil {
		return err
	}
	encoded = strings.Replace(encoded, `="x`, `="`, 1)
	if !strings.Contains(value, "'") && !strings.HasSuffix(value, `\`) {
		encoded = key + "='" + value + "'"
	}
	assignment := regexp.MustCompile(`^\s*(?:export\s+)?` + regexp.QuoteMeta(key) + `\s*[:=]`)
	lines := strings.Split(string(data), "\n")
	var kept []string
	for _, line := range lines {
		if !assignment.MatchString(line) {
			kept = append(kept, line)
		}
	}
	updated := strings.TrimRight(strings.Join(kept, "\n"), "\n")
	if updated != "" {
		updated += "\n"
	}
	updated += encoded + "\n"
	after, err := godotenv.Unmarshal(updated)
	if err != nil {
		return fmt.Errorf("cannot safely update config: %w", err)
	}
	before[key] = value
	if len(before) != len(after) {
		return fmt.Errorf("cannot safely update config: other properties would change")
	}
	for k, v := range before {
		if after[k] != v {
			return fmt.Errorf("cannot safely update config: property %s would change", k)
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.WriteString(updated); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("save home config: %w", err)
	}
	return nil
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
