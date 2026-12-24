// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package java

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
	clirt "github.com/Th3Monarch/CraftDeckCLI/internal/runtime"
)

// NewCommand constructs `craftdeck java` with `list` and `check`.
func NewCommand(env *clirt.Env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "java",
		Short: "Detect local Java runtimes and check Minecraft compatibility",
		Args:  cobra.ArbitraryArgs,
		RunE:  clirt.GroupRunE,
	}
	cmd.AddCommand(newListCommand(env), newCheckCommand(env))
	return cmd
}

func newListCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List detected Java installations on this host and managed runtimes directory",
		Example: "  craftdeck java list\n  craftdeck java list --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := env.WithTimeout(cmd.Context())
			defer cancel()

			app, closeCore, err := env.OpenCore(ctx)
			if err != nil {
				return err
			}
			defer closeCore()

			installs, err := app.Java().Detect(ctx)
			if err != nil {
				return err
			}
			if env.Printer.JSON {
				return env.Printer.WriteJSON(installs)
			}
			if len(installs) == 0 {
				env.Printer.WriteInfo("No Java installations detected.")
				return nil
			}
			tbl := env.Printer.NewTable("MAJOR", "VERSION", "VENDOR", "SOURCE", "DEFAULT", "PATH")
			for _, j := range installs {
				source := "system"
				if j.IsManaged {
					source = "managed"
				}
				def := "no"
				if j.IsDefault {
					def = "yes"
				}
				vendor := j.Vendor
				if vendor == "" {
					vendor = "-"
				}
				tbl.AddRow(
					strconv.Itoa(j.MajorVersion),
					j.Version,
					vendor,
					source,
					def,
					j.Path,
				)
			}
			return tbl.Flush()
		},
	}
}

func newCheckCommand(env *clirt.Env) *cobra.Command {
	var mcVersion string
	var javaPath string
	cmd := &cobra.Command{
		Use:     "check",
		Short:   "Verify whether a Java runtime satisfies a Minecraft version",
		Example: "  craftdeck java check --mc 1.21.4\n  craftdeck java check --mc 1.20.1 --java /path/to/java --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(mcVersion) == "" {
				return exitcode.NewUsage(
					"required flag --mc not set",
					"Specify a Minecraft version, e.g. `craftdeck java check --mc 1.21.4`.",
					nil,
				)
			}
			ctx, cancel := env.WithTimeout(cmd.Context())
			defer cancel()

			app, closeCore, err := env.OpenCore(ctx)
			if err != nil {
				return err
			}
			defer closeCore()

			res, err := app.Java().CheckCompatibility(ctx, strings.TrimSpace(mcVersion), strings.TrimSpace(javaPath))
			if err != nil {
				return err
			}
			if env.Printer.JSON {
				return env.Printer.WriteJSON(res)
			}
			selected := res.SelectedPath
			if selected == "" {
				selected = "(none)"
			}
			return env.Printer.WriteKeyValue("Java Compatibility", [][2]string{
				{"Minecraft", res.MCVersion},
				{"Compatible", env.Printer.BoolBadge(res.Compatible, "yes", "no")},
				{"Required Java", fmt.Sprintf("min %d / rec %d", res.MinJava, res.RecJava)},
				{"Selected", fmt.Sprintf("%s (major %d)", selected, res.SelectedMajor)},
				{"Message", res.Message},
			})
		},
	}
	cmd.Flags().StringVar(&mcVersion, "mc", "", "Target Minecraft version (required, e.g. 1.21.4)")
	cmd.Flags().StringVar(&javaPath, "java", "", "Preferred Java executable path to test")
	return cmd
}
