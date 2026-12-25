// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
)

func seedFixture(t *testing.T) (dataDir, serversDir, cfgPath string) {
	t.Helper()
	dataDir = t.TempDir()
	serversDir = t.TempDir()
	cfgPath = filepath.Join(t.TempDir(), "craftdeck-cli", "config.json")

	s1Dir := filepath.Join(serversDir, "s1")
	s2Dir := filepath.Join(serversDir, "s2")
	_ = os.MkdirAll(filepath.Join(s1Dir, "crash-reports"), 0o755)
	_ = os.MkdirAll(s2Dir, 0o755)
	crash := "---- Minecraft Crash Report ----\njava.lang.UnsupportedClassVersionError: class file version 65.0\n"
	_ = os.WriteFile(filepath.Join(s1Dir, "crash-reports", "crash-2026-01-01_00.00.00-server.txt"), []byte(crash), 0o600)

	inst := map[string]any{
		"version": 5,
		"instances": []map[string]any{
			{
				"id": "srv-1", "profileId": "default", "name": "Survival",
				"dir": s1Dir, "type": "paper", "mcVersion": "1.21.4",
				"launchMode": "jar", "jarFile": "server.jar", "port": 25565, "memoryMB": 2048,
				"jvmPreset": "default", "createdAt": "2026-01-01T00:00:00Z",
			},
			{
				"id": "srv-2", "profileId": "modded", "name": "Survival",
				"dir": s2Dir, "type": "fabric", "mcVersion": "1.21.4",
				"launchMode": "jar", "jarFile": "server.jar", "port": 25566, "memoryMB": 4096,
				"jvmPreset": "default", "createdAt": "2026-01-02T00:00:00Z",
			},
			{
				"id": "srv-3", "profileId": "default", "name": "Creative",
				"dir": s2Dir, "type": "vanilla", "mcVersion": "1.21.4",
				"launchMode": "jar", "jarFile": "server.jar", "port": 25567, "memoryMB": 2048,
				"jvmPreset": "default", "createdAt": "2026-01-03T00:00:00Z",
			},
		},
	}
	rawInst, _ := json.MarshalIndent(inst, "", "  ")
	if err := os.WriteFile(filepath.Join(dataDir, "instances.json"), rawInst, 0o600); err != nil {
		t.Fatal(err)
	}

	settings := map[string]any{
		"schemaVersion":   8,
		"activeProfileId": "default",
		"profiles": []map[string]any{
			{"id": "default", "name": "Default", "prefs": map[string]any{}},
			{"id": "modded", "name": "Modded", "prefs": map[string]any{}},
		},
	}
	rawSet, _ := json.MarshalIndent(settings, "", "  ")
	if err := os.WriteFile(filepath.Join(dataDir, "settings.json"), rawSet, 0o600); err != nil {
		t.Fatal(err)
	}
	return dataDir, serversDir, cfgPath
}

func runCLI(args ...string) (int, string, string) {
	var out, errBuf bytes.Buffer
	code := Execute(context.Background(), args, IO{Out: &out, ErrOut: &errBuf})
	return code, out.String(), errBuf.String()
}

func assertCleanJSON(t *testing.T, stdout string) {
	t.Helper()
	if strings.Contains(stdout, "\x1b[") {
		t.Fatalf("ANSI escape leaked into JSON stdout: %q", stdout)
	}
	var v any
	if err := json.Unmarshal([]byte(stdout), &v); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\noutput:\n%s", err, stdout)
	}
}

func TestAllMVPCommandsHumanAndJSON(t *testing.T) {
	dataDir, serversDir, cfgPath := seedFixture(t)
	base := []string{"--data-dir", dataDir, "--servers-dir", serversDir, "--config", cfgPath}
	settingsBefore, _ := os.ReadFile(filepath.Join(dataDir, "settings.json"))
	instancesBefore, _ := os.ReadFile(filepath.Join(dataDir, "instances.json"))

	jsonCmds := [][]string{
		{"version", "--json"},
		{"system", "info", "--json"},
		{"system", "paths", "--json"},
		{"server", "list", "--json"},
		{"server", "list", "--all", "--json"},
		{"server", "inspect", "srv-1", "--json"},
		{"server", "inspect", "Creative", "--json"},
		{"server", "status", "--json"},
		{"server", "status", "srv-1", "--json"},
		{"java", "list", "--json"},
		{"java", "check", "--mc", "1.21.4", "--json"},
		{"diagnostics", "analyze", "srv-1", "--json"},
		{"config", "path", "--json"},
		{"config", "show", "--json"},
		{"config", "set", "output", "human", "--json"},
		{"config", "get", "output", "--json"},
		{"config", "unset", "output", "--json"},
		{"config", "reset", "--json"},
	}

	for _, c := range jsonCmds {
		args := append(append([]string{}, base...), c...)
		code, out, errOut := runCLI(args...)
		if code != exitcode.OK {
			t.Fatalf("cmd %v failed with code %d: stderr=%s", c, code, errOut)
		}
		assertCleanJSON(t, out)
		if c[0] == "version" {
			var vo struct {
				CoreVersion string `json:"coreVersion"`
			}
			if err := json.Unmarshal([]byte(out), &vo); err != nil {
				t.Fatalf("parse version json: %v", err)
			}
			// On Go 1.26.0, `go test` binaries omit bi.Deps so resolveCoreVersion falls back to 4.2.1;
			// the real compiled binary is verified strictly in TestCompiledBinaryReportsPublishedCoreVersion.
			if vo.CoreVersion == "" {
				t.Fatalf("expected non-empty coreVersion in version output, got:\n%s", out)
			}
		}
	}

	humanCmds := [][]string{
		{"version", "--no-color"},
		{"system", "info", "--no-color"},
		{"system", "paths", "--no-color"},
		{"server", "list", "--no-color"},
		{"server", "inspect", "srv-1", "--no-color"},
		{"server", "status", "--no-color"},
		{"java", "list", "--no-color"},
		{"java", "check", "--mc", "1.21.4", "--no-color"},
		{"diagnostics", "analyze", "srv-1", "--no-color"},
		{"config", "show", "--no-color"},
		{"config", "path", "--no-color"},
		{"help"},
	}
	for _, c := range humanCmds {
		args := append(append([]string{}, base...), c...)
		code, out, errOut := runCLI(args...)
		if code != exitcode.OK {
			t.Fatalf("human cmd %v failed with code %d: stderr=%s", c, code, errOut)
		}
		if strings.Contains(out, "\x1b[") {
			t.Fatalf("ANSI leaked with --no-color on %v: %q", c, out)
		}
		if c[0] == "help" && strings.Contains(strings.ToLower(out), "completion") {
			t.Fatalf("help output must not advertise disabled completion command:\n%s", out)
		}
	}

	// Verify read-only guarantee against Desktop settings.json and instances.json.
	settingsAfter, _ := os.ReadFile(filepath.Join(dataDir, "settings.json"))
	instancesAfter, _ := os.ReadFile(filepath.Join(dataDir, "instances.json"))
	if !bytes.Equal(settingsBefore, settingsAfter) {
		t.Fatal("CLI mutated Desktop settings.json!")
	}
	if !bytes.Equal(instancesBefore, instancesAfter) {
		t.Fatal("CLI mutated Desktop instances.json!")
	}
}

func TestExitCodesAndExcludedCommands(t *testing.T) {
	dataDir, serversDir, cfgPath := seedFixture(t)
	base := []string{"--data-dir", dataDir, "--servers-dir", serversDir, "--config", cfgPath}

	fileAsDir := filepath.Join(t.TempDir(), "not-a-dir.txt")
	_ = os.WriteFile(fileAsDir, []byte("x"), 0o600)

	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantErr  string
	}{
		{"unknown flag", []string{"--config", cfgPath, "server", "list", "--nope"}, exitcode.Usage, "unknown flag"},
		{"missing --mc", append(append([]string{}, base...), "java", "check"), exitcode.Usage, "--mc"},
		{"invalid config key", append(append([]string{}, base...), "config", "set", "bogus", "1"), exitcode.Usage, "unknown config key"},
		{"ambiguous server name", append(append([]string{}, base...), "server", "inspect", "Survival"), exitcode.Usage, "srv-1"},
		{"missing server id", append(append([]string{}, base...), "server", "inspect", "missing-id"), exitcode.NotFound, "not found"},
		{"data-dir points to file", []string{"--config", cfgPath, "--data-dir", fileAsDir, "system", "info"}, exitcode.Usage, "file"},
		{"excluded server logs", append(append([]string{}, base...), "server", "logs", "srv-1"), exitcode.Usage, "unknown command"},
		{"excluded server start", append(append([]string{}, base...), "server", "start", "srv-1"), exitcode.Usage, "unknown command"},
		{"excluded completion", []string{"--config", cfgPath, "completion"}, exitcode.Usage, "unknown command"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errOut := runCLI(tc.args...)
			if code != tc.wantCode {
				t.Fatalf("code = %d, want %d (stderr=%s)", code, tc.wantCode, errOut)
			}
			if !strings.Contains(errOut, tc.wantErr) {
				t.Fatalf("stderr missing %q: %s", tc.wantErr, errOut)
			}
		})
	}

	// Corrupt config returns exit code 7 and config reset recovers cleanly.
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("{corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCLI("--config", cfgPath, "config", "show")
	if code != exitcode.ConfigCorrupt {
		t.Fatalf("corrupt config code = %d, want %d (stderr=%s)", code, exitcode.ConfigCorrupt, errOut)
	}
	if code, _, errOut = runCLI("--config", cfgPath, "config", "reset"); code != exitcode.OK {
		t.Fatalf("config reset failed (%d): %s", code, errOut)
	}
	if code, _, errOut = runCLI("--config", cfgPath, "config", "show"); code != exitcode.OK {
		t.Fatalf("config show after reset failed (%d): %s", code, errOut)
	}
}

func TestNoColorEnvSuppressesANSI(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	dataDir, serversDir, cfgPath := seedFixture(t)
	code, out, errOut := runCLI("--data-dir", dataDir, "--servers-dir", serversDir, "--config", cfgPath, "server", "list")
	if code != exitcode.OK {
		t.Fatalf("failed (%d): %s", code, errOut)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("NO_COLOR failed to suppress ANSI: %q", out)
	}
}

func TestNoReplaceDirectiveAndNoForbiddenDeps(t *testing.T) {
	goModRaw, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	goMod := string(goModRaw)
	if !strings.Contains(goMod, "github.com/Th3Monarch/CraftDeck-V4/v4 v4.2.2-core.1") {
		t.Fatalf("go.mod must require exact Core v4.2.2-core.1:\n%s", goMod)
	}
	for i, line := range strings.Split(goMod, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "replace ") || trimmed == "replace" || strings.HasPrefix(trimmed, "replace(") || strings.HasPrefix(trimmed, "replace\t") {
			t.Fatalf("forbidden replace directive at go.mod line %d: %s", i+1, trimmed)
		}
	}

	depsCmd := exec.Command("go", "list", "-deps", "./...")
	depsCmd.Dir = filepath.Join("..", "..")
	depsOut, err := depsCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps ./... failed: %v\n%s", err, string(depsOut))
	}
	forbidden := []string{
		"github.com/wailsapp/wails",
		"go-webview2",
		"/internal/tray",
		"/internal/updater",
		"/internal/backup",
		"/internal/downloader",
		"/internal/serverfiles",
		"github.com/godbus/dbus",
	}
	for _, line := range strings.Split(string(depsOut), "\n") {
		dep := strings.TrimSpace(line)
		for _, bad := range forbidden {
			if strings.Contains(dep, bad) {
				t.Fatalf("forbidden transitive dependency %q found (matched %q)", dep, bad)
			}
		}
	}

	impCmd := exec.Command("go", "list", "-f", "{{join .Imports \"\\n\"}}", "./...")
	impCmd.Dir = filepath.Join("..", "..")
	impOut, err := impCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list imports failed: %v\n%s", err, string(impOut))
	}
	for _, line := range strings.Split(string(impOut), "\n") {
		imp := strings.TrimSpace(line)
		if strings.HasPrefix(imp, "github.com/Th3Monarch/CraftDeck-V4/v4/internal/") {
			t.Fatalf("forbidden direct import of Core internal package: %s", imp)
		}
	}
}

func TestCompiledBinaryReportsPublishedCoreVersion(t *testing.T) {
	tmp := t.TempDir()
	binName := "craftdeck"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(tmp, binName)

	buildCmd := exec.Command("go", "build", "-o", binPath, "./cmd/craftdeck")
	buildCmd.Dir = filepath.Join("..", "..")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build ./cmd/craftdeck failed: %v\n%s", err, string(out))
	}

	runCmd := exec.Command(
		binPath,
		"--data-dir", filepath.Join(tmp, "data"),
		"--servers-dir", filepath.Join(tmp, "servers"),
		"--config", filepath.Join(tmp, "config.json"),
		"version", "--json",
	)
	out, err := runCmd.Output()
	if err != nil {
		t.Fatalf("compiled binary version --json failed: %v", err)
	}
	var vo struct {
		CoreVersion string `json:"coreVersion"`
	}
	if err := json.Unmarshal(out, &vo); err != nil {
		t.Fatalf("parse compiled binary version json: %v\n%s", err, string(out))
	}
	if vo.CoreVersion != "4.2.2-core.1" {
		t.Fatalf("compiled binary coreVersion = %q, want %q\n%s", vo.CoreVersion, "4.2.2-core.1", string(out))
	}
}
