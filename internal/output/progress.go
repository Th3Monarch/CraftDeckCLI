// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package output

import (
	"context"
	"fmt"
	"sync"

	"github.com/Th3Monarch/CraftDeck-V4/v4/pkg/craftdeck"
)

// ProgressReporter adapts craftdeck.EventHandler to render transient progress updates
// on stderr ONLY when stderr is an interactive terminal and --json/--quiet are off.
type ProgressReporter struct {
	mu      sync.Mutex
	printer *Printer
	active  bool
}

// NewProgressReporter constructs a ProgressReporter bound to p.
func NewProgressReporter(p *Printer) *ProgressReporter {
	return &ProgressReporter{
		printer: p,
		active:  p != nil && !p.JSON && !p.Quiet && IsInteractive(p.ErrOut),
	}
}

// Enabled reports whether interactive progress rendering is active.
func (r *ProgressReporter) Enabled() bool {
	return r != nil && r.active
}

// HandleEvent receives Core progress events without polluting stdout or non-TTY logs.
func (r *ProgressReporter) HandleEvent(ctx context.Context, ev craftdeck.Event) {
	if !r.Enabled() || (ctx != nil && ctx.Err() != nil) {
		return
	}
	if ev.Type != craftdeck.EventDownloadProgress || ev.Progress == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	pct := ev.Progress.Progress * 100
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	_, _ = fmt.Fprintf(r.printer.ErrOut, "\r%s %.0f%%", ev.Progress.Message, pct)
	if pct >= 100 {
		_, _ = fmt.Fprintln(r.printer.ErrOut)
	}
}
