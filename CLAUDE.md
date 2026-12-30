# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Sesh is a smart terminal session manager written in Go that helps users create and manage tmux sessions quickly and easily using zoxide. It's a CLI tool that integrates with tmux and zoxide to provide intelligent session management.

## Core Architecture

- **Module**: `github.com/joshmedeski/sesh/v2`
- **Go Version**: 1.26.0
- **Main Entry Point**: `main.go` → `seshcli.App()`

### Key Packages

- `seshcli/` - CLI commands and dependency injection (`deps.go` wires all dependencies)
- `lister/` - Lists sessions from various sources (tmux, zoxide, config, tmuxinator)
- `connector/` - Handles session connections with type-specific strategies
- `namer/` - Session naming with strategy pattern (git bare → git → directory fallback)
- `configurator/` - Configuration management (`sesh.toml` in `$XDG_CONFIG_HOME/sesh`)
- `mux/` - Multiplexer interface every session operation goes through (`mux.Mux` plus optional `PaneNavigator`/`ClientSwitcher` capabilities); implemented by `tmux/`, `herdr/` (the herdr terminal UI, over its socket) `herdrapp/` (the Herdr desktop app, via the `herdr-app` and `hc` CLIs) and `rex/` (Rex, via the `rex` CLI)
- `tmux/`, `zoxide/`, `tmuxinator/` - External tool integrations
- `nativehost/` - Native messaging host and installer the browser extension talks to (`sesh browser`)
- `extension/` - The browser extension (TypeScript, own toolchain); messages in `extension/protocol/` are tested from `nativehost/`
- `model/` - Shared data structures (Config, SeshSession, ConnectOpts)

### Dependency Injection Pattern

Dependencies are wired in `seshcli/deps.go`:
- `BaseDeps` - Config-free dependencies (exec, os, path, shell wrappers)
- `Deps` - Config-dependent dependencies (lister, connector, namer, etc.)
- `NewBaseDeps()` → `BuildAll(configPath)` creates the full dependency graph

### Naming Strategy

The `namer` package determines session names using a strategy chain:
1. Git bare repository name (looks for `.bare` folder)
2. Git repository name (from remote or directory)
3. Directory name (respects `dir_length` config)

## Common Development Commands

### Using justfile (preferred)
```bash
just build          # Build to $GOPATH/bin/sesh
just build v2.0.0   # Build with specific version
just test           # Run tests with coverage (regenerates mocks first)
just mock           # Generate mocks only
just lint           # golangci-lint at the version CI pins
just ext-build      # build the browser extension into extension/dist
just man            # regenerate and open man/sesh.1; run after any CLI flag or command change
just hooks          # run `just lint` as a pre-commit hook
```

### Direct commands
```bash
go test -run TestFunctionName ./package/...  # Run single test
go test -cover -race ./namer/...             # Test specific package
```

### Generate mocks
Mocks are configured in `.mockery.yaml` and placed alongside interfaces:
```bash
just mock
# Or: GOFLAGS="-buildvcs=false" go tool mockery
```

## Configuration

- Config file: `$XDG_CONFIG_HOME/sesh/sesh.toml` or `~/.config/sesh/sesh.toml`
- Custom path: `sesh --config /path/to/sesh.toml <command>`
- Test config examples: `configurator/testdata/`

## Development Notes

- Always prefer `just` commands over raw `go` commands when a justfile recipe exists
- All external dependencies use interfaces for testability (see wrapper packages: `execwrap`, `oswrap`, `pathwrap`)
- Mock files follow pattern `mock_*.go` in the same package as the interface
- Follow existing patterns for error handling and `slog` logging
- User docs live in `docs/guide/`, one page per topic. `README.md` only covers install, a quick start, and links to the guides, so document new features and options in the matching guide page
- Whenever `README.md` or a page in `docs/guide/` changes, apply the same change to `README.zh-cn.md` or the same page in `docs/guide/zh-cn/` (translated to Simplified Chinese) in the same commit
- Guide pages need `title`, `description`, and a unique `order` in their frontmatter, and start headings at `##`. Link to other guide pages with relative links and to anything else in the repo with a full URL. `internal/docscheck` tests all of this

## Windows

CI runs the tests on `windows-latest`; nothing in the local loop (`just test`, `just lint`, the pre-commit hook) does. A test that passes on macOS can still fail there, so check every new or changed test against these before pushing. Each one has broken CI before:

- **Shell paths.** `ShellCmd` runs `$SHELL -c`, falling back to `sh` on `PATH` (Git for Windows provides it on the runner). Never hardcode `/bin/sh` or `/bin/bash`; to force POSIX `sh` in a test, use `t.Setenv("SHELL", "")`.
- **Path separators.** `filepath` functions return backslashes on Windows, including in paths embedded in error messages. Build expected values with `filepath.Join`/`filepath.FromSlash`, never with `/`-joined literals like `"/home/testuser/.config/..."`.
- **Unix-only features.** Unix sockets and tools that only exist on Unix (tmux, tmuxinator) need a real Windows path or a `runtime.GOOS == "windows"` skip, not a test that assumes them.

Paths that only flow through mocks never reach the OS and are fine; the risk is a test that touches the real filesystem, environment, or a real process.
