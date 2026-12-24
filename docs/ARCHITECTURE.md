# CraftDeckCLI Architecture

CraftDeckCLI is a thin, headless Go CLI consuming only the public package:

`github.com/Th3Monarch/CraftDeck-V4/v4/pkg/craftdeck` (`v4.2.2-core.1`, zero `replace`).

## Design Principles

1. **Thin CLI / Thick Core:** all server inventory, Java detection, diagnostics, and cross-process lease ownership live in CraftDeck Core.
2. **Read-Only Safety (v0.1.0):** `internal/coreclient.Open` initializes `craftdeck.New` with `OwnerApp: "cli"`, preserving Desktop `instances.json`, `settings.json`, and `ServerLease` ownership untouched.
3. **Separate CLI Configuration:** preferences live in `<UserConfigDir>/craftdeck-cli/config.json` (overridable via `CRAFTDECK_CLI_CONFIG` or `--config`), saved atomically via temp file + `fsync` + OS replace. Corrupt files are never silently overwritten and exit with code `7`.
4. **Deterministic Terminal Output:** stdlib `text/tabwriter` + discrete ANSI colors honoring `NO_COLOR`, `--no-color`, `TERM=dumb`, and TTY detection; `--json` emits clean indented JSON to `stdout` and structured error envelopes to `stderr`.
5. **Exact Resolution Policy:** server lookups check exact `ID` first, then exact `Name`, then case-insensitive `Name`. Ambiguous matches fail with exit code `2` and list all candidate IDs.
6. **Zero Forbidden Dependencies:** CI enforces zero `replace` directives, zero Wails/WebView/tray/dbus dependencies in `go list -deps ./...`, and zero direct imports of `CraftDeck-V4/v4/internal/*`.
