// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Th3Monarch/CraftDeckCLI/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	code := cli.Execute(ctx, os.Args[1:], cli.IO{
		Out:    os.Stdout,
		ErrOut: os.Stderr,
	})
	os.Exit(code)
}
