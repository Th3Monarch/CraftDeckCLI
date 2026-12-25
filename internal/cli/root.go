// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package cli

import (
	"context"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	configcmd "github.com/Th3Monarch/CraftDeckCLI/internal/commands/config"
	"github.com/Th3Monarch/CraftDeckCLI/internal/commands/diagnostics"
	"github.com/Th3Monarch/CraftDeckCLI/internal/commands/java"
	"github.com/Th3Monarch/CraftDeckCLI/internal/commands/server"
	"github.com/Th3Monarch/CraftDeckCLI/internal/commands/system"
	"github.com/Th3Monarch/CraftDeckCLI/internal/commands/version"
	"github.com/Th3Monarch/CraftDeckCLI/internal/config"
	"github.com/Th3Monarch/CraftDeckCLI/internal/exitcode"
	"github.com/Th3Monarch/CraftDeckCLI/internal/logging"
	"github.com/Th3Monarch/CraftDeckCLI/internal/output"
	clirt "github.com/Th3Monarch/CraftDeckCLI/internal/runtime"
)

// IO binds standard streams for execution and deterministic testing.
type IO struct {
	Out    io.Writer
	ErrOut io.Writer
}

type globalFlags struct {
	jsonOut    bool
	dataDir    string
	serversDir string
	configPath string
	noColor    bool
	quiet      bool
	verbose    bool
	debug      bool
	timeout    string
}

// NewRootCommand constructs the CraftDeckCLI root Cobra command and wires global flags and MVP commands.
func NewRootCommand(streams IO, envOut **clirt.Env) *cobra.Command {
	if streams.Out == nil {
		streams.Out = os.Stdout
	}
	if streams.ErrOut == nil {
		streams.ErrOut = os.Stderr
	}

	flags := &globalFlags{}
	env := &clirt.Env{
		Printer: output.New(streams.Out, streams.ErrOut, false, false, "auto", false),
		Sources: map[string]string{},
		Timeout: 30 * time.Second,
	}
	if envOut != nil {
		*envOut = env
	}

	root := &cobra.Command{
		Use:           "craftdeck",
		Short:         "Headless command-line interface for CraftDeck",
		Long:          "CraftDeckCLI inspects CraftDeck servers, Java runtimes, host capabilities, and diagnostics using the shared CraftDeck Core (read-only MVP v0.1.0).",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return initializeEnv(cmd, flags, streams, env)
		},
	}

	// Keep shell completion reserved for a future release (not part of the v0.1.0 MVP).
	root.CompletionOptions.DisableDefaultCmd = true

	// Ensure Cobra argument/flag validation errors map to exit code 2.
	root.SetOut(streams.Out)
	root.SetErr(streams.ErrOut)
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return exitcode.NewUsage(err.Error(), "Run `"+cmd.CommandPath()+" --help` for usage.", err)
	})

	pf := root.PersistentFlags()
	pf.BoolVar(&flags.jsonOut, "json", false, "Emit deterministic JSON on stdout (structured errors on stderr)")
	pf.StringVar(&flags.dataDir, "data-dir", "", "Override CraftDeck Core data directory (CRAFTDECK_HOME)")
	pf.StringVar(&flags.serversDir, "servers-dir", "", "Override default Minecraft servers directory")
	pf.StringVar(&flags.configPath, "config", "", "Override CraftDeckCLI config.json path")
	pf.BoolVar(&flags.noColor, "no-color", false, "Disable ANSI colors")
	pf.BoolVarP(&flags.quiet, "quiet", "q", false, "Suppress non-essential informational output")
	pf.BoolVarP(&flags.verbose, "verbose", "v", false, "Enable INFO logs on stderr")
	pf.BoolVar(&flags.debug, "debug", false, "Enable DEBUG logs on stderr")
	pf.StringVar(&flags.timeout, "timeout", "", "Maximum duration per command (e.g. 30s, 2m)")

	root.AddCommand(
		version.NewCommand(env),
		system.NewCommand(env),
		server.NewCommand(env),
		java.NewCommand(env),
		diagnostics.NewCommand(env),
		configcmd.NewCommand(env),
	)
	return root
}

func initializeEnv(cmd *cobra.Command, flags *globalFlags, streams IO, env *clirt.Env) error {
	cfgPath, err := config.ResolvePath(flags.configPath)
	if err != nil {
		return err
	}
	cfg, exists, cfgErr := config.Load(cfgPath)
	env.ConfigPath = cfgPath
	env.ConfigExists = exists
	env.Config = cfg
	env.ConfigErr = cfgErr

	// Output format: flag > env > config > default.
	jsonMode := cfg.Output == "json"
	outSrc := "default"
	if exists && cfgErr == nil {
		outSrc = "config"
	}
	if ev := strings.ToLower(strings.TrimSpace(os.Getenv("CRAFTDECK_CLI_FORMAT"))); ev == "json" || ev == "human" {
		jsonMode = ev == "json"
		outSrc = "env"
	}
	if cmd.Flags().Changed("json") {
		jsonMode = flags.jsonOut
		outSrc = "flag"
	}

	// Color mode: --no-color / NO_COLOR > config > default.
	colorMode := cfg.Color
	colorSrc := "default"
	if exists && cfgErr == nil {
		colorSrc = "config"
	}
	if _, hasNoColor := os.LookupEnv("NO_COLOR"); hasNoColor {
		colorMode = "never"
		colorSrc = "env"
	}
	if flags.noColor {
		colorMode = "never"
		colorSrc = "flag"
	}

	// DataDir: flag > CRAFTDECK_HOME > config > default.
	dataDir := cfg.DataDir
	dataSrc := "default"
	if exists && cfgErr == nil && dataDir != "" {
		dataSrc = "config"
	}
	if ev := strings.TrimSpace(os.Getenv("CRAFTDECK_HOME")); ev != "" {
		dataDir = ev
		dataSrc = "env"
	}
	if cmd.Flags().Changed("data-dir") {
		dataDir = strings.TrimSpace(flags.dataDir)
		dataSrc = "flag"
	}

	// ServersDir: flag > CRAFTDECK_SERVERS_DIR > config > default.
	serversDir := cfg.ServersDir
	serversSrc := "default"
	if exists && cfgErr == nil && serversDir != "" {
		serversSrc = "config"
	}
	if ev := strings.TrimSpace(os.Getenv("CRAFTDECK_SERVERS_DIR")); ev != "" {
		serversDir = ev
		serversSrc = "env"
	}
	if cmd.Flags().Changed("servers-dir") {
		serversDir = strings.TrimSpace(flags.serversDir)
		serversSrc = "flag"
	}

	// Timeout: flag > config > default.
	timeoutStr := cfg.Timeout
	timeoutSrc := "default"
	if exists && cfgErr == nil {
		timeoutSrc = "config"
	}
	if cmd.Flags().Changed("timeout") {
		timeoutStr = strings.TrimSpace(flags.timeout)
		timeoutSrc = "flag"
	}
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil || timeout <= 0 {
		return exitcode.NewUsage("invalid --timeout value: "+timeoutStr, "Provide a positive duration such as 15s, 30s, or 2m.", err)
	}

	env.DataDir = dataDir
	env.ServersDir = serversDir
	env.Timeout = timeout
	env.Sources = map[string]string{
		"data_dir":    dataSrc,
		"servers_dir": serversSrc,
		"output":      outSrc,
		"color":       colorSrc,
		"timeout":     timeoutSrc,
	}
	env.Printer = output.New(streams.Out, streams.ErrOut, jsonMode, flags.quiet, colorMode, flags.noColor)
	env.Progress = output.NewProgressReporter(env.Printer)
	if flags.quiet {
		env.Logger = nil
	} else {
		env.Logger = logging.New(streams.ErrOut, flags.verbose, flags.debug)
	}

	// Allow `config path` and `config reset` to proceed even when config.json is corrupt.
	if cfgErr != nil && !isConfigRecoveryCommand(cmd) {
		return cfgErr
	}
	return nil
}

func isConfigRecoveryCommand(cmd *cobra.Command) bool {
	if cmd == nil {
		return false
	}
	path := cmd.CommandPath()
	return path == "craftdeck config path" || path == "craftdeck config reset"
}

// Execute runs the CLI with args and returns the deterministic exit code.
func Execute(ctx context.Context, args []string, streams IO) int {
	var env *clirt.Env
	root := NewRootCommand(streams, &env)
	root.SetArgs(args)

	if ctx == nil {
		ctx = context.Background()
	}
	if err := root.ExecuteContext(ctx); err != nil {
		ce := normalizeCommandError(err)
		if env == nil || env.Printer == nil {
			env = &clirt.Env{Printer: output.New(streams.Out, streams.ErrOut, hasJSONArg(args), false, "auto", false)}
		} else if hasJSONArg(args) && !env.Printer.JSON {
			env.Printer = output.New(streams.Out, streams.ErrOut, true, false, "never", true)
		}
		env.Printer.WriteError(ce)
		return ce.Code
	}
	return exitcode.OK
}

func normalizeCommandError(err error) *exitcode.CLIError {
	msg := err.Error()
	if strings.HasPrefix(msg, "unknown command ") ||
		strings.HasPrefix(msg, "unknown flag: ") ||
		strings.HasPrefix(msg, "unknown shorthand flag: ") ||
		strings.HasPrefix(msg, "accepts ") ||
		strings.HasPrefix(msg, "requires at least ") ||
		strings.HasPrefix(msg, "requires at most ") ||
		strings.HasPrefix(msg, "invalid argument ") {
		return exitcode.NewUsage(msg, "Run `craftdeck --help` to inspect available commands and flags.", err)
	}
	return exitcode.FromError(err)
}

func hasJSONArg(args []string) bool {
	for _, a := range args {
		if a == "--json" || a == "--json=true" {
			return true
		}
		if a == "--" {
			return false
		}
	}
	return false
}
