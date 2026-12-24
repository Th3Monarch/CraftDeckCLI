// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Table writes cleanly aligned columns using stdlib text/tabwriter.
type Table struct {
	w       *tabwriter.Writer
	printer *Printer
	headers []string
	started bool
}

// NewTable constructs a Table writing to p.Out.
func (p *Printer) NewTable(headers ...string) *Table {
	return &Table{
		w:       tabwriter.NewWriter(p.Out, 0, 0, 2, ' ', 0),
		printer: p,
		headers: headers,
	}
}

func (t *Table) writeHeader() {
	if t.started || len(t.headers) == 0 {
		return
	}
	t.started = true
	upper := make([]string, len(t.headers))
	for i, h := range t.headers {
		upper[i] = strings.ToUpper(h)
	}
	_, _ = fmt.Fprintln(t.w, strings.Join(upper, "\t"))
}

// AddRow appends a row of string columns.
func (t *Table) AddRow(cols ...string) {
	t.writeHeader()
	_, _ = fmt.Fprintln(t.w, strings.Join(cols, "\t"))
}

// Flush commits the aligned table to stdout.
func (t *Table) Flush() error {
	return t.w.Flush()
}

// KeyValue writes aligned key/value pairs to w with optional heading.
func (p *Printer) WriteKeyValue(heading string, pairs [][2]string) error {
	if heading != "" {
		_, _ = fmt.Fprintln(p.Out, p.Heading(heading))
	}
	tw := tabwriter.NewWriter(p.Out, 0, 0, 2, ' ', 0)
	for _, kv := range pairs {
		_, _ = fmt.Fprintf(tw, "  %s\t%s\n", p.Muted(kv[0]), kv[1])
	}
	return tw.Flush()
}

// WriteLine prints a line to out (or p.Out when out is nil) unless suppressed by quiet/JSON mode.
func (p *Printer) WriteInfo(format string, args ...any) {
	if p.JSON || p.Quiet {
		return
	}
	_, _ = fmt.Fprintf(p.Out, format+"\n", args...)
}

var _ io.Writer
