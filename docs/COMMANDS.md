# CraftDeckCLI Command Reference (v0.1.0 Read-Only MVP)

## Global Flags

| Flag | Description |
|---|---|
| `--json` | Deterministic JSON on `stdout`, structured errors on `stderr` |
| `--data-dir <path>` | Override Core data directory (`CRAFTDECK_HOME`) |
| `--servers-dir <path>` | Override default Minecraft servers directory (`CRAFTDECK_SERVERS_DIR`) |
| `--config <path>` | Override CLI `config.json` path (`CRAFTDECK_CLI_CONFIG`) |
| `--no-color` | Disable ANSI colors (also honors `NO_COLOR`) |
| `-q, --quiet` | Suppress non-essential informational output |
| `-v, --verbose` | Emit `INFO` logs to `stderr` |
| `--debug` | Emit `DEBUG` logs to `stderr` |
| `--timeout <duration>` | Max duration per command (default `30s`) |

## Precedence

`CLI flag` → `Environment variable` → `craftdeck-cli/config.json` → `Default`

## Commands (15 implemented)

- `craftdeck version` — CLI build info + resolved CraftDeck Core version.
- `craftdeck system info` — host RAM, platform/arch, Core version, default servers dir.
- `craftdeck system paths` — resolved `DataDir`, `ServersDir`, and CLI `config.json`.
- `craftdeck server list [--all]` — active profile servers (or all profiles with `--all`) and live status.
- `craftdeck server inspect <id|name>` — full server metadata + runtime ownership status.
- `craftdeck server status [id|name]` — live status for one or all servers.
- `craftdeck java list` — detected system and managed Java installations.
- `craftdeck java check --mc <ver> [--java <path>]` — Minecraft/Java compatibility check.
- `craftdeck diagnostics analyze <id|name>` — crash-report and Java mismatch analysis.
- `craftdeck config show` — effective configuration values and their origin.
- `craftdeck config path` — CLI `config.json` location.
- `craftdeck config get <key>` — read a CLI config key.
- `craftdeck config set <key> <value>` — atomically persist a CLI config key (`data_dir`, `servers_dir`, `output`, `color`, `timeout`).
- `craftdeck config unset <key>` — restore one key to default.
- `craftdeck config reset` — restore entire CLI `config.json` to defaults (also works when corrupt).
- `craftdeck help [command...]` — contextual help.

> **Built-in shell completion:** Cobra also provides `craftdeck completion <bash|zsh|fish|powershell>` out of the box to generate shell autocompletion scripts.

## Intentionally Not Yet Included

Server mutation/lifecycle commands (`create`, `import`, `start`, `stop`, `restart`, `delete`, `exec`), external `server logs`, `java install`, and `backup *` await the public Core write/IPC API.
