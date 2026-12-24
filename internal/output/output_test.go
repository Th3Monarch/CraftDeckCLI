// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
)

func TestJSONModeNeverEmitsANSIAndProducesValidJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	p := New(&out, &errBuf, true, false, "always", false)
	if p.UseColor() {
		t.Fatal("JSON mode must disable colors even when color=always")
	}
	if err := p.WriteJSON(map[string]any{"ok": true, "msg": "a < b & c"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "\x1b[") {
		t.Fatalf("ANSI escape leaked into JSON stdout: %q", out.String())
	}
	if !strings.Contains(out.String(), "a < b & c") {
		t.Fatalf("expected unescaped HTML characters, got: %s", out.String())
	}
	var parsed map[string]any
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
}

func TestNoColorEnvAndFlagDisableColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	var out, errBuf bytes.Buffer
	p := New(&out, &errBuf, false, false, "always", false)
	if p.UseColor() {
		t.Fatal("NO_COLOR env must disable colors")
	}
	t.Setenv("NO_COLOR", "")
	p2 := New(&out, &errBuf, false, false, "always", true)
	if p2.UseColor() {
		t.Fatal("--no-color flag must disable colors")
	}
}

func TestWriteErrorJSONAndHuman(t *testing.T) {
	ce := exitcode.NewAmbiguous("survival", []exitcode.Candidate{
		{ID: "srv-1", Name: "survival", ProfileID: "default"},
		{ID: "srv-2", Name: "survival", ProfileID: "modded"},
	})

	var out, errJSON bytes.Buffer
	pj := New(&out, &errJSON, true, false, "never", true)
	pj.WriteError(ce)
	var envelope struct {
		OK    bool              `json:"ok"`
		Error exitcode.CLIError `json:"error"`
	}
	if err := json.Unmarshal(errJSON.Bytes(), &envelope); err != nil {
		t.Fatalf("invalid JSON error: %v (%s)", err, errJSON.String())
	}
	if envelope.OK || envelope.Error.Code != exitcode.Usage || len(envelope.Error.Candidates) != 2 {
		t.Fatalf("unexpected error JSON: %+v", envelope)
	}
	if out.Len() != 0 {
		t.Fatalf("error must never be written to stdout, got %q", out.String())
	}

	var errHuman bytes.Buffer
	ph := New(&out, &errHuman, false, false, "never", true)
	ph.WriteError(ce)
	text := errHuman.String()
	if !strings.Contains(text, "srv-1") || !strings.Contains(text, "srv-2") {
		t.Fatalf("human error missing candidate IDs: %s", text)
	}
}

func TestTableAlignment(t *testing.T) {
	var out, errBuf bytes.Buffer
	p := New(&out, &errBuf, false, false, "never", true)
	tbl := p.NewTable("ID", "NAME", "STATUS")
	tbl.AddRow("srv-1", "Survival", "stopped")
	tbl.AddRow("srv-long-id", "Creative", "running")
	if err := tbl.Flush(); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %q", len(lines), out.String())
	}
	if !strings.HasPrefix(lines[0], "ID") {
		t.Fatalf("expected uppercase header line, got %q", lines[0])
	}
}

func TestProgressDisabledForNonTTYAndJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	p := New(&out, &errBuf, false, false, "never", true)
	r := NewProgressReporter(p)
	if r.Enabled() {
		t.Fatal("ProgressReporter must stay disabled for non-TTY buffer")
	}
}
