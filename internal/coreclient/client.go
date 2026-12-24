// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package coreclient

import (
	"context"

	"github.com/Th3Monarch/CraftDeck-V4/v4/pkg/craftdeck"
)

// Options configures a read-only CraftDeck Core client bound to OwnerApp "cli".
type Options struct {
	DataDir    string
	ServersDir string
	Logger     craftdeck.Logger
	Events     craftdeck.EventHandler
}

// Open initializes a read-only CraftDeck Core App identified as OwnerApp "cli".
// It never mutates instances.json, settings.json, or Desktop ServerLease ownership.
func Open(ctx context.Context, opts Options) (*craftdeck.App, error) {
	return craftdeck.New(ctx, craftdeck.Options{
		DataDir:    opts.DataDir,
		ServersDir: opts.ServersDir,
		OwnerApp:   "cli",
		Logger:     opts.Logger,
		Events:     opts.Events,
	})
}
