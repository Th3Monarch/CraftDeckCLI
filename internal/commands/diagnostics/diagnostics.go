// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package diagnostics

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Th3Monarch/CraftDeckCLI/internal/coreclient"
	clirt "github.com/Th3Monarch/CraftDeckCLI/internal/runtime"
)

// NewCommand constructs `craftdeck diagnostics` with `analyze`.
func NewCommand(env *clirt.Env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diagnostics",
		Short: "Analyze server crash reports and Java compatibility issues",
		Args:  cobra.ArbitraryArgs,
		RunE:  clirt.GroupRunE,
	}
	cmd.AddCommand(newAnalyzeCommand(env))
	return cmd
}

func newAnalyzeCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "analyze <id|name>",
		Short:   "Inspect a server for actionable issues and Java mismatches",
		Example: "  craftdeck diagnostics analyze srv-123\n  craftdeck diagnostics analyze Survival --json",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := env.WithTimeout(cmd.Context())
			defer cancel()

			app, closeCore, err := env.OpenCore(ctx)
			if err != nil {
				return err
			}
			defer closeCore()

			srv, err := coreclient.ResolveServer(ctx, app, args[0])
			if err != nil {
				return err
			}
			issues, err := app.Diagnostics().AnalyzeServer(ctx, srv.ID)
			if err != nil {
				return err
			}
			if env.Printer.JSON {
				return env.Printer.WriteJSON(issues)
			}
			if len(issues) == 0 {
				env.Printer.WriteInfo("No diagnostic issues found for %s (%s).", srv.Name, srv.ID)
				return nil
			}
			for _, issue := range issues {
				sev := strings.ToUpper(issue.Severity)
				switch strings.ToLower(issue.Severity) {
				case "error", "critical":
					sev = env.Printer.Bad(sev)
				case "warn", "warning":
					sev = env.Printer.Warn(sev)
				default:
					sev = env.Printer.Muted(sev)
				}
				_, _ = fmt.Fprintf(env.Printer.Out, "[%s] %s (%s)\n", sev, issue.Title, issue.ID)
				if issue.Explanation != "" {
					_, _ = fmt.Fprintf(env.Printer.Out, "  %s\n", issue.Explanation)
				}
				if issue.ActionLabel != "" || issue.ActionValue != "" {
					_, _ = fmt.Fprintf(env.Printer.Out, "  action: %s %s\n", issue.ActionLabel, issue.ActionValue)
				}
			}
			return nil
		},
	}
}
