# CraftDeckCLI

Headless command-line interface for **CraftDeck**, powered by the published Go Core module [`github.com/Th3Monarch/CraftDeck-V4/v4`](https://github.com/Th3Monarch/CraftDeck-V4) (`v4.2.2-core.1`).

> **Scope (v0.1.0 read-only MVP):** inspects host info, configured servers, cross-process runtime status, Java runtimes, diagnostics, and manages **CLI-only** preferences. No server mutations (`create`, `start`, `stop`, `delete`, `exec`, `logs`) or backups are exposed until the Core public write API is published.

## Quick start

```bash
go build ./cmd/craftdeck
./craftdeck version
./craftdeck system info
./craftdeck server list --all
./craftdeck server status
./craftdeck java list
./craftdeck java check --mc 1.21.4
./craftdeck diagnostics analyze <id|name>
```

Automation (clean JSON on `stdout`, structured errors on `stderr`, zero ANSI):

```bash
./craftdeck server list --json
./craftdeck config show --json
```

## Architecture & Docs

- [Architecture](docs/ARCHITECTURE.md)
- [Command Reference](docs/COMMANDS.md)
- [Exit Codes](docs/EXIT_CODES.md)

## Requirements

- Go `1.26.0`+ (no `replace`, no Wails, no WebView, no CGO required for static builds).
- Shared Core module pinned at `github.com/Th3Monarch/CraftDeck-V4/v4 v4.2.2-core.1`.

## License

GPL-3.0-or-later — see [LICENSE](LICENSE).
