// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package system

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	clirt "github.com/Th3Monarch/CraftDeckCLI/internal/runtime"
)

type pathsOutput struct {
	DataDir          string `json:"dataDir"`
	DataDirExists    bool   `json:"dataDirExists"`
	ServersDir       string `json:"serversDir"`
	ServersDirExists bool   `json:"serversDirExists"`
	CLIConfig        string `json:"cliConfig"`
	CLIConfigExists  bool   `json:"cliConfigExists"`
}

// NewCommand constructs `craftdeck system` with `info` and `paths`.
func NewCommand(env *clirt.Env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "system",
		Short: "Inspect host capabilities and resolved CraftDeck paths",
		Args:  cobra.ArbitraryArgs,
		RunE:  clirt.GroupRunE,
	}
	cmd.AddCommand(newInfoCommand(env), newPathsCommand(env))
	return cmd
}

func newInfoCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "info",
		Short:   "Show host memory, platform, Core version, and default directories",
		Example: "  craftdeck system info\n  craftdeck system info --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := env.WithTimeout(cmd.Context())
			defer cancel()

			app, closeCore, err := env.OpenCore(ctx)
			if err != nil {
				return err
			}
			defer closeCore()

			info, err := app.SystemInfo(ctx)
			if err != nil {
				return err
			}
			if env.Printer.JSON {
				return env.Printer.WriteJSON(info)
			}
			return env.Printer.WriteKeyValue("System Info", [][2]string{
				{"Core version", info.CoreVersion},
				{"Platform", info.Platform + "/" + info.Arch},
				{"Total RAM", fmt.Sprintf("%d MB", info.TotalRAMMB)},
				{"Recommended max", fmt.Sprintf("%d MB", info.RecommendedMaxMB)},
				{"Servers dir", info.ServersDir},
			})
		},
	}
}

func newPathsCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "paths",
		Short:   "Show resolved Core data, servers, and CLI configuration paths",
		Example: "  craftdeck system paths\n  craftdeck system paths --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := env.WithTimeout(cmd.Context())
			defer cancel()

			app, closeCore, err := env.OpenCore(ctx)
			if err != nil {
				return err
			}
			defer closeCore()

			out := pathsOutput{
				DataDir:          app.DataDir(),
				DataDirExists:    pathExists(app.DataDir()),
				ServersDir:       app.ServersDir(),
				ServersDirExists: pathExists(app.ServersDir()),
				CLIConfig:        env.ConfigPath,
				CLIConfigExists:  pathExists(env.ConfigPath),
			}
			if env.Printer.JSON {
				return env.Printer.WriteJSON(out)
			}
			return env.Printer.WriteKeyValue("Paths", [][2]string{
				{"Data dir", formatPathState(out.DataDir, out.DataDirExists)},
				{"Servers dir", formatPathState(out.ServersDir, out.ServersDirExists)},
				{"CLI config", formatPathState(out.CLIConfig, out.CLIConfigExists)},
			})
		},
	}
}

func pathExists(p string) bool {
	if p == "" {
		return false
	}
	_, err := os.Stat(p)
	return err == nil
}

func formatPathState(p string, exists bool) string {
	if exists {
		return p
	}
	return p + " (not created yet)"
}
