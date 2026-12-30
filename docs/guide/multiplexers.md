---
title: Multiplexers
description: Use sesh with tmux, psmux, herdr, the Herdr desktop app, or Rex
order: 8
---

A terminal multiplexer lets you create and manage multiple terminal sessions. Sesh is designed to make managing those sessions easier, whichever multiplexer you use.

Sesh supports these terminal multiplexers:

- **tmux** (default)
- **herdr** (the terminal UI)
- **herdr-app** (the Herdr desktop app)
- **rex** ([Rex](https://www.superlogical.com/rex))

By default sesh picks the multiplexer from its environment: inside a herdr terminal UI pane (`HERDR_ENV` is set) it drives herdr, inside a Herdr desktop app terminal (`HC_TERMINAL_ID` is set) it drives herdr-app, inside a Rex terminal that isn't running tmux (`REX_BLOCK` is set and `TMUX` is not) it drives rex, and everywhere else it drives tmux, so a single config works for all of them. To pin it, set `multiplexer` in your `sesh.toml`:

```toml
multiplexer = "herdr" # "auto" (default), "tmux", "herdr", "herdr-app", or "rex"
```

Each multiplexer has its own icon for running sessions; see [Source icons](picker.md#source-icons) to change them.

## tmux-compatible multiplexers (psmux)

On the tmux backend you can configure sesh to use any tmux-compatible multiplexer like [psmux](https://github.com/psmux/psmux) by setting `tmux_command` in your `sesh.toml`:

```toml
tmux_command = "psmux"
```

This replaces the `tmux` binary in all commands sesh runs (session creation, switching, attaching, etc.). The configured multiplexer must support tmux's CLI interface.

## Herdr (terminal UI)

Sesh can drive the [herdr](https://herdr.dev) terminal UI. A sesh session becomes a herdr workspace and a sesh window becomes a tab; listing, connecting, previews, startup commands, `sesh window`, `sesh rename`, and killing from the picker all work the same way. Sesh talks to herdr over its socket API, so it needs a running herdr server (herdr 0.8.2 or newer).

Notes when running on herdr:

- Herdr workspace labels don't have to be unique. Sesh connects to the first workspace whose label matches, and accepts a workspace ID (for example `wJ`) anywhere it accepts a session name.
- `sesh list --panes` and pane targets (`window/pane`) are tmux-only, as is tmuxinator.
- Attaching from outside herdr focuses the workspace and then launches the `herdr` client (`HERDR_BIN_PATH` if set, otherwise `herdr` on your `PATH`).
- Killing the workspace the picker was opened from also closes the picker, because herdr closes a popup along with the tab it was opened from.

## Herdr desktop app

Sesh can also drive the Herdr desktop app (`herdr-app`). A sesh session becomes a space and a sesh window becomes a tab; listing, connecting, previews, startup commands, `sesh window`, and `sesh rename` work the same way. Sesh uses the app's CLIs rather than a socket: `herdr-app ls` and `herdr-app do` for spaces and tabs, and herdr-core's `hc send` and `hc read` for typing into and previewing terminals. Both need to be on your `PATH`, and the app window must be open.

Notes when running on the desktop app:

- Space names don't have to be unique. Sesh connects to the first space whose name matches, and accepts a space ID anywhere it accepts a session name.
- `sesh list --panes` and pane targets (`window/pane`) are tmux-only, as is tmuxinator.
- Connecting from outside the app selects the space and raises the window; there is no terminal to attach.
- To open `sesh picker` as a popup, run it in a terminal started with `hc run --bg` and show that terminal in an overlay from a mod (`openOverlay({ layout: { type: "block", content: { terminal } } })`); the overlay closes when the picker exits.

## Rex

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
- `sesh last` goes back to the session you were in before the current one. Rex doesn't report when a session was last shown, so sesh records the switches it makes itself. If you visit a session using only Rex's own sidebar or shortcuts, `sesh last` can skip it.

### Sessions on other machines

Sesh can list and connect to sessions on every machine in `rex hosts`, not just this one. It's off by default:

```toml
[rex]
all_hosts = true
```

Remote sessions show up as `<session>@<host>` (for example `api@Mini`). They're sorted alongside your local sessions by when the Rex app last showed them, so `sesh last` can jump between machines. Connecting asks your Rex app to show the remote session, so the app has to be connected to that host too. A host that can't be reached within 2 seconds is left out of the list.

> [!NOTE]
> Every remote machine needs sesh set up too, because the [Rex plugin](#rex-plugin) runs the host's own sesh while a session on that machine is in front. On each host, install an up-to-date sesh somewhere on your login shell's `PATH`. To jump from there to your other machines, also set `all_hosts = true` in its `sesh.toml` and add those machines to its `rex hosts`. This needs Rex Server 1.0.2 or later on the machine you're sitting at. The plugin itself only has to be installed there, but running `sesh rex install` on a host too keeps that host's cache fresh and makes the actions work from Rex for iOS.

### Rex plugin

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
    browse = "cmd+i",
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
| `sesh_browse` | `browse` | Opens the issue or pull request of the worktree the focused pane is in, with `sesh worktree browse`. A pane outside a worktree shows a toast instead. |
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

Without `--split`, `--window` or `--keep`, where the script runs and whether it stays open comes from [`[scripts]`](commands.md#run-project-scripts) in `sesh.toml`.

`popup` runs the script in a Rex popup instead, with `sesh scripts run --foreground`. Its value is the popup's `bounds`, `{ x, y, width, height }` as fractions of the window, so `{ 0.1, 0.1, 0.8, 0.8 }` is centered and fills 80% of it. The popup closes when the script exits, and a session without that script shows a toast instead of opening one.

Each picker opens in one of two modes. `"terminal"`, the default, opens the sesh TUI (`sesh picker`, `sesh worktree picker`, `sesh url`, `sesh scripts picker`) in a popup placed by `bounds`, with previews and the TUI's keys. `"ui"` is experimental and uses Rex's command palette. The top-level `mode` sets every picker, and a picker's own `mode` overrides it:

```lua
require("sesh").setup({
  mode = "ui",
  worktree_picker = { mode = "terminal" },
  scripts = { mode = "terminal", bounds = { 0.2, 0.3, 0.6, 0.4 }, args = { "--window" } },
})
```

`"ui"` mode lacks some of the TUI's features. The palette has a fixed width you can't change, so long rows such as worktree titles get cut off and `bounds` does nothing. Typing an alias doesn't connect on its own the way [`alias_auto_connect`](sessions.md#session-aliases) does. There are no previews, and <kbd>ctrl+x</kbd> is the only one of the TUI's keys it has. Any other mode name is an error when the config loads.

<kbd>ctrl+x</kbd> in the `"ui"` session picker switches it to a list of running sessions, where <kbd>enter</kbd> kills the highlighted one without asking again. Press <kbd>ctrl+x</kbd> again to go back, or <kbd>esc</kbd> to close it. Rex doesn't tell plugins which row is highlighted, so it can't kill straight from the first list. The key only works while the palette is open and needs Rex for Mac 1.0.1 or later. Change it with `picker = { kill_key = "ctrl+d" }`, or set it to `false` to turn it off.

`args` adds flags to the command each mode runs, and replaces that mode's defaults:

| Picker | `"ui"` runs | `"terminal"` runs | `bounds` default |
| --- | --- | --- | --- |
| `picker` | `sesh list --json` (default `--hide-attached --hide-duplicates`) | `sesh picker` (default `--hide-attached --hide-duplicates --preview`) | `{ 0.05, 0.05, 0.9, 0.9 }` |
| `worktree_picker` | `sesh worktree list --json` | `sesh worktree picker` | `{ 0, 0, 1, 1 }` |
| `url` | `sesh url --list` | `sesh url`, and its `--list` check | `{ 0.25, 0.1, 0.5, 0.8 }` |
| `scripts` | `sesh scripts run` | `sesh scripts picker` | `{ 0.2, 0.3, 0.6, 0.4 }` |

`bounds` places the popup as `{ x, y, width, height }` fractions of the window. `{ "--history", "2000" }` in `url.args` searches scrollback in both modes, and `{ "--window" }` in `scripts.args` runs the script in a new window in both.

- `cache`, on by default, keeps a `rex do` script running that calls `sesh cache refresh` whenever a session is created, closed, renamed or switched to (see [Caching multiplexer sessions](configuration.md#caching-multiplexer-sessions)). Set it to `false` to skip it.
- `bin` is the path to sesh. By default the loader uses `$SESH_BIN`, then the first `sesh` in `/opt/homebrew/bin`, `/usr/local/bin`, `~/go/bin`, `~/.local/bin`, the Nix profiles, and the mise shims. Rex doesn't run commands with your shell's `PATH`.

The loader also lives at `rex/lua/sesh/init.lua` in this repository, so a Rex plugin manager can load it instead of `sesh rex install`. For [Amber](https://github.com/rawnly/amber), use `{ "joshmedeski/sesh", main = "sesh", opts = { ... } }`. The sesh binary still has to be installed.

Switching sessions needs **Remote Control** turned on (see above).
