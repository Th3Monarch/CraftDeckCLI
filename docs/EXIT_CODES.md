# CraftDeckCLI Exit Codes

| Code | Name | Meaning |
|---|---|---|
| `0` | `OK` | Command succeeded |
| `1` | `Error` | Generic operational or timeout error |
| `2` | `Usage` | Invalid flag/argument, missing required flag, invalid config key/value, invalid path, or ambiguous server name |
| `3` | `NotFound` | Requested server or resource does not exist |
| `4` | `Conflict` | Busy lock or conflicting running/stopped state |
| `5` | `ConfirmationRequired` | Operation requires explicit confirmation |
| `6` | `Unsupported` | Unsupported platform or newer schema version |
| `7` | `ConfigCorrupt` | CLI `config.json` is empty, truncated, or invalid (never overwritten on read; recover with `craftdeck config reset`) |
| `130` | `Canceled` | Canceled by user (`SIGINT`/`SIGTERM` or context cancellation) |
