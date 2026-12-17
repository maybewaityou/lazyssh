# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

lazyssh is a terminal-based interactive SSH connection manager (TUI). It reads/writes `~/.ssh/config` and provides a keyboard-driven UI for managing SSH server fleets — connect, add, edit, delete, pin, ping, search servers, and configure SSH port forwarding.

## Build & Development Commands

```bash
make run              # Run from source
make build            # Quality checks + build binary to ./bin/lazyssh
make test             # Run tests with race detection and coverage
make test-verbose     # Verbose test output
make lint             # Format + golangci-lint
make fmt              # Format code (gofumpt + go fmt)
make quality          # Run fmt + vet + lint
make build-all        # Cross-compile (Linux/macOS/Windows amd64/arm64)
```

Run a single test: `go test -race -v -run TestName ./internal/adapters/...`

Build injects version via ldflags: `-X main.version=... -X main.gitCommit=...`

## Architecture

**Hexagonal (Ports & Adapters) pattern** — dependency flow is always inward:

```
cmd/main.go                     → Entry point, wires all dependencies via cobra
internal/core/domain/server.go  → Domain model (Server struct with 60+ SSH config fields)
internal/core/ports/            → Interfaces: ServerRepository, ServerService
internal/core/services/         → Business logic implementing ports (CRUD, SSH exec, ping, forwarding)
internal/adapters/data/         → SSH config file adapter (implements ServerRepository)
internal/adapters/ui/           → TUI adapter using tview/tcell (implements UI using ServerService)
internal/logger/                → Zap-based logger → ~/.lazyssh/lazyssh.log
```

`main.go` creates: `ssh_config_file.Repository` → `serverService` → `TUI` → cobra root command.

## Key Design Details

- **SSH config parsing**: Uses a forked `github.com/adembc/ssh_config` (via `go.mod replace`). Do not upgrade to the upstream `kevinburke/ssh_config`.
- **Metadata storage**: Pins, tags, SSH connection counts, and last-seen timestamps are stored separately in `~/.lazyssh/metadata.json`, not in the SSH config file.
- **Atomic config writes**: SSH config writes use temp file + rename pattern with rolling backups.
- **Testability**: `FileSystem` interface in the data adapter abstracts disk I/O for testing.
- **OS-specific code**: `sysprocattr_unix.go` / `sysprocattr_windows.go` handle platform differences via build tags.
- **TUI framework**: Built on [tview](https://github.com/rivo/tview) (widget toolkit) over [tcell](https://github.com/gdamore/tcell). The main orchestrator is `internal/adapters/ui/tui.go`.
- **Theme**: Tokyo Night color scheme.

## Code Style

- **License header**: Every `.go` file must have the Apache 2.0 copyright header (enforced by `goheader` linter). The header template is in `.golangci.yml`.
- **Linting**: 30+ linters configured in `.golangci.yml` including gocritic, gosec, revive, staticcheck. Run `make lint` before committing.
- **PR titles**: Must follow semantic format — allowed types: `feat`, `fix`, `improve`, `refactor`, `revert`, `test`, `ci`, `docs`, `chore`. Optional scopes: `ui`, `cli`, `config`, `parser`.
- **Go version**: 1.27.5

## Release

GoReleaser (`.goreleaser.yaml`) triggers on tag push (`v*`). Builds for Linux/macOS/Windows and publishes to Homebrew tap `adembc/homebrew-tap`.
