// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package version

import (
	"runtime"

	"github.com/spf13/cobra"

	"github.com/Th3Monarch/CraftDeckCLI/internal/buildinfo"
	clirt "github.com/Th3Monarch/CraftDeckCLI/internal/runtime"
)

type versionOutput struct {
	CLIVersion  string `json:"cliVersion"`
	Commit      string `json:"commit"`
	BuildDate   string `json:"buildDate"`
	CoreVersion string `json:"coreVersion"`
	GoVersion   string `json:"goVersion"`
	Platform    string `json:"platform"`
	Arch        string `json:"arch"`
}

// NewCommand constructs `craftdeck version`.
func NewCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show CraftDeckCLI and CraftDeck Core versions",
		Long:  "Prints CraftDeckCLI build metadata together with the embedded CraftDeck Core Go module version.",
		Example: "  craftdeck version\n  craftdeck version --json",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := env.WithTimeout(cmd.Context())
			defer cancel()

			app, closeCore, err := env.OpenCore(ctx)
			if err != nil {
				return err
			}
			defer closeCore()

			sys, err := app.SystemInfo(ctx)
			if err != nil {
				return err
			}
			payload := versionOutput{
				CLIVersion:  buildinfo.Version,
				Commit:      buildinfo.Commit,
				BuildDate:   buildinfo.BuildDate,
				CoreVersion: sys.CoreVersion,
				GoVersion:   runtime.Version(),
				Platform:    sys.Platform,
				Arch:        sys.Arch,
			}
			if env.Printer.JSON {
				return env.Printer.WriteJSON(payload)
			}
			return env.Printer.WriteKeyValue("CraftDeckCLI", [][2]string{
				{"CLI version", payload.CLIVersion},
				{"Core version", payload.CoreVersion},
				{"Go version", payload.GoVersion},
				{"Platform", payload.Platform + "/" + payload.Arch},
				{"Commit", payload.Commit},
				{"Build date", payload.BuildDate},
			})
		},
	}
}
