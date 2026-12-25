// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
)

func TestLoadMissingReturnsDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "craftdeck-cli", "config.json")
	cfg, exists, err := Load(p)
	if err != nil {
		t.Fatalf("Load missing failed: %v", err)
	}
	if exists {
		t.Fatal("expected exists=false")
	}
	if cfg != Defaults() {
		t.Fatalf("got %+v, want %+v", cfg, Defaults())
	}
}

func TestSaveLoadSetUnsetRoundtripAndAtomicOverwrite(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	cfg := Defaults()
	if err := cfg.Set("data_dir", "/tmp/cd-data"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set("output", "json"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set("color", "never"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set("timeout", "45s"); err != nil {
		t.Fatal(err)
	}
	if err := Save(p, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	got, exists, err := Load(p)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if !exists {
		t.Fatal("expected exists=true")
	}
	if got != cfg {
		t.Fatalf("got %+v, want %+v", got, cfg)
	}

	if err := got.Unset("output"); err != nil {
		t.Fatal(err)
	}
	if err := Save(p, got); err != nil {
		t.Fatal(err)
	}
	reloaded, _, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Output != "human" {
		t.Fatalf("expected unset output=human, got %q", reloaded.Output)
	}

	// Ensure no leftover .tmp files remain after atomic replace.
	entries, err := os.ReadDir(filepath.Dir(p))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Fatalf("unexpected files in config dir: %v", entries)
	}
}

func TestCorruptConfigNeverOverwrittenAndReturnsCode7(t *testing.T) {
	cases := []struct {
		name     string
		content  string
		wantCode int
	}{
		{"truncated json", `{"schemaVersion": 1, "output": "js`, exitcode.ConfigCorrupt},
		{"empty file", "   \n", exitcode.ConfigCorrupt},
		{"unknown field", `{"schemaVersion": 1, "foo": "bar"}`, exitcode.ConfigCorrupt},
		{"missing schemaVersion", `{"output": "human"}`, exitcode.ConfigCorrupt},
		{"invalid output value", `{"schemaVersion": 1, "output": "yaml"}`, exitcode.ConfigCorrupt},
		{"invalid timeout value", `{"schemaVersion": 1, "timeout": "-5s"}`, exitcode.ConfigCorrupt},
		{"future schemaVersion", `{"schemaVersion": 99, "output": "human"}`, exitcode.Unsupported},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(p, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			_, exists, err := Load(p)
			if !exists {
				t.Fatal("expected exists=true")
			}
			if err == nil {
				t.Fatal("expected error for corrupt config")
			}
			if got := exitcode.Code(err); got != tc.wantCode {
				t.Fatalf("exit code = %d, want %d (err=%v)", got, tc.wantCode, err)
			}
			if tc.wantCode == exitcode.ConfigCorrupt && !errors.Is(err, ErrCorruptConfig) {
				t.Fatalf("expected ErrCorruptConfig, got %v", err)
			}
			after, rerr := os.ReadFile(p)
			if rerr != nil {
				t.Fatal(rerr)
			}
			if string(after) != tc.content {
				t.Fatalf("corrupt config file was mutated on read!")
			}
		})
	}
}

func TestInvalidKeysAndValuesReturnUsageExitCode(t *testing.T) {
	cfg := Defaults()
	if err := cfg.Set("bogus", "1"); exitcode.Code(err) != exitcode.Usage {
		t.Fatalf("expected Usage for unknown key, got %v", err)
	}
	if _, err := cfg.Get("bogus"); exitcode.Code(err) != exitcode.Usage {
		t.Fatalf("expected Usage for Get unknown key, got %v", err)
	}
	if err := cfg.Unset("bogus"); exitcode.Code(err) != exitcode.Usage {
		t.Fatalf("expected Usage for Unset unknown key, got %v", err)
	}
	if err := cfg.Set("output", "xml"); exitcode.Code(err) != exitcode.Usage {
		t.Fatalf("expected Usage for invalid output, got %v", err)
	}
	if err := cfg.Set("color", "rainbow"); exitcode.Code(err) != exitcode.Usage {
		t.Fatalf("expected Usage for invalid color, got %v", err)
	}
	if err := cfg.Set("timeout", "0s"); exitcode.Code(err) != exitcode.Usage {
		t.Fatalf("expected Usage for zero timeout, got %v", err)
	}
}
