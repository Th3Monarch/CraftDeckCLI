# CraftDeckCLI

Headless command-line interface for **CraftDeck**, powered by the published Go Core module [`github.com/Th3Monarch/CraftDeck-V4/v4`](https://github.com/Th3Monarch/CraftDeck-V4) (`v4.2.2-core.1`).

> **Scope (`v0.1.0` read-only MVP):** inspects host info, configured servers, cross-process runtime status, Java runtimes, diagnostics, and manages **CLI-only** preferences. No server mutations (`create`, `start`, `stop`, `delete`, `exec`, `logs`) or backups are exposed until the Core public write API is published.

## Installation

### Prebuilt binaries (GitHub Releases)

Download the archive for your platform from [Releases](https://github.com/Th3Monarch/CraftDeckCLI/releases) together with `SHA256SUMS.txt`:

- **Windows (`amd64`):** `craftdeck-v0.1.0-windows-amd64.zip`
  ```powershell
  Get-FileHash .\craftdeck-v0.1.0-windows-amd64.zip -Algorithm SHA256
  Expand-Archive .\craftdeck-v0.1.0-windows-amd64.zip -DestinationPath .\craftdeck-cli
  .\craftdeck-cli\craftdeck.exe version
  ```
- **Linux (`amd64` / `arm64`):** `craftdeck-v0.1.0-linux-<arch>.tar.gz`
  ```bash
  sha256sum -c SHA256SUMS.txt --ignore-missing
  tar -xzf craftdeck-v0.1.0-linux-amd64.tar.gz
  sudo install -m 0755 craftdeck /usr/local/bin/craftdeck
  craftdeck version
  ```
- **macOS (`amd64` / `arm64`):** `craftdeck-v0.1.0-darwin-<arch>.tar.gz`
  ```bash
  shasum -a 256 -c SHA256SUMS.txt --ignore-missing
  tar -xzf craftdeck-v0.1.0-darwin-arm64.tar.gz
  sudo install -m 0755 craftdeck /usr/local/bin/craftdeck
  craftdeck version
  ```

### Build from source

Requires Go `1.26.0`+ (no `replace`, no Wails, no WebView, no CGO required):

```bash
go build -trimpath -ldflags "-s -w \
  -X github.com/Th3Monarch/CraftDeckCLI/internal/buildinfo.Version=0.1.0 \
  -X github.com/Th3Monarch/CraftDeckCLI/internal/buildinfo.Commit=$(git rev-parse --short HEAD) \
  -X github.com/Th3Monarch/CraftDeckCLI/internal/buildinfo.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  ./cmd/craftdeck
```

## Quick start

```bash
craftdeck version
craftdeck system info
craftdeck system paths
craftdeck server list --all
craftdeck server inspect <id|name>
craftdeck server status
craftdeck java list
craftdeck java check --mc 1.21.4
craftdeck diagnostics analyze <id|name>
```

> Shell autocompletion (`completion`) is planned for a future release.

Automation (clean JSON on `stdout`, structured errors on `stderr`, zero ANSI):

```bash
craftdeck server list --json
craftdeck config show --json
```

## Architecture & Docs

- [Architecture](docs/ARCHITECTURE.md)
- [Command Reference](docs/COMMANDS.md)
- [Exit Codes](docs/EXIT_CODES.md)
- [Release Notes](RELEASE_NOTES.md)

## Requirements

- Go `1.26.0`+ when building from source.
- Shared Core module pinned at `github.com/Th3Monarch/CraftDeck-V4/v4 v4.2.2-core.1`.

## License

GPL-3.0-or-later — see [LICENSE](LICENSE).
