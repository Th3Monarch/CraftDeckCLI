// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package configcmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Th3Monarch/CraftDeckCLI/internal/config"
	clirt "github.com/Th3Monarch/CraftDeckCLI/internal/runtime"
)

type showOutput struct {
	Path    string            `json:"path"`
	Exists  bool              `json:"exists"`
	Values  map[string]string `json:"values"`
	Sources map[string]string `json:"sources"`
}

// NewCommand constructs `craftdeck config` managing CLI-only preferences.
func NewCommand(env *clirt.Env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage CraftDeckCLI preferences (separate from Desktop settings.json)",
		Long:  "Reads and writes only CraftDeckCLI's own config.json. Never modifies CraftDeck Desktop settings.json or instances.json.",
		Args:  cobra.ArbitraryArgs,
		RunE:  clirt.GroupRunE,
	}
	cmd.AddCommand(
		newShowCommand(env),
		newPathCommand(env),
		newGetCommand(env),
		newSetCommand(env),
		newUnsetCommand(env),
		newResetCommand(env),
	)
	return cmd
}

func newPathCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "path",
		Short:   "Print the path to CraftDeckCLI's config.json",
		Example: "  craftdeck config path\n  craftdeck config path --json",
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if env.Printer.JSON {
				return env.Printer.WriteJSON(map[string]any{
					"path":   env.ConfigPath,
					"exists": env.ConfigExists,
				})
			}
			_, err := fmt.Fprintln(env.Printer.Out, env.ConfigPath)
			return err
		},
	}
}

func newShowCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "show",
		Short:   "Show effective CLI configuration and value origins",
		Example: "  craftdeck config show\n  craftdeck config show --json",
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := env.RequireCleanConfig(); err != nil {
				return err
			}
			values := map[string]string{
				"data_dir":    env.DataDir,
				"servers_dir": env.ServersDir,
				"output":      effectiveOutput(env),
				"color":       effectiveColor(env),
				"timeout":     env.Timeout.String(),
			}
			out := showOutput{
				Path:    env.ConfigPath,
				Exists:  env.ConfigExists,
				Values:  values,
				Sources: env.Sources,
			}
			if env.Printer.JSON {
				return env.Printer.WriteJSON(out)
			}
			tbl := env.Printer.NewTable("KEY", "VALUE", "SOURCE")
			for _, k := range config.ValidKeys() {
				val := values[k]
				if val == "" {
					val = "(default)"
				}
				tbl.AddRow(k, val, env.Sources[k])
			}
			return tbl.Flush()
		},
	}
}

func newGetCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "get <key>",
		Short:   "Get a single CLI configuration value from config.json",
		Example: "  craftdeck config get output\n  craftdeck config get timeout --json",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := env.RequireCleanConfig(); err != nil {
				return err
			}
			val, err := env.Config.Get(args[0])
			if err != nil {
				return err
			}
			if env.Printer.JSON {
				return env.Printer.WriteJSON(map[string]string{
					"key":   args[0],
					"value": val,
				})
			}
			_, err = fmt.Fprintln(env.Printer.Out, val)
			return err
		},
	}
}

func newSetCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "set <key> <value>",
		Short:   "Set a CLI configuration value atomically in config.json",
		Example: "  craftdeck config set output json\n  craftdeck config set timeout 45s",
		Args:    cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := env.RequireCleanConfig(); err != nil {
				return err
			}
			next := env.Config
			if err := next.Set(args[0], args[1]); err != nil {
				return err
			}
			if err := config.Save(env.ConfigPath, next); err != nil {
				return err
			}
			env.Config = next
			env.ConfigExists = true
			if env.Printer.JSON {
				val, _ := next.Get(args[0])
				return env.Printer.WriteJSON(map[string]any{
					"updated": true,
					"key":     args[0],
					"value":   val,
					"path":    env.ConfigPath,
				})
			}
			env.Printer.WriteInfo("Set %s = %s", args[0], args[1])
			return nil
		},
	}
}

func newUnsetCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "unset <key>",
		Short:   "Reset a single CLI configuration key back to its default",
		Example: "  craftdeck config unset data_dir",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := env.RequireCleanConfig(); err != nil {
				return err
			}
			next := env.Config
			if err := next.Unset(args[0]); err != nil {
				return err
			}
			if err := config.Save(env.ConfigPath, next); err != nil {
				return err
			}
			env.Config = next
			env.ConfigExists = true
			if env.Printer.JSON {
				return env.Printer.WriteJSON(map[string]any{
					"unset": true,
					"key":   args[0],
					"path":  env.ConfigPath,
				})
			}
			env.Printer.WriteInfo("Unset %s", args[0])
			return nil
		},
	}
}

func newResetCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "reset",
		Short:   "Restore CraftDeckCLI config.json to clean defaults",
		Example: "  craftdeck config reset",
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if env.ConfigPath == "" {
				return env.RequireCleanConfig()
			}
			defaults := config.Defaults()
			if err := config.Save(env.ConfigPath, defaults); err != nil {
				return err
			}
			env.Config = defaults
			env.ConfigExists = true
			env.ConfigErr = nil
			if env.Printer.JSON {
				return env.Printer.WriteJSON(map[string]any{
					"reset":  true,
					"path":   env.ConfigPath,
					"config": defaults,
				})
			}
			env.Printer.WriteInfo("Reset CLI config to defaults: %s", env.ConfigPath)
			return nil
		},
	}
}

func effectiveOutput(env *clirt.Env) string {
	if env.Printer.JSON {
		return "json"
	}
	return "human"
}

func effectiveColor(env *clirt.Env) string {
	if env.Printer.NoColor {
		return "never"
	}
	return env.Printer.ColorMode
}
