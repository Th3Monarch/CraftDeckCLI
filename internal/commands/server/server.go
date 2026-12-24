// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Manuel Guia (Th3Monarch) <craftdeckv4@gmail.com>

package server

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Th3Monarch/CraftDeck-V4/v4/pkg/craftdeck"

	"github.com/Th3Monarch/CraftDeckCLI/internal/coreclient"
	clirt "github.com/Th3Monarch/CraftDeckCLI/internal/runtime"
)

type serverListEntry struct {
	Server craftdeck.Server       `json:"server"`
	Status craftdeck.ServerStatus `json:"status"`
}

// NewCommand constructs `craftdeck server` with strictly read-only subcommands.
func NewCommand(env *clirt.Env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Inspect configured Minecraft servers and runtime status (read-only)",
		Long:  "Read-only queries over configured servers and cross-process runtime status.\nMutating operations and external log streaming will be enabled in a future Core release.",
		Args:  cobra.ArbitraryArgs,
		RunE:  clirt.GroupRunE,
	}
	cmd.AddCommand(newListCommand(env), newInspectCommand(env), newStatusCommand(env))
	return cmd
}

func newListCommand(env *clirt.Env) *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List configured servers and their observed status",
		Example: "  craftdeck server list\n  craftdeck server list --all\n  craftdeck server list --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := env.WithTimeout(cmd.Context())
			defer cancel()

			app, closeCore, err := env.OpenCore(ctx)
			if err != nil {
				return err
			}
			defer closeCore()

			var servers []craftdeck.Server
			if all {
				servers, err = app.Servers().ListAll(ctx)
			} else {
				servers, err = app.Servers().List(ctx)
			}
			if err != nil {
				return err
			}
			statuses, err := app.Servers().AllStatuses(ctx)
			if err != nil {
				return err
			}

			entries := make([]serverListEntry, 0, len(servers))
			for _, s := range servers {
				st, ok := statuses[s.ID]
				if !ok {
					st = craftdeck.ServerStatus{ServerID: s.ID, Ownership: craftdeck.OwnerStopped}
				}
				entries = append(entries, serverListEntry{Server: s, Status: st})
			}

			if env.Printer.JSON {
				return env.Printer.WriteJSON(entries)
			}
			if len(entries) == 0 {
				env.Printer.WriteInfo("No servers configured.")
				return nil
			}
			tbl := env.Printer.NewTable("ID", "NAME", "TYPE", "MC", "PORT", "RAM", "STATUS", "OWNER")
			for _, e := range entries {
				owner := e.Status.OwnerApp
				if owner == "" {
					owner = "-"
				}
				tbl.AddRow(
					e.Server.ID,
					e.Server.Name,
					string(e.Server.Type),
					e.Server.MCVersion,
					strconv.Itoa(e.Server.Port),
					fmt.Sprintf("%dMB", e.Server.MemoryMB),
					env.Printer.StatusBadge(e.Status.Running, e.Status.Ownership),
					owner,
				)
			}
			return tbl.Flush()
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "Include servers from all workspace profiles")
	return cmd
}

func newInspectCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "inspect <id|name>",
		Short:   "Show detailed configuration and live status for one server",
		Example: "  craftdeck server inspect srv-123\n  craftdeck server inspect Survival --json",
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
			st, err := app.Servers().Status(ctx, srv.ID)
			if err != nil {
				return err
			}

			if env.Printer.JSON {
				return env.Printer.WriteJSON(serverListEntry{Server: srv, Status: st})
			}
			tags := "-"
			if len(srv.Tags) > 0 {
				tags = strings.Join(srv.Tags, ", ")
			}
			javaPath := srv.JavaPath
			if javaPath == "" {
				javaPath = "(auto)"
			}
			profile := srv.ProfileID
			if profile == "" {
				profile = "(none)"
			}
			owner := st.OwnerApp
			if owner == "" {
				owner = "-"
			}
			if err := env.Printer.WriteKeyValue("Server: "+srv.Name, [][2]string{
				{"ID", srv.ID},
				{"Profile", profile},
				{"Type", string(srv.Type)},
				{"MC version", srv.MCVersion},
				{"Build", dashEmpty(srv.Build)},
				{"Launch mode", string(srv.LaunchMode)},
				{"Artifact", dashEmpty(firstNonEmpty(srv.JarFile, srv.ArgsFile))},
				{"Port", strconv.Itoa(srv.Port)},
				{"Memory", fmt.Sprintf("%d MB", srv.MemoryMB)},
				{"JVM preset", dashEmpty(srv.JvmPreset)},
				{"Java path", javaPath},
				{"Tags", tags},
				{"Directory", srv.Dir},
				{"Created at", dashEmpty(srv.CreatedAt)},
			}); err != nil {
				return err
			}
			_, _ = fmt.Fprintln(env.Printer.Out)
			return env.Printer.WriteKeyValue("Runtime Status", [][2]string{
				{"State", env.Printer.StatusBadge(st.Running, st.Ownership)},
				{"Ownership", st.Ownership},
				{"Owner app", owner},
				{"PID", strconv.Itoa(int(st.PID))},
				{"Uptime", dashEmpty(st.UptimeDisplay)},
				{"Players", fmt.Sprintf("%d", st.PlayerCount)},
				{"CPU", fmt.Sprintf("%.1f%%", st.CPUPercent)},
				{"Memory used", fmt.Sprintf("%.1f / %d MB", st.MemoryUsedMB, st.MemoryAllocMB)},
			})
		},
	}
}

func newStatusCommand(env *clirt.Env) *cobra.Command {
	return &cobra.Command{
		Use:     "status [id|name]",
		Short:   "Show runtime status for one server or all configured servers",
		Example: "  craftdeck server status\n  craftdeck server status srv-123\n  craftdeck server status --json",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := env.WithTimeout(cmd.Context())
			defer cancel()

			app, closeCore, err := env.OpenCore(ctx)
			if err != nil {
				return err
			}
			defer closeCore()

			if len(args) == 1 {
				srv, err := coreclient.ResolveServer(ctx, app, args[0])
				if err != nil {
					return err
				}
				st, err := app.Servers().Status(ctx, srv.ID)
				if err != nil {
					return err
				}
				if env.Printer.JSON {
					return env.Printer.WriteJSON(st)
				}
				owner := st.OwnerApp
				if owner == "" {
					owner = "-"
				}
				return env.Printer.WriteKeyValue("Status: "+srv.Name, [][2]string{
					{"Server ID", st.ServerID},
					{"State", env.Printer.StatusBadge(st.Running, st.Ownership)},
					{"Owner app", owner},
					{"PID", strconv.Itoa(int(st.PID))},
					{"Uptime", dashEmpty(st.UptimeDisplay)},
					{"Players", fmt.Sprintf("%d", st.PlayerCount)},
					{"CPU", fmt.Sprintf("%.1f%%", st.CPUPercent)},
					{"Memory used", fmt.Sprintf("%.1f / %d MB", st.MemoryUsedMB, st.MemoryAllocMB)},
				})
			}

			statuses, err := app.Servers().AllStatuses(ctx)
			if err != nil {
				return err
			}
			if env.Printer.JSON {
				return env.Printer.WriteJSON(statuses)
			}
			if len(statuses) == 0 {
				env.Printer.WriteInfo("No servers configured.")
				return nil
			}
			ids := make([]string, 0, len(statuses))
			for id := range statuses {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			tbl := env.Printer.NewTable("ID", "STATE", "OWNER", "PID", "PLAYERS", "MEMORY", "UPTIME")
			for _, id := range ids {
				st := statuses[id]
				owner := st.OwnerApp
				if owner == "" {
					owner = "-"
				}
				tbl.AddRow(
					id,
					env.Printer.StatusBadge(st.Running, st.Ownership),
					owner,
					strconv.Itoa(int(st.PID)),
					strconv.Itoa(st.PlayerCount),
					fmt.Sprintf("%.1f/%dMB", st.MemoryUsedMB, st.MemoryAllocMB),
					dashEmpty(st.UptimeDisplay),
				)
			}
			return tbl.Flush()
		},
	}
}

func dashEmpty(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
