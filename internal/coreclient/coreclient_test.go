// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package coreclient

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"github.com/Th3Monarch/CraftDeck-V4/v4/pkg/craftdeck"

	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
)

func seedDataDir(t *testing.T, dataDir string, servers []map[string]any) {
	t.Helper()

	instPayload := map[string]any{
		"version":   5,
		"instances": servers,
	}
	rawInst, err := json.MarshalIndent(instPayload, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "instances.json"), rawInst, 0o600); err != nil {
		t.Fatal(err)
	}

	settingsPayload := map[string]any{
		"schemaVersion":   8,
		"activeProfileId": "default",
		"profiles": []map[string]any{
			{"id": "default", "name": "Default", "prefs": map[string]any{}},
			{"id": "modded", "name": "Modded", "prefs": map[string]any{}},
		},
	}
	rawSet, err := json.MarshalIndent(settingsPayload, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "settings.json"), rawSet, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestResolveServerIDFirstNameAndAmbiguous(t *testing.T) {
	dataDir := t.TempDir()
	serversDir := t.TempDir()
	seedDataDir(t, dataDir, []map[string]any{
		{
			"id": "srv-1", "profileId": "default", "name": "Survival",
			"dir": filepath.Join(serversDir, "s1"), "type": "paper", "mcVersion": "1.21.4",
			"launchMode": "jar", "jarFile": "server.jar", "port": 25565, "memoryMB": 2048,
			"jvmPreset": "default", "createdAt": "2026-01-01T00:00:00Z",
		},
		{
			"id": "srv-2", "profileId": "modded", "name": "Survival",
			"dir": filepath.Join(serversDir, "s2"), "type": "fabric", "mcVersion": "1.21.4",
			"launchMode": "jar", "jarFile": "server.jar", "port": 25566, "memoryMB": 4096,
			"jvmPreset": "default", "createdAt": "2026-01-02T00:00:00Z",
		},
		{
			"id": "srv-3", "profileId": "default", "name": "Creative",
			"dir": filepath.Join(serversDir, "s3"), "type": "vanilla", "mcVersion": "1.21.4",
			"launchMode": "jar", "jarFile": "server.jar", "port": 25567, "memoryMB": 2048,
			"jvmPreset": "default", "createdAt": "2026-01-03T00:00:00Z",
		},
	})

	ctx := context.Background()
	app, err := Open(ctx, Options{DataDir: dataDir, ServersDir: serversDir})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close(ctx) }()

	// Exact ID resolves directly.
	got, err := ResolveServer(ctx, app, "srv-2")
	if err != nil || got.ID != "srv-2" {
		t.Fatalf("ResolveServer(srv-2) = (%+v, %v)", got, err)
	}

	// Unambiguous case-insensitive name resolves.
	got, err = ResolveServer(ctx, app, "creative")
	if err != nil || got.ID != "srv-3" {
		t.Fatalf("ResolveServer(creative) = (%+v, %v)", got, err)
	}

	// Ambiguous name MUST fail with exit code 2 and list both candidates.
	_, err = ResolveServer(ctx, app, "Survival")
	if err == nil {
		t.Fatal("expected ambiguity error for Survival")
	}
	ce := exitcode.FromError(err)
	if ce.Code != exitcode.Usage || ce.Slug != "ambiguous_server" || len(ce.Candidates) != 2 {
		t.Fatalf("unexpected ambiguous error: %+v", ce)
	}

	// Missing server returns ErrNotFound -> exit code 3.
	_, err = ResolveServer(ctx, app, "does-not-exist")
	if !errors.Is(err, craftdeck.ErrNotFound) || exitcode.Code(err) != exitcode.NotFound {
		t.Fatalf("expected NotFound, got %v (code=%d)", err, exitcode.Code(err))
	}
}

func TestCLIOwnerAppNeverModifiesDesktopLease(t *testing.T) {
	dataDir := t.TempDir()
	serversDir := t.TempDir()
	seedDataDir(t, dataDir, []map[string]any{
		{
			"id": "desktop-srv", "profileId": "default", "name": "DesktopMain",
			"dir": filepath.Join(serversDir, "d1"), "type": "paper", "mcVersion": "1.21.4",
			"launchMode": "jar", "jarFile": "server.jar", "port": 25565, "memoryMB": 2048,
			"jvmPreset": "default", "createdAt": "2026-01-01T00:00:00Z",
		},
	})

	selfProc, err := process.NewProcess(int32(os.Getpid()))
	if err != nil {
		t.Fatal(err)
	}
	createMs, err := selfProc.CreateTime()
	if err != nil || createMs <= 0 {
		t.Fatalf("failed to read current process CreateTime: %v", err)
	}
	exePath, _ := selfProc.Exe()
	cmdline, _ := selfProc.Cmdline()
	cmdSum := sha256.Sum256([]byte(cmdline))

	leaseDir := filepath.Join(dataDir, "leases")
	if err := os.MkdirAll(leaseDir, 0o700); err != nil {
		t.Fatal(err)
	}
	srvDir := filepath.Join(serversDir, "d1")
	if err := os.MkdirAll(srvDir, 0o755); err != nil {
		t.Fatal(err)
	}
	canonSrvDir := srvDir
	if abs, err := filepath.Abs(canonSrvDir); err == nil {
		canonSrvDir = abs
	}
	if resolved, err := filepath.EvalSymlinks(canonSrvDir); err == nil {
		canonSrvDir = resolved
	}
	canonSrvDir = filepath.Clean(canonSrvDir)

	idSum := sha256.Sum256([]byte("desktop-srv"))
	leasePath := filepath.Join(leaseDir, fmt.Sprintf("desktop-srv-%s.lease.json", hex.EncodeToString(idSum[:])[:8]))
	leaseBytes, err := json.MarshalIndent(map[string]any{
		"schemaVersion":    1,
		"serverId":         "desktop-srv",
		"canonicalDir":     canonSrvDir,
		"ownerApp":         "desktop",
		"ownerPid":         os.Getpid(),
		"javaPid":          os.Getpid(),
		"javaCreateTimeMs": createMs,
		"javaExe":          exePath,
		"cmdlineHash":      hex.EncodeToString(cmdSum[:]),
		"startedAt":        time.Now().UTC().Format(time.RFC3339),
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(leasePath, leaseBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	app, err := Open(ctx, Options{DataDir: dataDir, ServersDir: serversDir})
	if err != nil {
		t.Fatal(err)
	}
	st, err := app.Servers().Status(ctx, "desktop-srv")
	if err != nil {
		t.Fatal(err)
	}
	if !st.Running || st.OwnerApp != "desktop" || st.Ownership == craftdeck.OwnerManaged {
		t.Fatalf("expected live Desktop-owned status preserved (not reassigned to cli), got %+v", st)
	}
	if _, err := app.Servers().AllStatuses(ctx); err != nil {
		t.Fatal(err)
	}
	if err := app.Close(ctx); err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(leasePath)
	if err != nil {
		t.Fatalf("Desktop lease file disappeared after CLI read-only inspection: %v", err)
	}
	if !bytes.Equal(leaseBytes, after) {
		t.Fatalf("Desktop lease file was modified by CLI!\nbefore: %s\nafter:  %s", leaseBytes, after)
	}
}
