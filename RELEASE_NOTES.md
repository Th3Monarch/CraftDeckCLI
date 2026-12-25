# CraftDeckCLI Release Notes

## v0.1.0 — Read-Only MVP

First official release of **CraftDeckCLI**, a standalone, headless Go CLI powered by CraftDeck Core (`github.com/Th3Monarch/CraftDeck-V4/v4 v4.2.2-core.1`).

### Included commands (15 MVP + `help`)
- **Version & system:** `version`, `system info`, `system paths`
- **Servers (read-only):** `server list [--all]`, `server inspect <id|name>`, `server status [id|name]`
- **Java:** `java list`, `java check --mc <version> [--java <path>]`
- **Diagnostics:** `diagnostics analyze <id|name>`
- **CLI-only config:** `config path`, `config show`, `config get <key>`, `config set <key> <value>`, `config unset <key>`, `config reset`
- **Shell help:** `help [command...]`

### Guarantees
- **Strictly read-only toward CraftDeck Desktop:** never mutates `instances.json`, `settings.json`, or active Desktop `ServerLease` files (`OwnerApp: "cli"`).
- **Separate CLI config:** stored in `<UserConfigDir>/craftdeck-cli/config.json` with atomic saves; corrupt files are never silently overwritten (exit code `7`).
- **Clean automation:** deterministic `--json` on `stdout`, structured error JSON on `stderr`, zero ANSI in JSON or with `NO_COLOR` / `--no-color`.
- **Semantic exit codes:** `0` OK, `1` error, `2` usage/invalid args/ambiguous server/excluded commands, `3` not found, `4` conflict, `5` confirmation required, `6` unsupported, `7` corrupt CLI config, `130` canceled.
- **Zero Desktop coupling:** no `replace`, no Wails, no WebView, no tray, no dbus, no direct imports of Core `internal/*`.

### Supported artifacts (`CGO_ENABLED=0`)
- `craftdeck-v0.1.0-windows-amd64.zip`
- `craftdeck-v0.1.0-linux-amd64.tar.gz`
- `craftdeck-v0.1.0-linux-arm64.tar.gz`
- `craftdeck-v0.1.0-darwin-amd64.tar.gz`
- `craftdeck-v0.1.0-darwin-arm64.tar.gz`
- `SHA256SUMS.txt`

Verify integrity before running:
- **Windows:** `Get-FileHash .\craftdeck-v0.1.0-windows-amd64.zip -Algorithm SHA256`
- **Linux:** `sha256sum -c SHA256SUMS.txt --ignore-missing`
- **macOS:** `shasum -a 256 -c SHA256SUMS.txt --ignore-missing`

### Limitations (planned for future releases)
- Server lifecycle/write commands (`create`, `import`, `start`, `stop`, `restart`, `delete`, `exec`), external `server logs`, `java install`, and `backup *` await the public Core write API (`CraftDeck-V4`).
- Shell autocompletion (`completion`) is disabled in `v0.1.0` and planned for a future release.
- Package-manager channels (Winget/Scoop/Homebrew/`.deb`) and `update check` are planned for a later phase.
