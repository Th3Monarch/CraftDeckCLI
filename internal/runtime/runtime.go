// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package runtime

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/Th3Monarch/CraftDeck-V4/v4/pkg/craftdeck"

	"github.com/Th3Monarch/CraftDeckCLI/internal/config"
	"github.com/Th3Monarch/CraftDeckCLI/internal/coreclient"
	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
	"github.com/Th3Monarch/CraftDeckCLI/internal/logging"
	"github.com/Th3Monarch/CraftDeckCLI/internal/output"
)

// GroupRunE returns a Cobra RunE for parent command groups that prints help on
// zero arguments and returns exit code 2 on unknown subcommands.
func GroupRunE(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return exitcode.NewUsage(
			fmt.Sprintf("unknown command %q for %q", args[0], cmd.CommandPath()),
			fmt.Sprintf("Run `%s --help` to inspect available subcommands.", cmd.CommandPath()),
			nil,
		)
	}
	return cmd.Help()
}

// Env holds resolved per-invocation state shared across CLI command packages.
type Env struct {
	Printer      *output.Printer
	Progress     *output.ProgressReporter
	Logger       *logging.SlogAdapter
	Config       config.Config
	ConfigPath   string
	ConfigExists bool
	ConfigErr    error
	Sources      map[string]string
	DataDir      string
	ServersDir   string
	Timeout      time.Duration
}

// WithTimeout returns a child context bounded by e.Timeout.
func (e *Env) WithTimeout(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	if e.Timeout <= 0 {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, e.Timeout)
}

// OpenCore opens a strictly read-only CraftDeck Core instance identified as OwnerApp "cli".
// Callers must always invoke the returned cleanup function.
func (e *Env) OpenCore(ctx context.Context) (*craftdeck.App, func(), error) {
	if e.ConfigErr != nil {
		return nil, func() {}, e.ConfigErr
	}
	app, err := coreclient.Open(ctx, coreclient.Options{
		DataDir:    e.DataDir,
		ServersDir: e.ServersDir,
		Logger:     e.Logger,
		Events:     e.Progress,
	})
	if err != nil {
		return nil, func() {}, err
	}
	cleanup := func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if cerr := app.Close(closeCtx); cerr != nil && e.Logger != nil {
			e.Logger.Warnf("close core: %v", cerr)
		}
	}
	return app, cleanup, nil
}

// RequireCleanConfig returns e.ConfigErr if the CLI config file exists and is corrupt/unsupported.
func (e *Env) RequireCleanConfig() error {
	if e.ConfigErr != nil {
		return e.ConfigErr
	}
	if e.ConfigPath == "" {
		return fmt.Errorf("CLI config path could not be resolved")
	}
	return nil
}
