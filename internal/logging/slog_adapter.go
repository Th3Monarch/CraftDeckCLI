// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package logging

import (
	"fmt"
	"io"
	"log/slog"
)

// SlogAdapter bridges craftdeck.Logger to stdlib log/slog writing exclusively to stderr.
type SlogAdapter struct {
	logger *slog.Logger
}

// New creates a Core-compatible logger writing to errOut at the requested verbosity.
// When verbose and debug are both false, nil is returned so Core logging stays silent.
func New(errOut io.Writer, verbose, debug bool) *SlogAdapter {
	if errOut == nil || (!verbose && !debug) {
		return nil
	}
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	h := slog.NewTextHandler(errOut, &slog.HandlerOptions{Level: level})
	return &SlogAdapter{logger: slog.New(h)}
}

func (s *SlogAdapter) Debugf(format string, args ...any) {
	if s == nil {
		return
	}
	s.logger.Debug(fmt.Sprintf(format, args...))
}

func (s *SlogAdapter) Infof(format string, args ...any) {
	if s == nil {
		return
	}
	s.logger.Info(fmt.Sprintf(format, args...))
}

func (s *SlogAdapter) Warnf(format string, args ...any) {
	if s == nil {
		return
	}
	s.logger.Warn(fmt.Sprintf(format, args...))
}

func (s *SlogAdapter) Errorf(format string, args ...any) {
	if s == nil {
		return
	}
	s.logger.Error(fmt.Sprintf(format, args...))
}
