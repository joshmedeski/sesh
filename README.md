<p align="center">
  <img src="sesh-hero.jpg" alt="Hands typing on a keyboard with green lightning arcing from each fingertip into the keys" />
</p>

<h1 align="center">Sesh, the smart multiplexer session manager</h1>

<p align="center">
  <a href="https://github.com/joshmedeski/sesh/actions/workflows/test.yml">
    <img alt="tests" src="https://github.com/joshmedeski/sesh/actions/workflows/test.yml/badge.svg" />
  </a>
  <a href="https://pkg.go.dev/github.com/joshmedeski/sesh/v2">
    <img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/joshmedeski/sesh/v2.svg" />
  </a>
  <a href="https://opensource.org/licenses/MIT">
    <img src="https://img.shields.io/badge/License-MIT-yellow.svg" />
  </a>
</p>

<div align="center">

[English](README.md) | [简体中文](README.zh-cn.md)

</div>

Sesh is a CLI that helps you create and manage terminal multiplexer sessions quickly and easily. It supports [tmux](https://github.com/tmux/tmux), [herdr](https://herdr.dev) (both its terminal UI and its desktop app), and [Rex](https://www.superlogical.com/rex).

- **Smart session creation** - automatically names sessions based on git repo, git remote, or directory
- **Frecency ranking** - jump to your most-used projects instantly, with a built-in store that imports your zoxide history
- **Session configuration** - define startup commands, windows, panes, and preview commands per project in `sesh.toml`
- **Wildcard configs** - apply settings to all projects matching a glob pattern
- **Built-in picker** - interactive session selector, or integrate with fzf, television, or gum
- **Smart URL opener** - pick links from the current tmux pane and open them in your browser, with previews of GitHub issues, PRs, and pages, and bare `#1234` references resolved to your repo
- **Clone and connect** - clone a git repo and start a session in one step
- **Mkdir and connect** - create a new directory (relative or absolute path) and start a session in one step
- **Last session switching** - seamlessly bounce between your two most recent sessions
- **Root session navigation** - jump to the root of a git worktree or repository
- **Nerd Font icons** - display session type icons in your picker
- **Shell completions** - tab completion for Bash, Zsh, Fish, and PowerShell

> [!NOTE]
> ⭐ If you find sesh useful, please star the repo — it helps the project grow and reach more developers!

> [!TIP]
> Want to see more features and help sesh mature? Consider [sponsoring the project](https://github.com/sponsors/joshmedeski) to support ongoing development.

## Videos

<table>
  <tr>
    <td width="50%">
      <a href="https://youtu.be/-yX3GjZfb5Y?si=iFG8qNro1hmZjJFY" target="_blank">
        <img src="./smart-tmux-sessions-with-sesh.jpeg" alt="Smart terminal sessions with sesh">
      <p><strong>Intro from Josh Medeski (sesh's creator)</strong></p>
      </a>
    </td>
    <td width="50%">
      <a href="https://www.youtube.com/watch?v=ejdzk_L6nIk" target="_blank">
        <img src="./devops-toolbox-video-thumb.jpeg" alt="DevOps Toolbox - sesh">
      <p><strong>Review from DevOps Toolbox</strong></p>
      </a>
    </td>
  </tr>
</table>

## Demo

<p align="center">
  <img src="sesh-demo.gif" alt="sesh demo: opening the session picker, fuzzy finding a project, and jumping between sessions with keyboard shortcuts" />
</p>

## How to install

With [Homebrew](https://brew.sh/):

```sh
brew install sesh
```

With Go:

```sh
go install github.com/joshmedeski/sesh/v2@latest
```

See [Installation](docs/guide/installation.md) for Arch, Fedora, RHEL, openSUSE, Debian, Ubuntu, Conda, and Nix.

## Quick start

List your sessions and most-used directories, then connect to one. Sesh creates the session if it doesn't exist yet:

```sh
sesh list
sesh connect ~/projects/my-app
```

Or choose from the built-in picker:

```sh
sesh picker
```

Sesh works best on a key. For tmux, add this to your `tmux.conf` to open the picker in a popup with `<prefix>+K`:

```sh
bind-key "K" display-popup -h 90% -w 50% -E "sesh picker"
```

If you prefer fzf, television, gum, or a zsh keybind, see [Shell and tmux integration](docs/guide/shell-and-tmux.md).

### Recommended tmux Settings

```sh
bind-key x kill-pane # skip "kill-pane 1? (y/n)" prompt
set -g detach-on-destroy off  # don't exit from tmux when closing a session
bind -N "last-session (via sesh) " L run-shell "sesh last" # go back to the previous session
```

## Configuration

Sesh works without any configuration. To customize it, create `~/.config/sesh/sesh.toml`:

```toml
#:schema https://github.com/joshmedeski/sesh/raw/main/sesh.schema.json

[default_session]
preview_command = "eza --all --git --icons --color=always {}"

[[session]]
name = "tmux config"
path = "~/c/dotfiles/.config/tmux"
startup_command = "nvim tmux.conf"

[[wildcard]]
pattern = "~/projects/*"
startup_command = "nvim"
```

See [Configuration](docs/guide/configuration.md) for autocomplete, naming, sorting, and caching.

## Guides

### Shell Completion

[Set up tab completion](docs/guide/installation.md#shell-completion) for Bash, Zsh, Fish, and PowerShell.

### Basic usage

[Bind sesh to a key](docs/guide/shell-and-tmux.md) with fzf, television, gum, or zsh, and format its list.

### Window management

[Manage windows](docs/guide/commands.md#window-management), [create directories](docs/guide/commands.md#create-a-directory-and-connect), [run project scripts](docs/guide/commands.md#run-project-scripts), [open URLs](docs/guide/commands.md#open-urls-from-the-pane), and [jump to the root session](docs/guide/commands.md#connect-to-root).

### Picker TUI

[Configure the built-in picker](docs/guide/picker.md): its keys, icons, and preview pane.

### Session Configuration

[Define sessions](docs/guide/sessions.md) with startup commands, aliases, windows, panes, and wildcards.

### Worktrees

[Connect to a worktree](docs/guide/worktrees.md) for a GitHub issue or pull request, from the terminal, browser, or clipboard.

### Custom sources

[List sessions from any shell command](docs/guide/custom-sources.md), with recipes for tmuxinator, SSH, Tailscale, Kubernetes, and more.

### Multiplexers

[Choose and set up a multiplexer](docs/guide/multiplexers.md): tmux, psmux, herdr, the Herdr desktop app, or Rex.

### Frecency for directories

[How sesh ranks directories](docs/guide/frecency.md), and how to use zoxide, fasd, or autojump instead.

### Extensions

[Use sesh outside the terminal](docs/guide/integrations.md) from [your browser](docs/guide/browser-extension.md), Raycast, Ulauncher, or Walker.

### Agent skill

[Teach coding agents to use sesh](docs/guide/integrations.md#agent-skill) for sessions and windows.

## Contributing

Want to contribute? Check out our [Contributing Guide](CONTRIBUTING.md) to get started.

## Background (the "t" script)

Sesh is the successor to my popular [t-smart-tmux-session-manager](https://github.com/joshmedeski/t-smart-tmux-session-manager) tmux plugin. After a year of development and over 250 stars, it's clear that people enjoy the idea of a smart session manager. However, I've always felt that the tmux plugin was a bit of a hack. It's a bash script that runs in the background and parses the output of tmux commands. It works, but it's not ideal and isn't flexible enough to support other terminal multiplexers.

I've decided to start over and build a session manager from the ground up. This time, I'm using a language that's more suited for the task: Go. Go is a compiled language that's fast, statically typed, and has a great standard library. It's perfect for a project like this. I've also decided to make this session manager multiplexer agnostic. It will be able to work with any terminal multiplexer, including tmux, zellij, Wezterm, and more.

The first step is to build a CLI that can interact with tmux and be a drop-in replacement for my previous tmux plugin. Once that's complete, I'll extend it to support other terminal multiplexers.

## Alternatives

These community projects bring the sesh workflow to other terminals and multiplexers.

### Herdr

- [herdr-plugin-sesh](https://github.com/fullerzz/herdr-plugin-sesh): sesh-style workspace picker for [Herdr](https://herdr.dev/), with zoxide integration

### Rex

- [resh](https://github.com/CruelAddict/resh): native macOS session manager for [Rex](https://www.superlogical.com/rex), inspired by sesh
- [sex](https://github.com/rtuszik/sex): session manager for Rex, built on sesh

### WezTerm

- [smart_workspace_switcher.wezterm](https://github.com/MLFlexer/smart_workspace_switcher.wezterm): smart workspace switcher for [WezTerm](https://wezterm.org/), inspired by sesh's predecessor, the "t" script

### Zellij

- [noren](https://github.com/MaySeikatsu/noren): sesh-style session manager for [Zellij](https://zellij.dev), with zoxide and fzf integration

## StarMapper

<a href="https://starmapper.bruniaux.com/joshmedeski/sesh?utm_source=map-embed&utm_medium=readme&utm_campaign=stargazer-map">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://starmapper.bruniaux.com/api/map-image/joshmedeski/sesh?theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://starmapper.bruniaux.com/api/map-image/joshmedeski/sesh?theme=light" />
    <img alt="StarMapper" src="https://starmapper.bruniaux.com/api/map-image/joshmedeski/sesh" />
  </picture>
</a>

## Contributors

<a href="https://github.com/joshmedeski/sesh/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=joshmedeski/sesh" />
</a>

Made with [contrib.rocks](https://contrib.rocks).

## Star History

[![Star History Chart](https://star-history.dera.page/svg?repos=joshmedeski/sesh&type=Date)](https://star-history.dera.page/#joshmedeski/sesh&Date)
