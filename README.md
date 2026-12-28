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

## Table of Contents

<table>
  <tr>
    <td>

- [Videos](#videos)
- [Demo](#demo)
- [How to install](#how-to-install)
- [Shell Completion](#shell-completion)
- [Extensions](#extensions)
- [Agent skill](#agent-skill)
- [How to use](#how-to-use)
- [Recommended tmux Settings](#recommended-tmux-settings)

</td>
    <td>

- [Bonus](#bonus)
- [Configuration](#configuration)
- [Contributing](#contributing)
- [Background (the "t" script)](#background-the-t-script)
- [Contributors](#contributors)
- [Star History](#star-history)

</td>
  </tr>
</table>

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

<details>
  <summary>Homebrew</summary>

To install sesh, run the following [homebrew](https://brew.sh/) command:

```sh
brew install sesh
```

</details>

<details>
  <summary>Arch Linux AUR</summary>

To install sesh, run the following [yay](https://aur.archlinux.org/packages/yay) command:

```sh
yay -S sesh-bin
```

</details>

<details>
  <summary>Fedora (Copr)</summary>

Sesh is available from the [buckaroogeek/Tmux_sesh](https://copr.fedorainfracloud.org/coprs/buckaroogeek/Tmux_sesh/) Copr repository (Fedora and EPEL 10):

```sh
sudo dnf copr enable buckaroogeek/Tmux_sesh
sudo dnf install tmux-sesh
```

</details>

<details>
  <summary>openSUSE (zypper)</summary>

Add the sesh RPM repository so `zypper up` keeps sesh current:

```sh
sudo zypper addrepo --refresh https://joshmedeski.github.io/sesh/rpm/sesh.repo
sudo zypper install sesh
```

The repository only hosts the latest release. To roll back, install an older `.rpm` from the [releases page](https://github.com/joshmedeski/sesh/releases) and lock it so `zypper up` leaves it alone:

```sh
sudo zypper install --oldpackage ./sesh_*_linux_amd64.rpm
sudo zypper addlock sesh
```

Run `sudo zypper removelock sesh` to resume updates.

</details>

<details>
  <summary>Fedora / RHEL (dnf)</summary>

Add the sesh RPM repository so `dnf upgrade` keeps sesh current:

```sh
# Fedora 41+ (dnf5)
sudo dnf config-manager addrepo --from-repofile=https://joshmedeski.github.io/sesh/rpm/sesh.repo
sudo dnf install sesh

# RHEL / Rocky / Alma 9+ (dnf4)
sudo dnf install dnf-plugins-core
sudo dnf config-manager --add-repo https://joshmedeski.github.io/sesh/rpm/sesh.repo
sudo dnf install sesh
```

If you installed `tmux-sesh` from Copr, run `sudo dnf remove tmux-sesh` first.

The repository only hosts the latest release. To roll back, download an older `.rpm` from the [releases page](https://github.com/joshmedeski/sesh/releases), downgrade to it, and lock it so `dnf upgrade` leaves it alone:

```sh
sudo dnf downgrade ./sesh_*_linux_amd64.rpm
sudo dnf versionlock add sesh
```

On dnf4, `versionlock` needs `sudo dnf install python3-dnf-plugin-versionlock`. Run `sudo dnf versionlock delete sesh` to resume updates.

</details>

<details>
  <summary>RPM / DEB packages</summary>

Download the `.rpm` or `.deb` for your architecture from the [latest release](https://github.com/joshmedeski/sesh/releases/latest), then install it with your package manager:

```sh
# openSUSE
sudo zypper install ./sesh_*_linux_amd64.rpm

# Fedora / RHEL
sudo dnf install ./sesh_*_linux_amd64.rpm

# Debian / Ubuntu
sudo apt install ./sesh_*_linux_amd64.deb
```

Replace `amd64` with `arm64` or `386` as needed.

</details>

<details>
  <summary>Go</summary>

Alternatively, you can install Sesh using Go's go install command:

```sh
go install github.com/joshmedeski/sesh/v2@latest
```

This will download and install the latest version of Sesh. Make sure that your Go environment is properly set up.

</details>

<details>
  <summary>Conda</summary>

To install sesh, run **one** of the following commands, depending on your setup:

- Conda/(micro)mamba users

```sh
# Replace with mamba/micromamba if required
conda -c conda-forge install sesh
```

- Pixi users

```sh
pixi global install sesh
```

</details>

<details>
  <summary>Nix</summary>

See the [nix package directory](https://search.nixos.org/packages?channel=unstable&show=sesh&from=0&size=50&sort=relevance&type=packages&query=sesh) for instructions on how to install sesh through the nix platform.

Home Manager users can enable the [`programs.sesh`](https://nix-community.github.io/home-manager/options.xhtml#opt-programs.sesh.enable) module, which installs sesh and writes `sesh.toml` from `programs.sesh.settings`:

```nix
programs.sesh = {
  enable = true;
  settings = {
    session = [
      { name = "Downloads 📥"; path = "~/Downloads"; }
    ];
  };
};
```

</details>

**Note:** Do you want this on another package manager? [Create an issue](https://github.com/joshmedeski/sesh/issues/new) and let me know!

### Upgrade notifications

When a newer release is out, `sesh picker` shows it under the filter and `sesh --version` prints it to stderr, along with how to upgrade (`brew upgrade sesh`, `go install`, or a link to the release). Sesh asks GitHub at most once a day and caches the answer at `$XDG_CACHE_HOME/sesh/latest-release.v1.json`. Nix installs never show it, since Nix manages the upgrade. Set `SESH_NO_UPDATE_NOTIFIER=1` to turn it off.

## Shell Completion

Sesh supports shell completion (tab completion) for Bash, Zsh, Fish, and PowerShell. This helps you discover commands, flags, and arguments by pressing the Tab key.

<details>
  <summary>Bash</summary>

```sh
# Generate completion script
sesh completion bash > sesh-completion.bash

# Install system-wide (recommended)
sudo cp sesh-completion.bash /etc/bash_completion.d/

# Or install user-only
mkdir -p ~/.local/share/bash-completion/completions
cp sesh-completion.bash ~/.local/share/bash-completion/completions/sesh

# Reload your shell
source ~/.bashrc
```

</details>

<details>
  <summary>Zsh</summary>

```sh
# Generate completion script
sesh completion zsh > _sesh

# Install system-wide (recommended)
sudo mkdir -p /usr/local/share/zsh/site-functions
sudo cp _sesh /usr/local/share/zsh/site-functions/

# Or install user-only
mkdir -p ~/.zsh/completions
cp _sesh ~/.zsh/completions/
echo 'fpath=(~/.zsh/completions $fpath)' >> ~/.zshrc
echo 'autoload -U compinit && compinit' >> ~/.zshrc

# Reload your shell
source ~/.zshrc
```

</details>

<details>
  <summary>Fish</summary>

```sh
# Generate and install completion
sesh completion fish > ~/.config/fish/completions/sesh.fish

# Reload fish configuration
source ~/.config/fish/config.fish
```

</details>

<details>
  <summary>PowerShell</summary>

```powershell
# Generate completion script
sesh completion powershell > sesh.ps1

# Create PowerShell profile directory if it doesn't exist
mkdir -p (Split-Path $PROFILE)

# Add to PowerShell profile
Add-Content $PROFILE ". /path/to/sesh.ps1"

# Reload PowerShell
& $PROFILE
```

</details>

After setting up completion, you can press Tab while typing `sesh` to see available commands, flags, and arguments.

## Extensions

## Raycast Extension

The [sesh companion extension](https://www.raycast.com/joshmedeski/sesh) for [Raycast](https://www.raycast.com/) makes it easy to use sesh outside of the terminal.

Here are limitations to keep in mind:

- tmux has to be running before you can use the extension
- The extension caches results for a few seconds, so it may not always be up to date

<a title="Install sesh Raycast Extension" href="https://www.raycast.com/joshmedeski/sesh"><img src="https://www.raycast.com/joshmedeski/sesh/install_button@2x.png?v=1.1" height="64" alt="" style="height: 64px;"></a>

## Ulauncher Extension

For Linux users using [Ulauncher](https://ulauncher.io/) there are two extensions to use sesh outside the terminal:

- [Sesh Session Manager](https://ext.ulauncher.io/-/github-jacostag-sesh-ulauncher)
- [SESHion Manager](https://ext.ulauncher.io/-/github-mrinfinidy-seshion-manager)

Here are limitations to keep in mind for Sesh Session Manager:

- tmux has to be running before you can use the extension

## Walker launcher usage (Linux)

Create an action directly on $XDG_CONFIG_HOME/config.toml

```
[[plugins]]
name = "sesh"
prefix = ";s "
src_once = "sesh list -d -c -t -T"
cmd = "sesh connect --switch %RESULT%"
keep_sort = false
recalculate_score = true
show_icon_when_single = true
switcher_only = true
```

### For the dmenu mode you can use:

#### Fish shell:

set ssession $(sesh l -t -T -d -H | walker -d -f -k -p "Sesh sessions"); sesh cn --switch $ssession

#### Bash/Zsh:

ssession=$(sesh l -t -T -d -H | walker -d -f -k -p "Sesh sessions"); sesh cn --switch $ssession

##### For dmenu launchers replace walker -dfk with dmenu or rofi)

## Agent skill

Sesh ships an [agent skill](https://agentskills.io) that teaches coding agents to start work through sesh instead of shelling out to `tmux new-session`, `tmux new-window`, and `tmux send-keys`. An agent that has it will pick a session or a window depending on whether the work belongs to something already open, resolve names and directories across tmux, zoxide, config, and custom sources, reuse what's already running instead of duplicating it, and leave you where you are when the work is a background step.

Install it with the [`skills`](https://github.com/vercel-labs/skills) CLI:

```sh
# globally, for every project
npx skills add joshmedeski/sesh -g

# or into the current project only
npx skills add joshmedeski/sesh
```

It works with Claude Code, Codex, Cursor, OpenCode, and [dozens of other agents](https://github.com/vercel-labs/skills#supported-agents) — `skills add` will ask which ones to install to, or take `-a claude-code` to pick.

The skill lives at [`skills/sesh/SKILL.md`](skills/sesh/SKILL.md) and is versioned with the CLI, so `npx skills update sesh` picks up changes. To install it by hand instead, copy or symlink that file to `~/.claude/skills/sesh/SKILL.md` (or your agent's equivalent skills directory).


### How to use

### A multiplexer for sessions

A terminal multiplexer lets you create and manage multiple terminal sessions. Sesh is designed to make managing those sessions easier, whichever multiplexer you use:

| Multiplexer | Status |
| --- | --- |
| [tmux](https://github.com/tmux/tmux) | Supported (default) |
| [herdr](https://herdr.dev) (terminal UI) | Supported |
| [Herdr desktop app](https://herdr.dev) | Supported |
| [Rex](https://www.superlogical.com/rex) | Supported |

See [Multiplexers](#multiplexers) to choose one.

### Frecency for directories

Sesh ranks the directories you use by frecency, how often and how recently you used them, and lists them after your sessions. The ranking lives in a plain text file at `$XDG_DATA_HOME/sesh/frecency.txt` (default `~/.local/share/sesh/frecency.txt`), in the same format and with the same scoring as [zoxide](https://github.com/ajeetdsouza/zoxide)'s `db.txt`. No other tool is needed, and listing or connecting starts no extra process.

Sesh learns from the directories you connect to. Every `sesh connect` records a visit, so open directories through sesh instead of `cd`'ing into them: a directory you work in gets its own session, and coming back to it is one connect away. A new directory shows up in the list after the first time you connect to it, for example with `sesh connect ~/c/new-project`.

To rank the directories you `cd` into as well, keep [zoxide as the backend](#migrating-from-zoxide). Its shell hook keeps learning, and sesh lists what it ranks.

The rows keep the source label `zoxide` (in `-z`, `--json`, `sort_order`, icons and so on), so existing configs and scripts keep working.

#### Migrating from zoxide

The first time sesh needs the store and it doesn't exist yet, sesh imports zoxide's database and prints one line saying so. It reads zoxide's `db.txt` (zoxide 0.11 and later), or `db.zo` (0.10 and earlier), from `$_ZO_DATA_DIR` or zoxide's default data directory, so imported directories keep their exact ranks and scores. When neither file can be read, it imports the output of `zoxide query --list --score` instead, which keeps the order but not the exact scores.

To bring in what zoxide learned since, run the import again:

```sh
sesh frecency import zoxide
```

It is safe to repeat: a directory in both keeps the larger rank and the newer timestamp, so running it twice changes nothing and the visits sesh recorded are kept.

If you only used zoxide through sesh, you can remove `zoxide init` from your shell config. Otherwise its hook keeps recording visits in zoxide, not sesh.

To keep using zoxide as the backend instead, set any `[frecency]` command, for example:

```toml
[frecency]
list_command = "zoxide query --list --score"
```

The commands you leave out fall back to zoxide's. See [Custom Frecency Backend](#custom-frecency-backend-fasd-autojump-etc).

### Basic usage

Once your multiplexer is set up, `sesh list` will list all your sessions and zoxide results, and `sesh connect {session}` will connect to a session (automatically creating it if it doesn't exist yet). It is best used by integrating it into your shell and multiplexer. The examples below use tmux.

#### fzf

The easiest way to integrate sesh into your workflow is to use [fzf](https://github.com/junegunn/fzf). You can use it to select a session to connect to:

```sh
sesh connect $(sesh list | fzf)
```

#### tmux + fzf

In order to integrate with tmux, you can add a binding to your tmux config (`tmux.conf`). For example, the following will bind `ctrl-a T` to open a fzf prompt as a tmux popup (using `fzf-tmux`) and using different commands to list active sessions (`sesh list -t`), configured sessions (`sesh list -c`), zoxide directories (`sesh list -z`), and find directories (`fd...`).

```sh
bind-key "T" run-shell "sesh connect \"$(
  sesh list --icons | fzf-tmux -p 80%,70% \
    --no-sort --ansi --border-label ' sesh ' --prompt '⚡  ' \
    --header '  ^a all ^t tmux ^g configs ^x zoxide ^d kill ^f find' \
    --bind 'tab:down,btab:up' \
    --bind 'ctrl-a:change-prompt(⚡  )+reload(sesh list --icons)' \
    --bind 'ctrl-t:change-prompt(🪟  )+reload(sesh list -t --icons)' \
    --bind 'ctrl-g:change-prompt(⚙️  )+reload(sesh list -c --icons)' \
    --bind 'ctrl-x:change-prompt(📁  )+reload(sesh list -z --icons)' \
    --bind 'ctrl-f:change-prompt(🔎  )+reload(fd -H -d 2 -t d -E .Trash . ~)' \
    --bind 'ctrl-d:execute(sesh kill {2..})+change-prompt(⚡  )+reload(sesh list --icons)' \
    --preview-window 'right:55%' \
    --preview 'sesh preview {}'
)\""
```

> **macOS:** If the popup feels sluggish, try replacing `sesh list --icons | fzf-tmux -p 80%,70% \` with `sesh list --icons | fzf --tmux 80%,70% \` in the binding above. Using fzf's built-in tmux popup may help.

You can customize this however you want, see `man fzf` for more info on the different options.

To continuously refresh previews of active tmux sessions, add `--watch` to the preview command:

```sh
--preview 'sesh preview --watch {}'
```

Watch mode polls only active tmux sessions; directory and configured-session previews still render once. The default interval is 500 milliseconds and can be changed with `--interval 100ms`.


#### Custom list formatting

`--format` lets external pickers control how each `sesh list` row is rendered without changing the default output. The following placeholders are available:

| Placeholder | Value |
| --- | --- |
| `{name}` | The normal display name, including the source icon when `--icons` is set |
| `{session}` | The raw session name |
| `{source}` | Session source (`tmux`, `config`, `zoxide`, etc.) |
| `{path}` | Session path |
| `{active_window_name}` | The active tmux window name; empty for non-tmux sessions |
| `{active_window_name_prefix}` | The active window name followed by a space, or empty when there is none |

For example, used in combination with tmux plugin [tmux-nerd-font-window-name](https://github.com/joshmedeski/tmux-nerd-font-window-name)

```sh
sesh list --icons --format '{active_window_name_prefix}{name}'
```

```text
  neovim-config
  sesh
 dotfiles
```

To use the active-window icon *instead of* the running-session icon while keeping source icons for config/zoxide/etc., exclude only the `running` source icon:

```sh
sesh list --icons --icons-exclude running --format '{active_window_name_prefix}{name}'
```

Foreground colors can be scoped directly in the format using `{fg:COLOR}` and `{/fg}`. This keeps presentation in the format instead of tying a color to a particular placeholder:

```sh
sesh list --icons --icons-exclude running \
  --format '{fg:yellow}{active_window_name_prefix}{/fg}{name}'
```

Colors can be applied to any part of the row, for example:

```sh
sesh list --format '{fg:gray}{source}{/fg} {fg:bright-cyan}{active_window_name}{/fg} {name}'
```

Supported colors are `black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`, and their `bright-*` variants. `gray`/`grey` are aliases for `bright-black`. `--no-color` removes format color tokens as well as built-in source-icon coloring.

The active window names are fetched live in one tmux call and only when the format uses an active-window-name placeholder. A tmux lookup failure simply leaves the active-window-name placeholders empty. `--format` cannot be combined with `--json`.

`sesh list --json` reports what connecting will actually use: each session's resolved `Icon` (the same one the picker shows), its `Alias`, `AliasAutoConnect`, and `Tmuxp`, the matching `Wildcard` pattern, and `StartupCommand`, `PreviewCommand`, `WindowNames`, and `WindowConfigs` with `[[wildcard]]` and `[default_session]` fallbacks applied. tmux sessions include their live `TmuxWindows` (`Name`, `Index`, `Path`, `Active`) whether or not `[picker] show_windows` is set. Sessions under a `[[worktree]]` root include `Worktree` (`Repo`, `Number`, `Title`, `State`, `Name`, `RefType`), with `Title` and `State` read from the issue cache that `sesh worktree list` fills. `RefType` reports the forge reference kind (`"issue"` or `"pull_request"`), and `Name` carries the worktree directory name in the forge-specific form: e.g., a GitLab merge request worktree reports `Number: 101` with `Name: "mr-101"` and `RefType: "pull_request"`, while a directory named `101` reports `Name: "101"` and `RefType: "issue"`. It is `null` for every other session.

Arbitrary formatted rows are display output and are not parsed back by `sesh connect`. When using fzf, keep the raw session name in a hidden field and show only the formatted field:

```sh
selected="$(
  sesh list --icons --format $'{session}\t{active_window_name_prefix}{name}' |
    fzf --delimiter=$'\t' --with-nth=2
)"
sesh connect "${selected%%$'\t'*}"
```

#### tmux + [television](https://github.com/alexpasmantier/television)

If you prefer to use television instead of fzf, you can add a binding to your tmux config that opens the [sesh channel](https://alexpasmantier.github.io/television/community/channels-unix/#sesh) in a tmux popup.

```sh
bind-key "T" display-popup -E -w 80% -h 70% -d '#{pane_current_path}' -T 'Sesh' tv sesh
```

Use `Ctrl-s` to cycle through the sources, and `Ctrl-d` to kill the highlighted session.

### Window management

`sesh window` (alias `w`) lets you list, switch to, and create tmux windows within a session — similar to how `sesh list` and `sesh connect` work for sessions. It's a group of subcommands:

```sh
sesh window list      # list the windows of a session
sesh window connect   # select a window, creating it if it doesn't exist
```

#### List windows

```sh
sesh window list           # the session you're attached to
sesh window list -t work   # another session
sesh window list -j        # as json
```

#### Switch to an existing window by name

```sh
sesh window connect editor
```

If a window named `editor` exists in the target session, sesh selects it. If it doesn't, sesh creates it.

#### Create a new window at a directory

```sh
sesh window connect ~/projects/my-app
```

A directory argument names the window after its basename (`my-app`) and roots it there. Running it again selects the window the first run created rather than opening a duplicate.

#### Run a command in the window

```sh
sesh window connect claude -t 'second brain' -c 'claude "summarize my notes"'
```

On a **created** window the command becomes the window's process, so the window closes when it exits. On an **existing** window it's typed into whatever is already running there. Pass `--new` when every invocation should get its own fresh window instead of reusing the name.

#### Target a specific session

Use `--target` / `-t` to manage windows in a session other than the one you're attached to:

```sh
sesh window list -t work
sesh window connect ~/projects/my-app -t work
```

The target is resolved the same way `sesh connect` resolves a session — across tmux, zoxide, config, and custom sources — and started if it isn't running yet, without moving you out of the session you're in. Use `-b` / `--background` to create the window without being taken to it, and `-s` / `--switch` when triggering sesh from outside the terminal.

> [!NOTE]
> `sesh window <name>` and `sesh window -s <session>` were replaced by `sesh window connect <name>` and `sesh window list -t <session>`. `--session` still works as a deprecated alias for `--target`, and `-s` now means `--switch` on `sesh window connect`, consistent with `sesh connect`.

#### fzf integration

You can combine the two subcommands with fzf to interactively switch windows:

```sh
sesh window connect "$(sesh window list | fzf)"
```

Or as a tmux keybind:

```sh
bind-key "W" run-shell "sesh window connect \"$(sesh window list | fzf-tmux -p 60%,50% --prompt '🪟  ')\""
```


### Create a directory and connect

`sesh mkdir` (alias `md`) combines `mkdir` and `sesh connect` into a single step: it creates the directory if it doesn't already exist, then connects to it as a session — no need to `cd` into it first or wait for zoxide to pick it up.

```sh
sesh mkdir my-new-project
```

`<path>` accepts both **relative** paths (resolved against your current working directory) and **absolute** paths, as well as `~` for your home directory:

```sh
sesh mkdir my-new-project        # relative to the current directory
sesh mkdir ~/projects/my-app     # relative to your home directory
sesh mkdir /Users/josh/dev/api   # absolute path
```

Pass `-b` / `--background` to `sesh connect`, `sesh mkdir`, or `sesh clone` to create the session without moving the client; the session name is printed so scripts can chain off it:

```sh
sesh connect -b ~/c/api -c "npm run dev"
```

### Replace the current session

Pass `-k` / `--kill-current` to `sesh connect`, `sesh mkdir`, `sesh clone`, `sesh picker`, `sesh worktree connect`, or `sesh worktree picker` to kill the session you're in once you've switched to the new one. It's for sessions you're done with, like the `~/Code` session you opened just to make a new project:

```sh
sesh mkdir -k ~/Code/new-project
sesh worktree connect -k 134
```

The current session is only killed after the switch succeeds, and never when you connect to the session you're already in. Outside a session there is nothing to kill, so `--kill-current` just connects. It works on tmux and Rex and can't be combined with `--background`.

For a picker that replaces the current session, bind it next to your usual one:

```sh
bind-key "X" display-popup -E -w 40% -h 50% "sesh picker -i -k"
```

### Custom sources

A source is a shell command that lists session names, plus how to connect to one of them. Add your own with `[[source]]` blocks and they show up in `sesh list`, `sesh picker`, `sesh list --json` and every fzf or tmux binding built on them, and `sesh connect <name>` starts them.

```toml
[[source]]
name = "devbox"
list_command = "grep '^Host ' ~/.ssh/config | awk '{print $2}'"
startup_command = "ssh {}"

[icons.devbox]
icon = "󰒋"
color = "cyan"
```

| Field | Required | Meaning |
|---|---|---|
| `name` | yes | The source name, used in `--source`, `sort_order`, `default_sources`, `[icons.<name>]`, `{source}` and `sesh list --json`. It can't be `running`, `pane`, `config`, `zoxide`, `tmux` or `tmux-pane`. |
| `list_command` | yes | A shell command whose output lists the sessions. |
| `connect_command` | no | A shell command that creates the session. `{}` is replaced with the session name. sesh switches to the session afterwards: the one named on the command's last line of output, or `{}`. |
| `startup_command` | no | Used when `connect_command` is empty. sesh creates the session and runs this in it, like a `[[session]]` startup command. `{}` is the session name. |
| `preview_command` | no | A shell command whose output `sesh preview` and the picker show for the source's sessions. `{}` is the session name. A running session with the same name previews its pane instead. |
| `mux` | no | Only enable the source under this [multiplexer](#multiplexers): `tmux`, `herdr`, `herdr-app` or `rex`. Empty means all of them. |

`{}` is replaced shell-quoted, so a name with spaces or quotes stays one argument.

**Listing.** `list_command` runs through your `$SHELL`. Each non-empty line of its output is a session name. If the output is a JSON array of objects instead, each object is a row: `name` is required, `path` is optional (`~` is expanded) and other keys are ignored. A name listed twice keeps the first. A command that fails, isn't installed, or takes longer than 5 seconds lists nothing and logs a warning; it never fails `sesh list`.

**Connecting.** With `connect_command`, sesh runs it and then switches to the session, or stays put with `-b` / `--background`. The command must create a session and must not attach to it. If the last line it prints names a running session, sesh switches to that one, so a command can pick its own session name (see the Rex hosts recipe below). Otherwise the session must be named exactly `{}`; if neither exists afterwards, `sesh connect` fails. Without `connect_command`, sesh creates the session in the row's `path` (your home directory when there is none) and runs `startup_command` in it, on any multiplexer. If a session with that name is already running, sesh switches to it. A source session wins over a `[[session]]` block or a directory with the same name, and when two sources list the same name the first one in config order wins.

**Picking sources.** `--source <name>` on `sesh list` and `sesh picker` shows only that source, and can be repeated or combined with `-t`, `-c` and `-z`. Without a source flag, the list shows `running`, `config`, the built-in sources, every `[[source]]` in config order, then `zoxide`. Set `default_sources` to change that list; a source left out of it is still listed by `--source` and still found by `sesh connect`:

```toml
default_sources = ["running", "config", "devbox", "zoxide"]
```

Source rows sort where `sort_order` puts them, are hidden by `-d` / `--hide-duplicates` when a running session has the same name, and are kept in the [cache](#cache) with zoxide. Without an `[icons]` entry they get a shared default glyph.

`[[source]]` blocks are merged from imported files too, so a recipe can live in a file of its own: `import = ["~/.config/sesh/sources.toml"]`.

#### Tmuxinator

Sesh ships one source built in: your [tmuxinator](https://github.com/tmuxinator/tmuxinator) projects, listed when `tmuxinator` is on your `PATH` and sesh is driving tmux. There is nothing to configure:

```sh
sesh list                      # projects are listed with everything else
sesh list --source tmuxinator  # only tmuxinator projects
sesh picker --source tmuxinator
sesh connect dotfiles          # start the dotfiles project, or switch to it if it's running
```

It is the same as this `[[source]]`, and a `[[source]]` named `tmuxinator` replaces it:

```toml
[[source]]
name = "tmuxinator"
mux = "tmux"
list_command = "tmuxinator list -n | tail -n +2"
connect_command = "tmuxinator start --no-attach --name {} {}"
```

`-T` still works on `sesh list` and `sesh picker` as a hidden alias for `--source tmuxinator`. On `sesh connect` it is deprecated and does nothing, since projects are matched by name without it. The `tmuxinator` and `tmuxp` fields in `[default_session]` and `[[session]]` are deprecated too. Only `tmuxinator` in `[[session]]` ever did anything: it typed its value into the new session, the same as `startup_command`. Connect to the project by name instead.

#### Recipes

##### tmuxifier

tmuxifier switches to the session itself and has no way to skip attaching, so this works inside tmux only. Each layout's `initialize_session` name has to match the layout's file name, since that is the name sesh looks for after loading it.

```toml
[[source]]
name = "tmuxifier"
mux = "tmux"
list_command = "tmuxifier list-sessions"
connect_command = "tmuxifier load-session {}"
```

##### SSH hosts

One session per host in `~/.ssh/config`, which opens with an SSH connection and previews the host's settings from `ssh -G`. It lists every alias on a `Host` line, skips wildcard and negated patterns like `*.internal` and `!bastion`, and follows `Include` lines, nested ones too. It's one awk program, so it works whatever your `$SHELL` is:

```toml
[[source]]
name = "ssh"
list_command = '''cd ~/.ssh && awk '
  function scan(file,   line, f, n, i, k, cmd, inc) {
    while ((getline line < file) > 0) {
      n = split(line, f); k = tolower(f[1])
      if (k == "host") for (i = 2; i <= n; i++) { if (f[i] !~ /[*?!]/) print f[i] }
      else if (k == "include") for (i = 2; i <= n; i++) {
        cmd = "ls -dp " f[i] " 2>/dev/null"
        while ((cmd | getline inc) > 0) if (inc !~ /\/$/) scan(inc)
        close(cmd)
      }
    }
    close(file)
  }
  BEGIN { scan("config") }
' '''
startup_command = "ssh {}"
preview_command = "ssh -G {}"
```

##### Tailscale machines

One session per machine online in your tailnet, which opens with an SSH connection:

```toml
[[source]]
name = "tailscale"
list_command = "tailscale status --json | jq -r '(.Peer // {})[] | select(.Online) | .DNSName | split(\".\")[0]'"
startup_command = "ssh {}"
```

##### Rex hosts

One row per machine in `rex hosts`. Picking one starts a new session on that machine, like Rex's own New Session, and switches to it. Rex gives the session a random label, so picking a host twice opens a second session. The last line the command prints, `<label>@<host>`, is the session sesh switches to, and `all_hosts = true` lets sesh see it. The command runs under `sh`, so it works whatever your `$SHELL` is:

```toml
[rex]
all_hosts = true

[[source]]
name = "rex-hosts"
mux = "rex"
list_command = "rex hosts --json | jq -r '.hosts[].host.label'"
connect_command = '''env SESH_REX_HOST={} sh -c '
  id=$(rex -S "$SESH_REX_HOST" new) || exit 1
  label=$(rex -S "$SESH_REX_HOST" session inspect "$id" --json | jq -er .label) || exit 1
  printf "%s@%s\n" "$label" "$SESH_REX_HOST"
' '''
```

##### Kubernetes contexts

One session per kubeconfig context, which opens [k9s](https://k9scli.io) on it:

```toml
[[source]]
name = "k8s"
list_command = "kubectl config get-contexts -o name"
startup_command = "k9s --context {}"
```

##### A different tmuxinator project list

Replace the built-in with your own command, for example to read the project files directly:

```toml
[[source]]
name = "tmuxinator"
mux = "tmux"
list_command = "ls ~/.config/tmuxinator | sed 's/\\.yml$//'"
connect_command = "tmuxinator start --no-attach --name {} {}"
```

##### A project folder

One session per directory in `~/code`, listed before zoxide has learned them. Printing JSON gives each session its directory. Sessions start there, and the preview shows it:

```toml
[[source]]
name = "projects"
list_command = "find ~/code -mindepth 1 -maxdepth 1 -type d | jq -R '{name: (split(\"/\") | last), path: .}' | jq -s ."
startup_command = "nvim"
```

##### Neovim sessions

One session per file saved with `:mksession ~/.local/share/nvim/session/<name>.vim`, which reopens it:

```toml
[[source]]
name = "nvim"
list_command = "ls ~/.local/share/nvim/session | sed 's/\\.vim$//'"
startup_command = "nvim -S ~/.local/share/nvim/session/{}.vim"
```

##### An fzf binding per source

Reload the list with one source:

```sh
--bind 'ctrl-s:change-prompt(󰒋  )+reload(sesh list --source devbox --icons)'
```

Share a recipe by opening a pull request that adds it here.

## gum + tmux

If you prefer to use [charmbracelet's gum](https://github.com/charmbracelet/gum) then you can use the following command to connect to a session:

```sh
bind-key "K" display-popup -E -w 40% "sesh connect \"$(
 sesh list -i | gum filter --limit 1 --no-sort --fuzzy --placeholder 'Pick a sesh' --height 50 --prompt='⚡'
)\""
```

**Note:** There are less features available with gum compared to fzf, but I found its matching algorithm is faster and it has a more modern feel.

> [!WARNING]
> As of [gum v0.15.0](https://github.com/charmbracelet/gum/releases/tag/v0.15.0) you have to add the `--no-strip-ansi` in order to display the icons correctly.

See my video, [Top 4 Fuzzy CLIs](https://www.youtube.com/watch?v=T0O2qrOhauY) for more inspiration for tooling that can be integrated with sesh.

#### sesh picker

Sesh has a built-in picker that can be used as a tmux popup:

```sh
bind-key "K" display-popup -h 90% -w 50% -E "sesh picker -i"
```

## zsh keybind

If you use zsh, you can add the following keybind to your `.zshrc` to connect to a session:

```sh
function sesh-sessions() {
  {
    exec </dev/tty
    exec <&1
    local session
    session=$(sesh list -t -c | fzf --height 40% --reverse --border-label ' sesh ' --border --prompt '⚡  ')
    zle reset-prompt > /dev/null 2>&1 || true
    [[ -z "$session" ]] && return
    sesh connect $session
  }
}

zle     -N             sesh-sessions
bindkey -M emacs '\es' sesh-sessions
bindkey -M vicmd '\es' sesh-sessions
bindkey -M viins '\es' sesh-sessions
```

After adding this to your `.zshrc`, you can press `Alt-s` to open a fzf prompt to connect to a session.

## Recommended tmux Settings

I recommend you add these settings to your `tmux.conf` to have a better experience with this plugin.

```sh
bind-key x kill-pane # skip "kill-pane 1? (y/n)" prompt
set -g detach-on-destroy off  # don't exit from tmux when closing a session
```

## Bonus

### Last

The default `<prefix>+L` command will "Switch the attached client back to the last session." However, if you close a session while `detach-on-destroy off` is set, the last session will not be found. To fix this, I have a `sesh last` command that will always switch the client to the second to last session that has been attached.

Add the following to your `tmux.conf` to overwrite the default `last-session` command:

```sh
bind -N "last-session (via sesh) " L run-shell "sesh last"
```

### Run project scripts

`sesh scripts` finds the project scripts in the current session's directory and runs them there. It looks in these sources, in order:

1. the `scripts` table in `sesh.toml` of the `[[session]]` with the session's name (or, failing that, its directory as `path`), on top of the `scripts` of a `[[worktree]]` block whose repo or worktree directory holds the session, which a session script with the same name replaces
2. recipes in a `justfile` (run with `just`, skipping private recipes)
3. targets in a `Makefile` (run with `make`)
4. scripts in `package.json`, run with the package manager of the nearest lockfile in this folder or a parent (so a package in a monorepo uses the workspace's): `bun`, `pnpm`, `yarn` or `npm`, and `npm` when there's none

When two sources have a script with the same name, the first source in this order wins, so a script in the session's `scripts` table replaces a detected one.

Scripts on a `[[worktree]]` block follow the repo into every worktree, so they don't have to be repeated per session:

```toml
[[worktree]]
repo = "joshmedeski/sesh"
path = "~/c/sesh"
worktree_dir = "w"
scripts = { hud = "hud --no-pages --page sesh && exit" }
```

```sh
sesh scripts list            # script names, one per line
sesh scripts list --json     # name, source, command and description of each
sesh scripts picker          # pick one and run it
sesh scripts run build       # run one by name
sesh scripts run test -w -k  # run it in a new window, and keep it open
```

A script runs in a split pane beside the current one, or in a new window named after it with `--window` (`-w`). A multiplexer that can't split, like the Herdr desktop app, opens a window instead.

A split or window closes when its script succeeds and stays open when it fails, so you can read the error. `--keep` (`-k`) keeps it open either way. On herdr the script is typed into the new pane's shell, so it always stays open.

`--foreground` (`-f`) runs the script in the current terminal instead, in the session's directory, and waits for it to finish. It pauses on failure the same way, so a popup or a key binding that runs it doesn't vanish before you can read the error.

Set the defaults under `[scripts]`; `--split` (`-s`) and `--window` override `target`, and `--keep` turns keep on:

```toml
[scripts]
target = "window"  # "split" (default) or "window"
keep = true        # keep the split or window open after the script succeeds
```

In the picker, modifiers on <kbd>enter</kbd> flip those defaults for one run:

| Key | Runs in | Output |
|---|---|---|
| <kbd>enter</kbd> | the default | the default |
| <kbd>ctrl+enter</kbd> | the default | flipped |
| <kbd>shift+enter</kbd> | the other one (split ↔ window) | the default |
| <kbd>ctrl+shift+enter</kbd> | the other one | flipped |

These keys can be changed in [`[picker.keys]`](#picker-keys), and only reach the picker when the terminal reports them.

Extra arguments are passed to the script. Put `--` before any that start with `-`, so sesh doesn't read them as its own flags: `sesh scripts run dev -- --port 3000` runs `pnpm run dev -- --port 3000`.

Bind it in your `tmux.conf`:

```sh
bind -N "scripts (via sesh)" R display-popup -E -w 60% -h 60% "sesh scripts picker"
bind -N "build (via sesh)" b run-shell "sesh scripts run build"
bind -N "dev server (via sesh)" D run-shell "sesh scripts run dev --window --keep"
```

In a Rex popup, set `SESH_REX_BLOCK` to the block the popup was opened from, so `--split` splits that block instead of the popup.

### Enrich session names with the GitHub issue title

`sesh` can rename a session to include its branch's GitHub issue title, e.g.
`400-status` → `400-status — warm the status cache`. It parses the issue number
from the branch name and looks it up with the `gh` CLI (which must be installed
and authenticated).

Add an opt-in tmux hook so every new session is enriched in the background:

```tmux
set-hook -g session-created 'run-shell -b "sesh rename --enrich"'
```

The command is a no-op when the branch has no resolvable issue (the session
keeps its plain name), and it self-heals: switching to a branch without an issue
renames the session back to its base name. Reconnecting to the directory
reattaches to the enriched session rather than creating a duplicate.

### Open URLs from the pane

`sesh url` lists every link in the current tmux or Rex pane in a picker and opens the
ones you choose in the browser. Enter opens the highlighted URL; tab marks
several to open at once. Pass `--preview` to show a preview pane beside the
list (off by default). It shows GitHub issues and PRs (title,
state and body) and other pages as markdown. sesh extracts the main content of
the page itself; set `preview_command` or install
[defuddle](https://github.com/kepano/defuddle) to use that instead.
`sesh url <url>...` opens the given URLs straight away, with no pane or picker.

Besides `http(s)`, `ftp` and `file` URLs it picks up bare `www.` domains, IP
addresses, `git@` remotes, quoted `"org/repo"` strings, JS/TS `import` package
names, and `#1234`, which links to an issue in the `[[worktree]]` repo whose
`path` or worktrees hold the session or pane, or else the GitHub `origin` of the
pane's directory.

Bind it to a popup in your `tmux.conf`:

```sh
bind -N "open URLs from the pane (via sesh)" u display-popup -E -w 80% -h 80% "sesh url"
```

Typing a URL's number (`1`–`9`) on its own opens it after a short delay.
Keep typing within the delay and the digits filter the list instead, so `123`
finds `…/issues/123`. Set `number_jump = false` to turn this off, or
`number_jump_delay` to change the delay (default `150ms`).

`--history <lines>` also searches that much scrollback. Set defaults in
`sesh.toml`:

```toml
[url]
history = 2000
extra_filter = "grep -oE 'JIRA-[0-9]+' | sed 's#^#https://jira.example.com/browse/#'"
preview_command = "defuddle parse {url} --markdown"
number_jump = true
number_jump_delay = "300ms"
```

### Connect to root

While working in a nested session, you may way to connect to the root session of a git worktree or git repository. To do this, you can use the `--root` flag with the `sesh connect` command.

I recommend adding this to your `tmux.conf`:

```sh
bind -N "switch to root session (via sesh) " 9 run-shell "sesh connect --root $(pwd)"
```

### Filter by root

If you want to filter your search by the root of the active project, you can modify your piker by using the `sesh root` command:

```sh
bind-key "R" display-popup -E -w 40% "sesh connect \"$(
  sesh list -i -H | gum filter --value \"$(sesh root)\" --limit 1 --fuzzy --no-sort --placeholder 'Pick a sesh' --prompt='⚡'readme
)\""
```

I have this bound to `<prefix>+R` so I can use an alternative binding.

**Note:** This will only work if you are in a git worktree or git repository. For now, git worktrees expect a `.bare` folder.

## Configuration

You can configure sesh by creating a `sesh.toml` file in your `$XDG_CONFIG_HOME/sesh` or `$HOME/.config/sesh` directory.

```sh
mkdir -p ~/.config/sesh && touch ~/.config/sesh/sesh.toml
```

### Custom Config Path

You can specify a custom config file path using the `--config` (or `-C`) flag. This is useful for NixOS wrappers, maintaining separate work/private configurations, or testing.

```sh
sesh -C /path/to/custom/sesh.toml list
sesh --config /path/to/custom/sesh.toml connect my-session
```

The flag works with any subcommand. When specified, the file must exist or sesh will return an error. Without the flag, sesh uses the default config path.

### Multiplexers

Sesh supports these terminal multiplexers:

- **tmux** (default)
- **herdr** (the terminal UI)
- **herdr-app** (the Herdr desktop app)
- **rex** ([Rex](https://www.superlogical.com/rex))

By default sesh picks the multiplexer from its environment: inside a herdr terminal UI pane (`HERDR_ENV` is set) it drives herdr, inside a Herdr desktop app terminal (`HC_TERMINAL_ID` is set) it drives herdr-app, inside a Rex terminal that isn't running tmux (`REX_BLOCK` is set and `TMUX` is not) it drives rex, and everywhere else it drives tmux, so a single config works for all of them. To pin it, set `multiplexer` in your `sesh.toml`:

```toml
multiplexer = "herdr" # "auto" (default), "tmux", "herdr", "herdr-app", or "rex"
```

Each multiplexer has its own icon for running sessions; see [Source icons](#source-icons) to change them.

#### tmux-compatible multiplexers (psmux)

On the tmux backend you can configure sesh to use any tmux-compatible multiplexer like [psmux](https://github.com/psmux/psmux) by setting `tmux_command` in your `sesh.toml`:

```toml
tmux_command = "psmux"
```

This replaces the `tmux` binary in all commands sesh runs (session creation, switching, attaching, etc.). The configured multiplexer must support tmux's CLI interface.

#### Herdr (terminal UI)

Sesh can drive the [herdr](https://herdr.dev) terminal UI. A sesh session becomes a herdr workspace and a sesh window becomes a tab; listing, connecting, previews, startup commands, `sesh window`, `sesh rename`, and killing from the picker all work the same way. Sesh talks to herdr over its socket API, so it needs a running herdr server (herdr 0.8.2 or newer).

Notes when running on herdr:

- Herdr workspace labels don't have to be unique. Sesh connects to the first workspace whose label matches, and accepts a workspace ID (for example `wJ`) anywhere it accepts a session name.
- `sesh list --panes` and pane targets (`window/pane`) are tmux-only, as is tmuxinator.
- Attaching from outside herdr focuses the workspace and then launches the `herdr` client (`HERDR_BIN_PATH` if set, otherwise `herdr` on your `PATH`).
- Killing the workspace the picker was opened from also closes the picker, because herdr closes a popup along with the tab it was opened from.

#### Herdr desktop app

Sesh can also drive the Herdr desktop app (`herdr-app`). A sesh session becomes a space and a sesh window becomes a tab; listing, connecting, previews, startup commands, `sesh window`, and `sesh rename` work the same way. Sesh uses the app's CLIs rather than a socket: `herdr-app ls` and `herdr-app do` for spaces and tabs, and herdr-core's `hc send` and `hc read` for typing into and previewing terminals. Both need to be on your `PATH`, and the app window must be open.

Notes when running on the desktop app:

- Space names don't have to be unique. Sesh connects to the first space whose name matches, and accepts a space ID anywhere it accepts a session name.
- `sesh list --panes` and pane targets (`window/pane`) are tmux-only, as is tmuxinator.
- Connecting from outside the app selects the space and raises the window; there is no terminal to attach.
- To open `sesh picker` as a popup, run it in a terminal started with `hc run --bg` and show that terminal in an overlay from a mod (`openOverlay({ layout: { type: "block", content: { terminal } } })`); the overlay closes when the picker exits.

#### Rex

Sesh can drive [Rex](https://www.superlogical.com/rex). A sesh session becomes a Rex session; listing, connecting, previews, startup commands, `sesh last`, `sesh rename`, and killing from the picker all work the same way. Sesh uses the `rex` CLI, which needs to be on your `PATH`.

> [!IMPORTANT]
> Turn on **Remote Control** in Rex (Settings → General) before using sesh with Rex. Sesh switches sessions by asking the Rex app to show them, and the app refuses unless Remote Control is on. Without it, sesh still creates the session but stays where you are, and fails with:
>
> ```
> Error: Rex.app is not accepting actions. Turn on Remote Control in its Settings under General.
> ```
>
> From a picker popup this error disappears with the popup, so it looks like Rex jumped back to the session you started in.

Notes when running on Rex:

- `sesh list --panes`, pane targets (`window/pane`), `sesh window`, `[[window]]` configs, and tmuxinator are tmux-only.
- `sesh last` goes back to the session the Rex app showed before the current one.

##### Sessions on other machines

Sesh can list and connect to sessions on every machine in `rex hosts`, not just this one. It's off by default:

```toml
[rex]
all_hosts = true
```

Remote sessions show up as `<session>@<host>` (for example `api@Mini`). They're sorted alongside your local sessions by when the Rex app last showed them, so `sesh last` can jump between machines. Connecting asks your Rex app to show the remote session, so the app has to be connected to that host too. A host that can't be reached within 2 seconds is left out of the list.

> [!NOTE]
> Every remote machine needs sesh set up too, because the [Rex plugin](#rex-plugin) runs the host's own sesh while a session on that machine is in front. On each host, install an up-to-date sesh somewhere on your login shell's `PATH`. To jump from there to your other machines, also set `all_hosts = true` in its `sesh.toml` and add those machines to its `rex hosts`. This needs Rex Server 1.0.2 or later on the machine you're sitting at. The plugin itself only has to be installed there, but running `sesh rex install` on a host too keeps that host's cache fresh and makes the actions work from Rex for iOS.

##### Rex plugin

Sesh ships a Rex plugin whose pickers open the sesh TUI in a terminal popup, or, experimentally, in Rex's own command palette. It also jumps back with `sesh last`, and more, and keeps the cache fresh. Install it with:

```sh
sesh rex install
```

It writes a small loader, `sesh.lua`, next to Rex's `init.lua` and adds this `setup` call, with the suggested keys, to the end of `init.lua`:

```lua
require("sesh").setup({
  keys = {
    picker = "cmd+k",
    worktree_picker = "cmd+shift+k",
    url = "cmd+o",
    last = "cmd+l",
    root = "cmd+9",
    scripts = "cmd+r",
  },
})
```

It shows the changes and asks first (`--yes` skips the question), follows symlinks, and backs up a changed `init.lua` to `init.lua.bak`. Then it runs `rex config check`, puts the old files back if the check fails, and runs `rex config reload`. `init.lua` is `$REX_CONFIG`, else `$XDG_CONFIG_HOME/rex/init.lua`, else `~/.config/rex/init.lua`. `sesh rex uninstall` removes the `setup` call and the loader.

On every config load the loader runs `sesh rex lua`, which prints the plugin built into your sesh binary, so the plugin always matches the installed sesh. After upgrading sesh, run `rex config reload`. Running `sesh rex install` again refreshes the loader and leaves an existing `require("sesh")` call, and any options you put in it, alone.

| Action | `keys` name | What it does |
| --- | --- | --- |
| `sesh_picker` | `picker` | Picks a session from `sesh list` and connects to it. In `"ui"` mode, typing a path that isn't listed connects to it, relative to the focused pane. |
| `sesh_worktree_picker` | `worktree_picker` | Picks a worktree of the focused pane's repository and runs `sesh worktree connect`. |
| `sesh_url` | `url` | Picks a link in the focused pane and opens it. A pane with no links shows a toast instead. |
| `sesh_last` | `last` | Runs `sesh last`. |
| `sesh_root` | `root` | Connects to the session for the focused pane's git root. |
| `sesh_scripts` | `scripts` | Picks one of the current session's scripts and runs it with `sesh scripts run`. A session with no scripts shows a toast instead. |
| `sesh_kill` | `kill` | Lists the running sessions in the command palette and kills the one you pick. The list stays open so you can kill another. |

The plugin binds only the keys listed in `keys`, so change or delete any of them. `cmd+k` replaces Rex's own Change Session. The action names are stable, so you can also bind them anywhere in `init.lua` with `rex.bind` or run them with `rex do sesh_picker`.

`sesh_picker` takes an optional `source`, passed to `sesh list --source`, so a key can open the picker on one source:

```lua
rex.bind("cmd+e", "sesh_picker", { source = "running" })
rex.bind("cmd+shift+r", "sesh_picker", { source = "zoxide" })
```

`keys.scripts_run` binds a key straight to a project script, running `sesh scripts run` in the current session with no picker. Give it the script name, or a list of the name and flags. Each entry gets a `sesh_scripts_run_<name>_<flags>` action, such as `sesh_scripts_run_build_split`:

```lua
require("sesh").setup({
  keys = {
    scripts_run = {
      ["cmd+b"] = "build",
      ["cmd+shift+b"] = { "build", "--split" },
      ["cmd+d"] = { "dev", "--window", "--keep" },
      ["cmd+h"] = { "hud", popup = { 0.1, 0.1, 0.8, 0.8 } },
    },
  },
})
```

Without `--split`, `--window` or `--keep`, where the script runs and whether it stays open comes from [`[scripts]`](#run-project-scripts) in `sesh.toml`.

`popup` runs the script in a Rex popup instead, with `sesh scripts run --foreground`. Its value is the popup's `bounds`, `{ x, y, width, height }` as fractions of the window, so `{ 0.1, 0.1, 0.8, 0.8 }` is centered and fills 80% of it. The popup closes when the script exits, and a session without that script shows a toast instead of opening one.

Each picker opens in one of two modes. `"terminal"`, the default, opens the sesh TUI (`sesh picker`, `sesh worktree picker`, `sesh url`, `sesh scripts picker`) in a popup placed by `bounds`, with previews and the TUI's keys. `"ui"` is experimental and uses Rex's command palette. The top-level `mode` sets every picker, and a picker's own `mode` overrides it:

```lua
require("sesh").setup({
  mode = "ui",
  worktree_picker = { mode = "terminal" },
  scripts = { mode = "terminal", bounds = { 0.2, 0.3, 0.6, 0.4 }, args = { "--window" } },
})
```

`"ui"` mode lacks some of the TUI's features. The palette has a fixed width you can't change, so long rows such as worktree titles get cut off and `bounds` does nothing. Typing an alias doesn't connect on its own the way [`alias_auto_connect`](#session-aliases) does. There are no previews, and <kbd>ctrl+x</kbd> is the only one of the TUI's keys it has. Any other mode name is an error when the config loads.

<kbd>ctrl+x</kbd> in the `"ui"` session picker switches it to a list of running sessions, where <kbd>enter</kbd> kills the highlighted one without asking again. Press <kbd>ctrl+x</kbd> again to go back, or <kbd>esc</kbd> to close it. Rex doesn't tell plugins which row is highlighted, so it can't kill straight from the first list. The key only works while the palette is open and needs Rex for Mac 1.0.1 or later. Change it with `picker = { kill_key = "ctrl+d" }`, or set it to `false` to turn it off.

`args` adds flags to the command each mode runs, and replaces that mode's defaults:

| Picker | `"ui"` runs | `"terminal"` runs | `bounds` default |
| --- | --- | --- | --- |
| `picker` | `sesh list --json` (default `--hide-attached --hide-duplicates`) | `sesh picker` (default `--hide-attached --hide-duplicates --preview`) | `{ 0.05, 0.05, 0.9, 0.9 }` |
| `worktree_picker` | `sesh worktree list --json` | `sesh worktree picker` | `{ 0, 0, 1, 1 }` |
| `url` | `sesh url --list` | `sesh url`, and its `--list` check | `{ 0.25, 0.1, 0.5, 0.8 }` |
| `scripts` | `sesh scripts run` | `sesh scripts picker` | `{ 0.2, 0.3, 0.6, 0.4 }` |

`bounds` places the popup as `{ x, y, width, height }` fractions of the window. `{ "--history", "2000" }` in `url.args` searches scrollback in both modes, and `{ "--window" }` in `scripts.args` runs the script in a new window in both.

- `cache`, on by default, keeps a `rex do` script running that calls `sesh cache refresh` whenever a session is created, closed, renamed or switched to (see [Caching multiplexer sessions](#caching-multiplexer-sessions)). Set it to `false` to skip it.
- `bin` is the path to sesh. By default the loader uses `$SESH_BIN`, then the first `sesh` in `/opt/homebrew/bin`, `/usr/local/bin`, `~/go/bin`, `~/.local/bin`, the Nix profiles, and the mise shims. Rex doesn't run commands with your shell's `PATH`.

The loader also lives at `rex/lua/sesh/init.lua` in this repository, so a Rex plugin manager can load it instead of `sesh rex install`. For [Amber](https://github.com/rawnly/amber), use `{ "joshmedeski/sesh", main = "sesh", opts = { ... } }`. The sesh binary still has to be installed.

Switching sessions needs **Remote Control** turned on (see above).

### Custom Frecency Backend (fasd, autojump, etc.)

Sesh ranks directories with its [built-in frecency store](#frecency-for-directories), but you can point it at an external tool such as [zoxide](https://github.com/ajeetdsouza/zoxide), [fasd](https://github.com/clvv/fasd), [fasder](https://github.com/khwang0/fasder), [autojump](https://github.com/wting/autojump), or [memy](https://github.com/xvello/memy) by overriding the commands in a `[frecency]` table. This is useful for tools that track files _and_ directories, unlike zoxide which tracks directories only.

```toml
[frecency]
list_command  = "fasd -d -l -R"  # list all tracked entries
query_command = "fasd -d {}"     # resolve one input to a path
add_command   = "fasd -A {}"     # record a path after connecting
remove_command = "fasd -D {}"    # remove a path (picker ctrl+x)
```

- The `{}` placeholder is replaced with the query string (`query_command`) or the path (`add_command`, `remove_command`), the same substitution used by `preview_command`.
- `list_command` output is parsed one path per line, most-frecent first. A leading numeric score is detected automatically when present (as with zoxide's `--score`); otherwise the score is `0`.
- Any command runs as a single binary (no shell), so pipes/redirects aren't supported.
- Setting any command switches from the built-in store to the external backend. Any field you omit falls back to its zoxide default (`zoxide query --list --score`, `zoxide query {}`, `zoxide add {}`, `zoxide remove {}`). An absent or empty `[frecency]` table uses the built-in store.
- The source label in `sesh list` output stays `zoxide`, so existing integrations that read the `--json` output keep working.

### Schema (Editor Autocomplete)

Sesh provides a [JSON Schema](https://json-schema.org/) for `sesh.toml` that enables autocomplete, validation, and documentation in your editor. This works with any editor that supports the [taplo](https://taplo.tamasfe.dev/) TOML language server.

#### Quick Setup

Add this line to the top of your `sesh.toml`:

```toml
#:schema https://github.com/joshmedeski/sesh/raw/main/sesh.schema.json
```

That's it! Taplo will read the directive and apply the schema automatically.

#### Neovim

Make sure you have taplo installed:

```sh
brew install taplo
```

If you're using [nvim-lspconfig](https://github.com/neovim/nvim-lspconfig), taplo should work out of the box with the `#:schema` directive above. Alternatively, you can configure the schema association directly:

```lua
require("lspconfig").taplo.setup({
  settings = {
    taplo = {
      schema = {
        associations = {
          [".*sesh\\.toml$"] = "https://github.com/joshmedeski/sesh/raw/main/sesh.schema.json",
        },
      },
    },
  },
})
```

### Blacklist

You may want to blacklist certain tmux sessions from showing up in the results. For example, you may want to exclude your `scratch` directory from the results.

```sh
blacklist = ["scratch"]
```

To surface blacklisted sessions for management, pass `-b` (or `--blacklisted`) to `sesh list`. It composes with source flags, so `sesh list -b -t` lists blacklisted running sessions only.

### Directory Length

Control how many directory components are used for session names. Default is 1 (only the directory basename).

```toml
dir_length = 2  # Uses last 2 directories: "projects/sesh" instead of just "sesh"
```

> [!NOTE]
> Works great with [tmux-floax](https://github.com/omerxx/tmux-floax)

### Jujutsu (jj) Repositories

Sesh names sessions in [Jujutsu](https://github.com/jj-vcs/jj) repositories the same way it names git repositories: opening a subdirectory resolves to the repo root, and `jj workspace add` workspaces are named under their parent repo. Colocated repos (with both `.jj` and `.git`) use the git strategies. `git_namer_use_worktree_root` and `git_dir_length` also apply to jj, treating workspaces like worktrees.

`sesh clone` uses git by default. Set `vcs = "jj"` to clone with `jj git clone` instead, or pick per command with `--vcs`. Flags after `--` go to the clone command:

```toml
vcs = "jj"
```

```sh
sesh clone https://github.com/joshmedeski/sesh               # uses the vcs config
sesh clone --vcs git https://github.com/joshmedeski/sesh     # force git
sesh clone --vcs jj https://github.com/joshmedeski/sesh -- --no-colocate
```

### Session Name Substitution

Some directories produce long, repetitive session names -- everything under
`~/c/dotfiles/.config` shows up with that whole prefix. `name_substitution`
rules rewrite the path a name is derived from so you can shorten or relabel it.

```toml
[[name_substitution]]
find = "~/c/dotfiles/.config/"
replace = ""
```

With that rule, connecting to `~/c/dotfiles/.config/nvim` creates a session
named `nvim` instead of the full path. Rules are matched against the
home-collapsed path (a leading `~`) for every path-derived source -- zoxide,
directories, and wildcards. Existing tmux sessions keep their names, and if no
rule matches, naming falls back to the usual git and directory strategies, so
adding rules never changes how anything else is named.

Rules apply in order, each one seeing the result of the previous, so they can
compose. `find` is matched literally by default; set `regex = true` to treat it
as a [Go regular expression](https://pkg.go.dev/regexp/syntax), which lets
`replace` reference capture groups with `$1`, `$2`, and so on:

```toml
[[name_substitution]]
find = ".*/workspace/[0-9]+_(.*)"
replace = "ws-$1"
regex = true
```

> [!NOTE]
> Session names can't contain `:`, and spaces are turned into `_`, so those
> characters in `replace` are normalized in the final name. `.` is kept, except
> on tmux older than 3.7, where it is also turned into `_`.

### Sorting

If you'd like to change the order of the sessions shown, you can configure `sort_order` in your `sesh.toml` file

```toml
sort_order = [
    "tmuxinator", # show first
    "config",
    "running",
    "zoxide", # show last
]
```

The default order is `running`, `config`, the [custom sources](#custom-sources) (tmuxinator first), and then `zoxide`. `sort_order` only orders the sources that are listed; to change which ones are listed, use [`default_sources`](#custom-sources).

`running` is every session that exists right now in the [multiplexer](#multiplexers) sesh is driving, whether that is tmux, herdr, herdr-app, or rex. It replaces the `tmux` source name, which still works in `sort_order`, `--icons-exclude`, and as `--tmux` (now `--running`, `-t`) but is deprecated. Likewise, the panes from `--panes` are the `pane` source, and `tmux-pane` is a deprecated alias for it. `sesh list --json` and the `{source}` format placeholder still report the old names (`tmux` and `tmux-pane`) so existing integrations keep working.

You can omit session types if you only care about the order of specific ones.

```toml
sort_order = [
  "config", # resulting order: config, running, tmuxinator, zoxide
]
```

#### Merging sources into one score-ordered group

By default every source is its own block, so a config session you open daily
still sits below zoxide paths you haven't touched in weeks. Nest sources in
`sort_order` to merge them into a single block ordered by zoxide score, highest
first:

```toml
sort_order = [
  "running",             # live sessions stay pinned on top
  ["config", "zoxide"],  # merged, ordered by zoxide score
]
```

Sessions from a source that carries no score of its own — a `[[session]]` block,
for instance — borrow the score zoxide has for their path, so they sort by how
often that directory is actually visited. A path zoxide has never seen scores 0
and trails the group.

Groups still appear in the order they're listed, and a flat `sort_order` behaves
exactly as it always has: merging is opt-in.

#### Group separator

Once sources are interleaved, the boundary between live tmux sessions and
everywhere else stops being obvious from position alone. `group_separator` draws
a gray rule between the `sort_order` groups in the picker:

```toml
[picker]
group_separator = true
```

The rule is never selectable and the cursor steps straight over it. It is
suppressed while you're filtering, where results are reordered by match quality
and the groups no longer line up with contiguous ranges.

### Cache

> [!WARNING]
> This feature is experimental and may not work as expected.

Sesh can cache session lists to speed up repeated calls. Caching is opt-in and disabled by default. When enabled, sesh stores the results of the slow sources, the [custom sources](#custom-sources) and an external [frecency backend](#custom-frecency-backend-fasd-autojump-etc), at `$XDG_CACHE_HOME/sesh/sessions.v2.gob` (default `~/.cache/sesh/sessions.v2.gob`) and uses a stale-while-revalidate strategy with a 5-second TTL. The built-in frecency store is one file read, as fast as the cache, so it is always listed live:

- **Cold start**: no cache exists, fetches the slow sources and writes the cache
- **Fresh hit** (within 5s): uses the cached results
- **Stale hit** (after 5s): uses the cached results and refreshes the cache in the background

The cache is also refreshed automatically after `sesh connect` and `sesh mkdir`.

```toml
cache = true
```

By default, tmux sessions are never cached. Listing them is a single call over a local socket and takes milliseconds, so every list shows the live sessions, and the cache cannot hold an out-of-date or empty tmux session list. Sessions from `[[session]]` blocks and the panes of `--panes` are listed live too. Source order, the blacklist, `--hide-attached`, `--hide-duplicates` and formatting work as they do without the cache.

Other changes to zoxide or a custom source, including the zoxide entry a connect from `sesh picker` adds, show up after the next stale-hit refresh. Run `sesh cache refresh` to refetch them and rewrite the cache right away; it does nothing when the cache is disabled. tmux hooks on `session-created` and `session-closed` are not needed.

To skip the cache for a single run, pass `--no-cache` to `sesh list` or `sesh picker`. It fetches the slow sources live and writes them back to the cache, so the next cached launch is current too. It does nothing when the cache is disabled.

```sh
sesh list --no-cache
sesh picker --no-cache
```

A kill binding in an fzf picker (like `ctrl-d` in the example above) needs no `sesh cache refresh`: the next `sesh list` reads the tmux sessions live.

#### Caching multiplexer sessions

Set `cache_multiplexer = true` to cache the multiplexer's sessions too (tmux or rex, whichever sesh is driving), so a list or picker open doesn't ask the multiplexer at all. It only has an effect when `cache = true`, and it is off by default.

```toml
cache = true
cache_multiplexer = true
```

The cache then lives in its own file per multiplexer, `sessions.v2.tmux.gob` or `sessions.v2.rex.gob`, next to `sessions.v2.gob`. The sessions keep the order a live list gives them: last attached first, with the current session marked attached for `--hide-attached`. `--no-cache` still lists them live and writes them back. Killing a session from `sesh picker` refreshes the cache; window names (`show_windows`) are still read live.

Keep the cache fresh by running `sesh cache refresh` whenever a session is created, closed, renamed or switched to. It re-reads the sessions and rewrites the cache, and concurrent runs are serialized, so a burst of events ends with the latest state on disk. Without hooks, the cache still catches up on the next stale-hit refresh.

tmux, in `tmux.conf`:

```tmux
set-hook -g session-created 'run-shell -b "sesh cache refresh"'
set-hook -g session-closed 'run-shell -b "sesh cache refresh"'
set-hook -g session-renamed 'run-shell -b "sesh cache refresh"'
set-hook -g client-session-changed 'run-shell -b "sesh cache refresh"'
```

rex: the [Rex plugin](#rex-plugin) runs these refreshes for you.

### Picker TUI

The Picker TUI can be configured with some options that help you customize it's behaviour, this picker is a useful replacement to external fuzzy pickers. The table was called `[tui]` before. That name is deprecated and may be removed in a future release, but it still works when there's no `[picker]`.

```toml
[picker]
prompt = "> "
pointer = "> "
placeholder = "Filter sessions... "
show_icons = false
show_windows = false
group_separator = false
show_worktree_titles = false
window_name_format = "#{window_name}"
alias_auto_connect_delay = "150ms"
alias_filter_prefix = "/"
preview = false
preview_width = 60
preview_min_width = 100
preview_border = "line"
```

`pointer` changes the marker before the highlighted row. It is padded on the
right to the two-cell row gutter, so a one-cell marker keeps the names aligned;
a marker wider than two cells falls back to `> ` instead of being truncated.

With `show_windows = true`, each row also lists the names of the windows inside that session, dimmed after the session name. Window names that don't fit are summarized as `+N`:

```
>  sesh editor server logs
   dotfiles nvim shell
   my-project code server db +2
   scratch
```

Window names are display-only: selecting a row still returns just the session name, and typing a window name does not match its session. The names for live tmux sessions are fetched in a single tmux call, so the option costs the same regardless of how many sessions you have.

`window_name_format` accepts any tmux format. tmux interprets conditionals, fallback variables, and `#()` commands. For example, this format uses the pane title when it exists and uses the window name otherwise:

```toml
window_name_format = "#{?#{pane_title},#{pane_title},#{window_name}}"
```

`alias_auto_connect_delay` and `alias_filter_prefix` tune aliases — see [Session Aliases](#session-aliases).

#### Picker keys

`[picker.keys]` rebinds the keys of every sesh picker. Each action takes a list of keys that replaces its defaults, and an empty list unbinds it. A key you bind to one action is taken from whichever action had it by default.

```toml
[picker.keys]
accept = ["enter"]
cancel = ["esc", "ctrl+c"]
up = ["up", "ctrl+k", "ctrl+p"]
down = ["down", "ctrl+j", "ctrl+n"]
half_page_up = ["ctrl+u"]
half_page_down = ["ctrl+d"]
mark = ["tab"]                      # mark several rows, where the picker allows it
kill = ["ctrl+x"]
preview = ["ctrl+o"]
keep = ["ctrl+enter"]               # sesh scripts picker only
swap = ["shift+enter"]              # sesh scripts picker only
swap_keep = ["ctrl+shift+enter"]    # sesh scripts picker only
```

Keys with a modifier on `enter`, such as `shift+enter`, only reach the picker when the terminal reports them. Rex and kitty do; tmux needs `set -s extended-keys on`.

#### Custom icons

With `show_icons = true`, each row gets a glyph for where the session came from — tmux, config, zoxide, tmuxinator, or a custom source. That says where it was found, not what it is, so `[[session]]` and `[[wildcard]]` blocks can name their own icon instead. It can be any string: a nerd font glyph or an emoji.

```toml
[[session]]
name = "sesh"
path = "~/c/sesh"
icon = ""

[[session]]
name = "notes"
path = "~/second-brain"
icon = "📓"

[[wildcard]]
pattern = "~/c/work/*"
icon = "🏠"
```

```
>  sesh
  📓 notes
  🏠 work-api
   dotfiles
```

The most specific match wins: an exact `[[session]]` name, then its `path` — so the same directory listed by zoxide under a derived name still gets the icon — then a `[[wildcard]]` pattern. If several patterns match, the first in config order wins, as it does for `startup_command`. Anything with no icon of its own keeps its source glyph, and `icon = ""` counts as unset.

Custom icons render unstyled: emoji bring their own color, and nerd font glyphs take the default foreground. The icon column is padded to the widest icon you configured, so a double-width emoji on one row doesn't push its name out of line with the rest.

If one icon still sits a column off, add a trailing space to it:

```toml
[[session]]
name = "update"
path = "~/c/update"
icon = "⬆️ "   # note the trailing space
```

Terminals disagree about how wide an emoji is, and nothing in a TUI can ask which way yours went. Emoji written with a variation selector — `⬆️` is `U+2B06` plus `U+FE0F`, as are `🖼️` and `🖥️` — measure as two cells but are drawn in one by WezTerm and others, which leaves that row short. A trailing space is counted into the row but not into the column width, so it fixes the one icon without shifting anything else.

This is picker-only. `sesh list --icons` keeps the source glyphs, because the scripts and external pickers that parse its output trim a known-width glyph — see [#246](https://github.com/joshmedeski/sesh/issues/246). Custom icons are also suppressed entirely with `show_icons = false`.

#### Source icons

The source glyphs themselves can be changed under `[icons]`, keyed by source. Each takes an `icon`, a `color`, or both; whatever you leave out keeps its built-in value.

| Key | Used for | Default icon | Default color |
|---|---|---|---|
| `tmux` | Running sessions on tmux | `` | `blue` |
| `herdr` | Running sessions on the herdr terminal UI | `󰳆` | `blue` |
| `herdr-app` | Running sessions on the Herdr desktop app | `󰳆` | `blue` |
| `rex` | Running sessions on Rex, including other `rex hosts` | `󰘳` | `magenta` |
| `config` | `[[session]]` entries | `` | `bright-black` |
| `zoxide` | zoxide directories | `` | `cyan` |
| `tmuxinator` | tmuxinator projects | `` | `yellow` |
| `pane` | `sesh list --panes` entries | `` | `green` |
| `<name>` | rows of a [`[[source]]`](#custom-sources) with that name | `` | `white` |

Running sessions take the icon of the [multiplexer](#multiplexers) sesh is driving, so on Rex you change `rex`, not `tmux`. Set each one you use if you switch between them:

```toml
[icons]
tmux = { icon = "", color = "magenta" }
herdr = { icon = "🐑" }
herdr-app = { icon = "🐑", color = "green" }
rex = { icon = "🦖", color = "bright-magenta" }
zoxide = { icon = "📁" }
config = { color = "bright-yellow" }
```

`color` is one of `black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`, or a `bright-*` variant, so your terminal theme decides the exact shade. An unknown source or color is an error when the config loads.

Unlike per-session icons, source icons apply to `sesh list --icons` as well as the picker, and `sesh connect` strips them back off. Scripts that split on the first space (fzf's `{2..}`) keep working as long as the icon has no spaces in it. A `[[session]]`, `[[wildcard]]`, or `[[worktree]]` icon still wins over the source icon in the picker.

#### Starting with a filter

`--query` (`-q`) opens the picker with its filter already typed out, which is handy for tmux keybinds that scope the list to one slice of your sessions:

```sh
bind-key "P" display-popup -h 90% -w 50% -E "sesh picker -q work/"
```

The query goes in exactly as if you'd typed it, so the list is narrowed the moment sessions load, and backspacing widens it again. Sigils work too — `-q '#'` opens straight into [number jumping](#jumping-by-number) and `-q /` into [alias mode](#session-aliases).

A query that matches a single session doesn't connect on its own; the picker opens with that row highlighted and waits for <kbd>enter</kbd>. Neither does a query that spells out an alias with `alias_auto_connect` on — auto-connect stays a reward for actually typing it, so a scripted `--query` never connects somewhere you didn't look.

This is per-invocation only, with no `[picker]` equivalent: a default query would silently hide sessions on every launch.

#### Jumping by number

Typing `#` as the first character numbers the rows and turns the next digit into a jump — the fastest way to reach one of your first few sessions without reading their names:

```
filter: #

> 1 sesh
  2 dotfiles
  3 my-project
```

Pressing <kbd>3</kbd> connects to `my-project` immediately. Only `1`–`9` jump, and only the first nine rows are numbered.

The numbers follow the visible list, so anything typed after the sigil narrows it first and renumbers what's left — `#a` then <kbd>2</kbd> jumps to the second match for `a`. A digit with no row at that position does nothing rather than filtering.

Only a leading `#` counts, so `feat#123` filters normally. If you configure `alias_filter_prefix = "#"`, alias mode wins and this mode is unreachable.

#### Removing a row

<kbd>ctrl+x</kbd> gets rid of the highlighted row, and what that means depends on where the row came from: a live tmux session is killed, a zoxide entry is pruned from the frecency backend. Either way it happens behind a confirmation.

A directory you deleted or renamed keeps showing up in the picker until zoxide is told about it, so <kbd>ctrl+x</kbd> on a zoxide row prunes it where you noticed it:

```
╭────────────────────────────────────────────────────────╮
│                                                        │
│    Do you want to remove this directory from zoxide?   │
│                                                        │
│                    ~/c/some-old-project                │
│                                                        │
│                      Yes      No                       │
│                                                        │
╰────────────────────────────────────────────────────────╯
```

On a tmux row it runs `tmux kill-session` instead, which is the built-in launcher's equivalent of the <kbd>ctrl+d</kbd> binding in the [fzf setup](#fzf):

```
╭────────────────────────────────────────────────────────╮
│                                                        │
│          Do you want to kill this tmux session?        │
│                                                        │
│                       my-project                       │
│                                                        │
│                      Yes      No                       │
│                                                        │
╰────────────────────────────────────────────────────────╯
```

<kbd>y</kbd> or <kbd>enter</kbd> confirms, <kbd>n</kbd>, <kbd>q</kbd>, or <kbd>esc</kbd> cancels, and <kbd>←</kbd>/<kbd>→</kbd> or <kbd>tab</kbd> move between the buttons. Nothing typed while the dialog is open reaches the filter, so the list is exactly as you left it either way.

Only tmux and zoxide rows can be removed — a `[[session]]` block or a custom source row such as a tmuxinator project describes a session that might exist, and getting rid of either means editing a file, so <kbd>ctrl+x</kbd> says so and does nothing. The row disappears only once the command actually succeeded; a backend that refuses it reports the error and leaves the row in place.

Killing the session you are attached to is allowed: tmux moves your client to another session, or exits if that was the last one. The picker goes with it, since it was running there.

The zoxide removal deletes the directory from the built-in frecency store, or runs the `remove_command` you set — see [Custom Frecency Backend](#custom-frecency-backend-fasd-autojump-etc). With `cache = true`, removing a zoxide entry also rewrites the cache so the next launch doesn't list what just went away. Killing a tmux session needs no rewrite because tmux sessions are not cached.

#### Preview pane

With `preview = true`, the highlighted session is previewed beside the list, using exactly the same output as `sesh preview` — live tmux panes via `capture-pane`, your `preview_command` for configured sessions, and a directory listing otherwise:

```
> sesh                │ $ eza --icons
  dotfiles            │  README.md    main.go
  my-project          │  picker/      previewer/
```

The pane is off by default, and `ctrl+o` toggles it at any time.

`preview_width` is the share of the terminal, in percent, guaranteed to the pane. The session list is capped at 60 columns, so on a wide terminal everything past that cap goes to the preview on top of this share; on a narrow one the list is never squeezed below 40 columns.

`preview_border` picks the divider between the two panes: `line` (default), `thick`, `double`, or `none` for no divider at all. Turning it off gives the divider's column to the preview text:

```toml
[picker]
preview_border = "none"
```

```
> sesh                 $ eza --icons
  dotfiles              README.md    main.go
  my-project            picker/      previewer/
```

`preview_min_width` (default `100`) is the narrowest terminal that gets a split at all. Below it the picker renders the list only, and the pane comes back on its own once the window has room — handy in small tmux popups. Preview commands run in the background as the cursor moves, so a slow one never blocks the list, and a failing one is reported in the pane instead of taking the picker down.

### Default Session

The default session can be configured to run a command when connecting to a session. This is useful for running a dev server or starting a tmux plugin.

Additionally, you can define a preview command that runs when previewing the session's directory. This can be handy for displaying files with tools like [eza](https://github.com/eza-community/eza) or [lsd](https://github.com/lsd-rs/lsd).

Note: The `{}` will be automatically replaced with the session's path.

```toml
[default_session]
startup_command = "nvim -c ':Telescope find_files'"
preview_command = "eza --all --git --icons --color=always {}"
```

To preview a project's README when it has one, and list the directory when it doesn't, render it with [glow](https://github.com/charmbracelet/glow) and fall back to `ls`:

```toml
[default_session]
preview_command = "glow -s dark {}/README.md 2>/dev/null || ls {}"
```

If you want to disable the default start command on a specific session, you can set `disable_startup_command = true`.

### Session Configuration

A startup command is a command that is run when a session is created. It is useful for setting up your environment for a given project. For example, you may want to run `npm run dev` to automatically start a dev server.

**Note:** If you use the `--command/-c` flag, then the startup script will not be run.

I like to use a command that opens nvim on session startup.

You can also define a preview command to display the contents of a specific file using [bat](https://github.com/sharkdp/bat) or any another file previewer of your choice.

```toml
[[session]]
name = "Downloads 📥"
path = "~/Downloads"
startup_command = "ls"

[[session]]
name = "tmux config"
path = "~/c/dotfiles/.config/tmux"
startup_command = "nvim tmux.conf"
preview_command = "bat --color=always ~/c/dotfiles/.config/tmux/tmux.conf"
```

A session can also set `icon` to replace the source glyph it gets in the picker — see [Custom icons](#custom-icons).

A session can also set `scripts` to override the scripts `sesh scripts` detects — see [Run project scripts](#run-project-scripts).

### Session Aliases

Fuzzy matching is great for discovery, but the top result for `wp` shifts as sessions come and go, so muscle memory never quite forms. An alias gives a session a short, fixed name you can always count on:

```toml
[[session]]
name = "wallpaper"
path = "~/c/wallpaper"
alias = "wp"
alias_auto_connect = true

[[session]]
name = "dotfiles"
path = "~/.config"
alias = "dot"
```

Aliases must be unique (case-insensitively) — sesh reports an error at startup if two sessions share one.

On the command line, `sesh connect wp` behaves exactly like `sesh connect wallpaper`. In the picker, aliased sessions are tagged with a chip so they stay discoverable:

```
>  wp wallpaper
   dot dotfiles
   my-project
```

Typing an alias exactly resolves to that session and nothing else, regardless of how fuzzy matching would have ranked it — the whole point being that the result never shifts:

```
filter: wp

>  wp wallpaper
```

Anything short of an exact alias is fuzzy-matched as usual, so `w` and `wpx` behave like any other query. An alias resolves even when its session isn't in the current list — say you're running `sesh picker --tmux` and it isn't started yet.

With `alias_auto_connect = true`, typing the full alias connects immediately — no <kbd>Enter</kbd>. It is opt-in per session because it is only worth it for the handful you jump to constantly.

Aliases that share a prefix (`w` and `wp`) are allowed. `[picker] alias_auto_connect_delay` (default `150ms`) is the grace period before auto-connect fires, which leaves room to finish typing the longer one. Raise it if you type slowly, or lower it to `"0s"` to fire the instant the alias is complete.

To keep typing past an alias in a one-off invocation, run the picker with `--no-alias-auto`.

#### Browsing aliases

Typing `/` as the first character narrows the picker to aliased sessions only, which is how you go from "I know I set up a shortcut for this" to the session without remembering the shortcut:

```
filter: /

>  wp  wallpaper
   dot dotfiles
   tc  tmux config
```

What you type next narrows further, matching aliases by prefix (`/t` finds `tc`) and then falling back to session names (`/config` also finds `tc`, since aliases come first and names are matched anywhere). Aliases whose sessions aren't running still show up.

Completing an alias in this mode connects immediately, whether or not it set `alias_auto_connect` — reaching for `/` says the next thing you type is a shortcut to jump to. `alias_auto_connect_delay` still applies, so `/w` leaves room to become `/wp`, and `--no-alias-auto` still holds it back.

Only a leading `/` counts, so `code/app` filters normally. But a query that *starts* with a path — `/Users/you/code` — would enter alias mode instead, so pick a different sigil if you filter that way:

```toml
[picker]
alias_filter_prefix = "@"   # or "" to turn the mode off
```

### Path substitution

If you want to use the path of the selected session in your startup or preview command, you can use the `{}` placeholder.  
This will be replaced with the session's path when the command is run.

An example of this in use is the following, where the `tmuxinator` default_project uses the path as key/value pair using [ERB syntax](https://github.com/tmuxinator/tmuxinator?tab=readme-ov-file#erb):

```toml
[default_session]
startup_command = "tmuxinator start default_project path={}"
preview_command = "eza --all --git --icons --color=always {}"
```

### Multiple windows

If you want your session to have multiple windows you can define windows in your configuration. You can then use these window layouts in your sessions. These windows can be reused as many times as you want and you can add as many windows to each session as you want.

Note: If you do not specify a path in the window, it will use the session's path.

```toml
[[session]]
name = "Downloads 📥"
path = "~/Downloads"
startup_command = "ls"

[[session]]
name = "tmux config"
path = "~/c/dotfiles/.config/tmux"
startup_command = "nvim tmux.conf"
preview_command = "bat --color=always ~/c/dotfiles/.config/tmux/tmux.conf"
windows = [ "git" ]

[[window]]
name = "git"
startup_script = "git pull"
```

#### Panes

A window can be split into panes. Define each pane once with `[[pane]]` and list it by name in a window's `panes`. The window's own pane runs `startup_script` and stays first; the listed panes follow in order, start in the window's path, and run their `startup_command`.

```toml
[[session]]
name = "my app"
path = "~/c/my-app"
windows = [ "dev" ]

[[window]]
name = "dev"
startup_script = "nvim"
panes = [ "server", "tests" ]
layout = "main-vertical"

[[pane]]
name = "server"
startup_command = "npm run dev"

[[pane]]
name = "tests"
startup_command = "npm test -- --watch"
focus = true
```

| Field | Description |
|-------|-------------|
| `[[window]]` `panes` | Names of `[[pane]]` entries to split into the window, in order |
| `[[window]]` `layout` | tmux layout applied to the window: `main-vertical`, `main-horizontal`, `tiled`, `even-horizontal`, `even-vertical`, or a custom layout string |
| `[[window]]` `zoom` | Zoom the focused pane once the panes are created |
| `[[pane]]` `name` | Name used in a window's `panes` |
| `[[pane]]` `startup_command` | Command to run in the pane |
| `[[pane]]` `focus` | Make this pane active instead of the window's own pane |
| `[[pane]]` `zoom` | Zoom this pane, which also focuses it |

The first pane with `focus` or `zoom` wins, and a zoomed pane takes precedence over `focus` and the window's `zoom`. Panes are reusable across windows.

The session's first window takes the same `panes`, `layout`, and `zoom` keys on `[[session]]`, `[[wildcard]]`, or `[default_session]`. Its `startup_command` runs in the window's own pane. The first of `[[session]]`, `[[wildcard]]`, `[default_session]` that sets `panes` or `layout` is used, together with its `zoom`. A session with `disable_startup_command` doesn't inherit the `[default_session]` panes.

```toml
[[session]]
name = "my app"
path = "~/c/my-app"
startup_command = "nvim"
panes = [ "server" ]
layout = "main-vertical"
```

If a window, pane, or layout can't be set up, sesh stops there, shows the error in the tmux status line, and `sesh connect` exits non-zero.

### Wildcard Configuration

Wildcard configs let you define session settings that apply to any directory matching a glob pattern, instead of creating a `[[session]]` entry for each project. This is useful when you have a directory full of projects that should all use the same startup command.

```toml
[[wildcard]]
pattern = "~/projects/*"
startup_command = "nvim"

[[wildcard]]
pattern = "~/work/*"
startup_command = "make dev"
preview_command = "ls -la"

[[wildcard]]
pattern = "~/repos/**"
startup_command = "git status"
```

When you run `sesh connect ~/projects/myapp`, sesh matches the path against your wildcard patterns and automatically creates a session named from the directory (using git remote or folder name), runs the configured startup command, and adds the path to zoxide.

Available fields:

| Field | Description |
|-------|-------------|
| `pattern` | Glob pattern to match directories (e.g. `~/projects/*`) |
| `startup_command` | Command to run on session creation (supports `{}` for path) |
| `preview_command` | Command to run when previewing the session |
| `disable_startup_command` | Set to `true` to suppress the startup command |
| `windows` | Window layout to use (array of window names from `[[window]]` configs) |
| `panes`, `layout`, `zoom` | Panes for the session's first window — see [Panes](#panes) |
| `icon` | Icon shown for matching sessions in the picker — see [Custom icons](#custom-icons) |

**Note:** Patterns use Go's `filepath.Match` syntax which supports `*` (any sequence), `?` (single character), and `[...]` (character classes). You can also use `/**` at the end of a pattern for recursive matching -- `~/projects/**` matches `~/projects/foo`, `~/projects/foo/bar`, and any deeper nesting. A single `*` only matches one level: `~/projects/*` matches `~/projects/foo` but not `~/projects/foo/bar`. Explicit `[[session]]` configs always take priority over wildcard matches. If multiple wildcards match, the first one in config order wins.

### Worktrees

`sesh worktree connect <number>` connects to a git worktree for a GitHub issue or
pull request as a tmux session, creating the worktree first if it doesn't exist yet
— the same create-or-attach convention as `sesh connect`. Configure each repository
with a `[[worktree]]` block:

```toml
# macOS: activate this terminal app after connecting from outside tmux
terminal = "wezterm"

[[worktree]]
repo = "nutiliti/nutiliti"          # GitHub org/repo
path = "~/c/nu"                      # local repo root
worktree_dir = "w"                   # worktrees go here (relative to path, or absolute); default ".wk"
branch_template = "jam/{number}-1"   # {number} is the issue/PR number; default "{number}"
base_branch = "origin/main"          # branch new worktrees from this; default "origin/main"
fetch = true                         # git fetch before creating; default true
create_command = "pnpm i"            # runs once, on the connect that creates the worktree
startup_command = "nu_setup"         # runs when connecting to a worktree that already existed

[[worktree]]
repo = "joshmedeski/joshmedeski.com"
path = "~/c/joshmedeski_com"
worktree_dir = "w"
create_command = "pnpm i"

[[worktree]]
repo = "joshmedeski/sesh"
path = "~/c/sesh"
worktree_dir = "w"
```

Usage:

```bash
sesh worktree connect 2345                       # detect repo from cwd, connect to worktree for issue/PR 2345
sesh worktree connect 2345 --repo joshmedeski/sesh   # target a repo explicitly (no cwd needed)
sesh worktree connect 2345 --pr                  # force the pull-request path
sesh worktree connect 2345 --switch              # switch (not attach) — for invocation outside tmux
sesh worktree connect 2345 -c 'claude'          # run claude (replaces startup_command on cold start, or new window if running)
sesh worktree connect 2345 --background         # create without attaching or switching the client
sesh worktree connect https://github.com/nutiliti/nutiliti/issues/2345   # a URL works in place of a number
sesh worktree connect --clipboard                # read the reference (number or URL) from the clipboard
```

Most flags also have a short form: `--repo`/`-r`, `--pr`/`-p`, `--switch`/`-s`, `--command`/`-c`, `--clipboard`/`-l`.

On a cold start, `--command` replaces the session's configured `startup_command` (and
`default_session.startup_command`), opening a single window running your command—matching
`sesh connect -c`. If the worktree was just created and `create_command` is configured,
`create_command` runs first followed by `--command` in that same window. When the session
is already running, `--command` opens a new window named after its program so a second run
never types into one already running. Combine it with `--background` to start several
worktrees in a row without leaving where you are.

`sesh` auto-detects whether `<number>` is an issue or a PR via `gh`. For your own
PRs it resolves the closing issue (falling back to the first `#N` reference in the
PR title or body); for others' PRs it creates a detached worktree and runs `gh pr checkout`.
When invoked outside tmux with `--switch`, `sesh` switches the active tmux client to
the new session and (on macOS) activates the `terminal` app.

##### Jujutsu (jj) repositories

When `path` contains a `.jj` directory (jj-only or colocated), `sesh worktree` creates
jj workspaces instead of git worktrees:

- Issues run `jj workspace add --name <number> -r <base_branch>`, then create a bookmark
  named from `branch_template` on the new working-copy commit. Move it along with
  `jj bookmark set` as you commit.
- `base_branch` in git form (`origin/main`) is translated to `main@origin`; a value
  containing `@` or `(` (`main@origin`, `trunk()`) is used as a revset as-is.
- Others' PRs fetch the PR branch with `jj git fetch --branch` and add a workspace on
  it. PRs from forks add a remote named after the fork owner first. Reconnecting
  fetches again and runs `jj new` on the updated head.
- `sesh worktree browse --pr` looks up the PR by bookmark name, falling back to the
  workspace's PR number.

##### `create_command` vs `startup_command`

The two are exclusive, and which one runs depends on whether the connect created the
worktree:

| | worktree created by this connect | worktree already existed |
|---|---|---|
| `create_command` | runs | — |
| `startup_command` | — | runs |

`create_command` is the one-time setup a fresh worktree needs — `pnpm i`, seeding a
`.env`, generating a client — which would be wasted work on every reconnect.
`startup_command` is what you want each time you come back to a worktree, like
opening an editor. Creating deliberately does not run `startup_command`, so
`create_command` is the whole of what happens on creation; if you want both, chain
them: `create_command = "pnpm i && nvim"`.

Either way the command is only sent when the **tmux session** is new, so
reattaching to a session that is still alive runs nothing.

#### Connecting to a worktree from the browser (macOS)

With a `[browser]` configured, `sesh worktree connect --browser` reads the URL of
your browser's active tab, extracts the GitHub `org/repo` and issue/PR number, and
connects to the matching worktree — no need to type the number or be inside the repo.

```toml
[browser]
application = "Helium"
# url_command = "URL of active tab of front window"  # optional; Safari uses "URL of current tab of front window"
```

```bash
# With github.com/joshmedeski/sesh/issues/409 open in the front tab:
sesh worktree connect --browser   # or: sesh wt c -b
```

The URL's `org/repo` (or GitLab `group/project`) is matched against your `[[worktree]]`
entries by `repo`. GitHub `/issues/N` and `/pull/N` and GitLab `/-/issues/N` and
`/-/merge_requests/N` URLs are supported, including custom hosts. macOS only.

On other platforms, you can copy the browser URL and either paste it as positional
argument or use the `--clipboard` flag.

#### Connecting to a worktree from the clipboard

`--clipboard` (`-l`) reads the issue/PR reference from the system clipboard instead,
and accepts either a URL or a bare number:

```bash
sesh worktree connect --clipboard   # or: sesh wt c -l
```

Like with `--browser`, a URL reference's `org/repo` is matched against your
`[[worktree]]` entries by `repo`, and `--repo` overrides it.

On Linux, `--clipboard` reads through `wl-paste` (from `wl-clipboard`) under Wayland,
falling back to `xclip` or `xsel` under X11; install one of them. In a session with no
clipboard — a headless server, or tmux over SSH with no `DISPLAY` — `--clipboard` fails
with an error.

#### Opening a worktree's issue or PR in the browser

`sesh worktree browse` goes the other way: from the tmux session you're focused on,
it opens the issue the worktree belongs to. Inside tmux it uses the calling session;
from outside (a Leader Key or Raycast binding) it uses the session on the client sesh
resolves.

```bash
sesh worktree browse           # open https://github.com/<repo>/issues/<n>
sesh worktree browse --pr      # open the PR for the worktree's branch (via gh)
sesh worktree browse --print   # print the URL instead of opening it
```

The URL opens in `[browser].application` when set (macOS), otherwise in the system
default browser. GitHub redirects `/issues/<n>` to `/pull/<n>` when the number is a
PR, so foreign PR checkouts work without `--pr`.

#### Listing worktrees with their issue titles

`sesh worktree list` shows every worktree for a repo with the issue title beside
its number, so you can tell `409` from `411` at a glance:

```bash
sesh worktree list --path ~/c/nu/w          # or: sesh wt ls --path ~/c/nu/w
sesh worktree list --repo nutiliti/nutiliti # select the repo by name instead
sesh worktree list                          # detect the repo from the current directory
sesh worktree list --json                   # machine-readable output
sesh worktree list --refresh                # refetch every title, ignoring the cache
```

```
89   Tmuxifier Support
409  Add git worktree support: `sesh worktree create <number>`
411  Add Windows and psmux compatibility
```

`--path` and `--repo` are two ways to select the same `[[worktree]]` block. Only
numerically named directories count as worktrees, which is what `sesh worktree
connect` creates.

Titles are cached under `$XDG_CACHE_HOME/sesh/github-issues.v1.json` (falling back
to `~/.cache/sesh`), so listing is normally instant. Only numbers that are new or
past their 24-hour TTL cost a request, and those are fetched in a single batched
GraphQL query rather than one `gh` call per worktree. If a refresh fails — offline,
rate-limited — the cached titles are still shown rather than failing the listing.

`--refresh` refetches every title and state regardless of how fresh the cached
ones are, for a title edited or an issue closed since the last listing, and writes
what it gets back to the cache. The cache is disposable either way: deleting the
file has the same effect as one `--refresh`.

#### Picking a worktree interactively

`sesh worktree picker` puts the same list in a picker and connects to whatever you
choose. Each row shows the issue number, a color-coded badge for its state, and
its title:

```bash
sesh worktree picker                          # or: sesh wt p
sesh worktree picker --repo nutiliti/nutiliti # select the repo by name
sesh worktree picker --path ~/c/nu/w          # or by worktree root
sesh worktree picker --query 409              # prefill the filter
sesh worktree picker --icons                  # pill-shaped badges (needs a nerd font)
sesh worktree picker --switch                 # switch, for invocation outside tmux
sesh worktree picker --refresh                # refetch titles on the way in
```

```
>  89   OPEN    Tmuxifier Support
  409   MERGED  Add git worktree support: `sesh worktree connect <number>`
  411   CLOSED  Add Windows and psmux compatibility
  412
```

Badges follow GitHub's own coding — green for open, purple for merged, red for
closed. A worktree whose issue never resolved (deleted, or a number that was never
an issue) shows its bare number.

With `show_icons` enabled (or `--icons`), the badges are rounded off with nerd font
half circles into pills — `OPEN` — rather than squared off with filled
spaces. Both forms are the same width, so the titles line up either way.

Typing filters on the number and the title together, so `409`, `worktree support`,
and `409 worktree` all find the same row. `enter` connects, `esc` quits without
connecting, and `ctrl+j`/`ctrl+k` move — the same keys as the session picker.

The picker opens on the cached titles, then refetches them behind the rows already
on screen: an issue renamed or closed since the last listing corrects itself a
moment after the picker opens, without you having to ask. The rows stay usable
throughout — your query and the row you were on are kept — and because nobody asked
for that refresh, one that fails is passed over quietly, leaving the cached titles
in place.

`ctrl+r` asks for the same refetch at any time, and does report a failure since you
asked for it. `--refresh` does it on the way in instead, before the first row is
drawn, which is the slower way to get the same titles.

Connecting goes through `sesh worktree connect`, so a picked worktree lands in
exactly the session that command would have created, `startup_command` included.

### Listing Configurations

Session configurations will load by default if no flags are provided (the return after tmux sessions and before zoxide results). If you want to explicitly list them, you can use the `-c` flag.

```sh
sesh list -c
```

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
