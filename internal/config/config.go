// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
)

const (
	// CurrentSchemaVersion is the on-disk schema version for CraftDeckCLI config.json.
	CurrentSchemaVersion = 1
	// EnvConfigPath overrides the default CLI config file location.
	EnvConfigPath = "CRAFTDECK_CLI_CONFIG"
)

// ErrCorruptConfig indicates the CLI config file exists but cannot be parsed or validated safely.
var ErrCorruptConfig = errors.New("cli config is corrupt")

// Config holds CLI-only preferences, completely separate from CraftDeck Desktop settings.json.
type Config struct {
	SchemaVersion int    `json:"schemaVersion"`
	DataDir       string `json:"dataDir,omitempty"`
	ServersDir    string `json:"serversDir,omitempty"`
	Output        string `json:"output"`
	Color         string `json:"color"`
	Timeout       string `json:"timeout"`
}

// Defaults returns the default CLI configuration.
func Defaults() Config {
	return Config{
		SchemaVersion: CurrentSchemaVersion,
		Output:        "human",
		Color:         "auto",
		Timeout:       "30s",
	}
}

// ValidKeys returns the supported configuration keys in canonical order.
func ValidKeys() []string {
	return []string{"data_dir", "servers_dir", "output", "color", "timeout"}
}

// DefaultPath resolves the platform-specific path for craftdeck-cli/config.json.
func DefaultPath() (string, error) {
	if env := strings.TrimSpace(os.Getenv(EnvConfigPath)); env != "" {
		abs, err := filepath.Abs(env)
		if err != nil {
			return "", fmt.Errorf("resolve %s: %w", EnvConfigPath, err)
		}
		return filepath.Clean(abs), nil
	}
	base, err := os.UserConfigDir()
	if err != nil || strings.TrimSpace(base) == "" {
		return "", errors.New("cannot determine user config directory for CraftDeckCLI")
	}
	return filepath.Join(base, "craftdeck-cli", "config.json"), nil
}

// ResolvePath cleans an explicit override path or falls back to DefaultPath().
func ResolvePath(override string) (string, error) {
	if trimmed := strings.TrimSpace(override); trimmed != "" {
		abs, err := filepath.Abs(trimmed)
		if err != nil {
			return "", exitcode.NewUsage(fmt.Sprintf("invalid config path %q: %v", override, err), "Provide a valid file path for --config.", err)
		}
		return filepath.Clean(abs), nil
	}
	return DefaultPath()
}

// Load reads CLI config from path. If the file does not exist, Defaults() and exists=false are returned.
// Corrupt or unsupported files are never overwritten and return exitcode.ConfigCorrupt.
func Load(path string) (Config, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Defaults(), false, nil
		}
		return Defaults(), false, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return Defaults(), true, corruptErr(path, "file is empty", nil)
	}

	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Defaults(), true, corruptErr(path, fmt.Sprintf("invalid JSON: %v", err), err)
	}
	if cfg.SchemaVersion == 0 {
		return Defaults(), true, corruptErr(path, "missing schemaVersion", nil)
	}
	if cfg.SchemaVersion > CurrentSchemaVersion {
		return Defaults(), true, &exitcode.CLIError{
			Code:    exitcode.Unsupported,
			Slug:    "unsupported_config_schema",
			Message: fmt.Sprintf("CLI config %s uses schemaVersion %d (max supported %d)", path, cfg.SchemaVersion, CurrentSchemaVersion),
			Hint:    "Upgrade CraftDeckCLI or point --config to a compatible file.",
		}
	}
	if cfg.SchemaVersion < CurrentSchemaVersion {
		return Defaults(), true, corruptErr(path, fmt.Sprintf("unsupported schemaVersion %d", cfg.SchemaVersion), nil)
	}
	if strings.TrimSpace(cfg.Output) == "" {
		cfg.Output = Defaults().Output
	}
	if strings.TrimSpace(cfg.Color) == "" {
		cfg.Color = Defaults().Color
	}
	if strings.TrimSpace(cfg.Timeout) == "" {
		cfg.Timeout = Defaults().Timeout
	}
	if err := Validate(cfg); err != nil {
		return Defaults(), true, corruptErr(path, err.Error(), err)
	}
	return cfg, true, nil
}

func corruptErr(path, reason string, cause error) error {
	wrapped := ErrCorruptConfig
	if cause != nil {
		wrapped = fmt.Errorf("%w: %w", ErrCorruptConfig, cause)
	}
	return &exitcode.CLIError{
		Code:    exitcode.ConfigCorrupt,
		Slug:    "config_corrupt",
		Message: fmt.Sprintf("CLI config %s is invalid: %s", path, reason),
		Hint:    "Inspect the file manually or run `craftdeck config reset` to restore defaults.",
		Err:     wrapped,
	}
}

// Validate checks all CLI configuration field constraints.
func Validate(cfg Config) error {
	switch cfg.Output {
	case "human", "json":
	default:
		return fmt.Errorf("invalid output %q (expected human or json)", cfg.Output)
	}
	switch cfg.Color {
	case "auto", "always", "never":
	default:
		return fmt.Errorf("invalid color %q (expected auto, always, or never)", cfg.Color)
	}
	d, err := time.ParseDuration(cfg.Timeout)
	if err != nil || d <= 0 {
		return fmt.Errorf("invalid timeout %q (expected positive Go duration such as 30s or 2m)", cfg.Timeout)
	}
	return nil
}

// Save writes cfg atomically using create-temp, fsync, close, and OS replace.
func Save(path string, cfg Config) error {
	cfg.SchemaVersion = CurrentSchemaVersion
	if err := Validate(cfg); err != nil {
		return exitcode.NewUsage(err.Error(), "Use valid values for output (human|json), color (auto|always|never), and timeout (e.g. 30s).", err)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	raw = append(raw, '\n')

	tmpFile, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp config: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmpFile.Write(raw); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("sync temp config: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp config: %w", err)
	}
	_ = os.Chmod(tmpPath, 0o600)
	if err := replaceFile(tmpPath, path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	cleanup = false
	return nil
}

// Get returns the string value of a canonical configuration key.
func (c Config) Get(key string) (string, error) {
	switch normalizeKey(key) {
	case "data_dir":
		return c.DataDir, nil
	case "servers_dir":
		return c.ServersDir, nil
	case "output":
		return c.Output, nil
	case "color":
		return c.Color, nil
	case "timeout":
		return c.Timeout, nil
	default:
		return "", unknownKeyErr(key)
	}
}

// Set validates and assigns a configuration key.
func (c *Config) Set(key, value string) error {
	trimmed := strings.TrimSpace(value)
	switch normalizeKey(key) {
	case "data_dir":
		c.DataDir = trimmed
	case "servers_dir":
		c.ServersDir = trimmed
	case "output":
		v := strings.ToLower(trimmed)
		if v != "human" && v != "json" {
			return exitcode.NewUsage(fmt.Sprintf("invalid output %q", value), "Allowed values: human, json.", nil)
		}
		c.Output = v
	case "color":
		v := strings.ToLower(trimmed)
		if v != "auto" && v != "always" && v != "never" {
			return exitcode.NewUsage(fmt.Sprintf("invalid color %q", value), "Allowed values: auto, always, never.", nil)
		}
		c.Color = v
	case "timeout":
		d, err := time.ParseDuration(trimmed)
		if err != nil || d <= 0 {
			return exitcode.NewUsage(fmt.Sprintf("invalid timeout %q", value), "Provide a positive duration such as 15s, 30s, or 2m.", err)
		}
		c.Timeout = trimmed
	default:
		return unknownKeyErr(key)
	}
	return nil
}

// Unset resets a single configuration key back to its default value.
func (c *Config) Unset(key string) error {
	d := Defaults()
	switch normalizeKey(key) {
	case "data_dir":
		c.DataDir = d.DataDir
	case "servers_dir":
		c.ServersDir = d.ServersDir
	case "output":
		c.Output = d.Output
	case "color":
		c.Color = d.Color
	case "timeout":
		c.Timeout = d.Timeout
	default:
		return unknownKeyErr(key)
	}
	return nil
}

// ParseTimeout parses c.Timeout into a time.Duration.
func (c Config) ParseTimeout() (time.Duration, error) {
	d, err := time.ParseDuration(c.Timeout)
	if err != nil || d <= 0 {
		return 0, exitcode.NewUsage(fmt.Sprintf("invalid timeout %q", c.Timeout), "Provide a positive duration such as 30s or 2m.", err)
	}
	return d, nil
}

func normalizeKey(key string) string {
	return strings.ToLower(strings.TrimSpace(key))
}

func unknownKeyErr(key string) error {
	return exitcode.NewUsage(
		fmt.Sprintf("unknown config key %q", key),
		"Valid keys: "+strings.Join(ValidKeys(), ", "),
		nil,
	)
}
