// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
)

// Printer manages deterministic human and JSON rendering across stdout/stderr.
type Printer struct {
	Out       io.Writer
	ErrOut    io.Writer
	JSON      bool
	Quiet     bool
	ColorMode string // auto | always | never
	NoColor   bool
	useColor  bool
}

// New constructs a Printer, honoring NO_COLOR, --no-color, TERM=dumb, --json, and TTY detection.
func New(out, errOut io.Writer, jsonMode, quiet bool, colorMode string, noColor bool) *Printer {
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}
	mode := strings.ToLower(strings.TrimSpace(colorMode))
	if mode == "" {
		mode = "auto"
	}
	useColor := resolveColor(out, jsonMode, mode, noColor)
	if useColor {
		enableVirtualTerminal(out)
		enableVirtualTerminal(errOut)
	}
	return &Printer{
		Out:       out,
		ErrOut:    errOut,
		JSON:      jsonMode,
		Quiet:     quiet,
		ColorMode: mode,
		NoColor:   noColor,
		useColor:  useColor,
	}
}

// IsInteractive reports whether w is a terminal character device.
func IsInteractive(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok || f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func resolveColor(out io.Writer, jsonMode bool, mode string, noColor bool) bool {
	if jsonMode || noColor || mode == "never" {
		return false
	}
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("TERM")), "dumb") {
		return false
	}
	if mode == "always" {
		return true
	}
	return IsInteractive(out)
}

// UseColor reports whether ANSI colors are enabled for this Printer.
func (p *Printer) UseColor() bool {
	return p.useColor
}

// WriteJSON emits indented, HTML-unescaped deterministic JSON to stdout.
func (p *Printer) WriteJSON(v any) error {
	enc := json.NewEncoder(p.Out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// WriteError renders a structured CLIError to stderr (JSON when --json is active).
func (p *Printer) WriteError(ce *exitcode.CLIError) {
	if ce == nil {
		return
	}
	if p.JSON {
		payload := struct {
			OK    bool               `json:"ok"`
			Error *exitcode.CLIError `json:"error"`
		}{
			OK:    false,
			Error: ce,
		}
		enc := json.NewEncoder(p.ErrOut)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		_ = enc.Encode(payload)
		return
	}

	prefix := "error"
	if p.useColor && IsInteractive(p.ErrOut) {
		prefix = "\x1b[31merror\x1b[0m"
	}
	_, _ = fmt.Fprintf(p.ErrOut, "%s: %s\n", prefix, ce.Message)
	if len(ce.Candidates) > 0 {
		_, _ = fmt.Fprintln(p.ErrOut, "candidates:")
		for _, c := range ce.Candidates {
			if c.ProfileID != "" {
				_, _ = fmt.Fprintf(p.ErrOut, "  - %s (name: %s, profile: %s)\n", c.ID, c.Name, c.ProfileID)
			} else {
				_, _ = fmt.Fprintf(p.ErrOut, "  - %s (name: %s)\n", c.ID, c.Name)
			}
		}
	}
	if ce.Hint != "" {
		_, _ = fmt.Fprintf(p.ErrOut, "hint: %s\n", ce.Hint)
	}
}

// Style wraps s with a discrete ANSI SGR sequence when color output is enabled.
func (p *Printer) Style(code, s string) string {
	if !p.useColor || code == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

// Heading formats a subtle section heading.
func (p *Printer) Heading(s string) string {
	return p.Style("1;36", s)
}

// Muted formats secondary metadata.
func (p *Printer) Muted(s string) string {
	return p.Style("2", s)
}

// Good formats positive/healthy states.
func (p *Printer) Good(s string) string {
	return p.Style("32", s)
}

// Warn formats warning/external/orphaned states.
func (p *Printer) Warn(s string) string {
	return p.Style("33", s)
}

// Bad formats error/incompatible states.
func (p *Printer) Bad(s string) string {
	return p.Style("31", s)
}

// StatusBadge formats server ownership/runtime status discretely.
func (p *Printer) StatusBadge(running bool, ownership string) string {
	if !running {
		return p.Muted("stopped")
	}
	switch ownership {
	case "managed":
		return p.Good("running (managed)")
	case "external":
		return p.Warn("running (external)")
	case "orphaned":
		return p.Warn("running (orphaned)")
	default:
		return p.Good("running")
	}
}

// BoolBadge formats yes/no compatibility labels.
func (p *Printer) BoolBadge(ok bool, trueLabel, falseLabel string) string {
	if ok {
		return p.Good(trueLabel)
	}
	return p.Bad(falseLabel)
}
