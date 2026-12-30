---
title: Commands
description: Manage windows, create directories, run project scripts, open URLs, and jump to the root session
order: 3
---

## Window management

`sesh window` (alias `w`) lets you list, switch to, and create tmux windows within a session — similar to how `sesh list` and `sesh connect` work for sessions. It's a group of subcommands:

```sh
sesh window list      # list the windows of a session
sesh window connect   # select a window, creating it if it doesn't exist
```

### List windows

```sh
sesh window list           # the session you're attached to
sesh window list -t work   # another session
sesh window list -j        # as json
```

### Switch to an existing window by name

```sh
sesh window connect editor
```

If a window named `editor` exists in the target session, sesh selects it. If it doesn't, sesh creates it.

### Create a new window at a directory

```sh
sesh window connect ~/projects/my-app
```

A directory argument names the window after its basename (`my-app`) and roots it there. Running it again selects the window the first run created rather than opening a duplicate.

### Run a command in the window

```sh
sesh window connect claude -t 'second brain' -c 'claude "summarize my notes"'
```

On a **created** window the command becomes the window's process, so the window closes when it exits. On an **existing** window it's typed into whatever is already running there. Pass `--new` when every invocation should get its own fresh window instead of reusing the name.

### Target a specific session

Use `--target` / `-t` to manage windows in a session other than the one you're attached to:

```sh
sesh window list -t work
sesh window connect ~/projects/my-app -t work
```

The target is resolved the same way `sesh connect` resolves a session — across tmux, zoxide, config, and custom sources — and started if it isn't running yet, without moving you out of the session you're in. Use `-b` / `--background` to create the window without being taken to it, and `-s` / `--switch` when triggering sesh from outside the terminal.

> [!NOTE]
> `sesh window <name>` and `sesh window -s <session>` were replaced by `sesh window connect <name>` and `sesh window list -t <session>`. `--session` still works as a deprecated alias for `--target`, and `-s` now means `--switch` on `sesh window connect`, consistent with `sesh connect`.

### fzf integration

You can combine the two subcommands with fzf to interactively switch windows:

```sh
sesh window connect "$(sesh window list | fzf)"
```

Or as a tmux keybind:

```sh
bind-key "W" run-shell "sesh window connect \"$(sesh window list | fzf-tmux -p 60%,50% --prompt '🪟  ')\""
```

## Create a directory and connect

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

## Replace the current session

Pass `-k` / `--kill-current` to `sesh connect`, `sesh mkdir`, `sesh clone`, `sesh picker`, `sesh worktree connect`, or `sesh worktree picker` to kill the session you're in once you've switched to the new one. It's for sessions you're done with, like the `~/Code` session you opened just to make a new project:

```sh
sesh mkdir -k ~/Code/new-project
sesh worktree connect -k 134
```

The current session is only killed after the switch succeeds, and never when you connect to the session you're already in. Outside a session there is nothing to kill, so `--kill-current` just connects. It works on tmux and Rex and can't be combined with `--background`.

For a picker that replaces the current session, bind it next to your usual one:

```sh
bind-key "X" display-popup -E -w 40% -h 50% "sesh picker -k"
```

## Reconnect to a renamed session

Connecting to a directory reuses its running session even after you rename the session. Sesh looks for a session with the directory's usual name first, then for one whose directory matches. If several match, it picks the most recently used. The same goes for `sesh worktree connect` and the browser extension.

Sessions defined in `sesh.toml` are only matched by name. In Rex and the herdr terminal UI, a session's directory is the one its active pane is in, so a renamed session isn't found while that pane is somewhere else. Sesh also skips the session you're in there, so that `sesh connect .` can start a new session after you `cd`.

## Run project scripts

`sesh scripts` finds the project scripts in the current session's directory and runs them there. It looks in these sources, in order:

1. the `scripts` table in `sesh.toml` of the `[[session]]` with the session's name (or, failing that, its directory as `path`), on top of the `scripts` of a `[[worktree]]` block whose repo or worktree directory holds the session, which a session script with the same name replaces
2. recipes in a `justfile` (run with `just`, skipping private recipes)
3. targets in a `Makefile` (run with `make`)
4. scripts in `package.json`, run with the package manager of the nearest lockfile in this folder or a parent (so a package in a monorepo uses the workspace's): `bun`, `pnpm`, `yarn` or `npm`, and `npm` when there's none
5. the `[scripts.defaults]` table in `sesh.toml`, available in every session

When two sources have a script with the same name, the first source in this order wins, so a script in the session's `scripts` table replaces a detected one.

Scripts on a `[[worktree]]` block follow the repo into every worktree, so they don't have to be repeated per session:

```toml
[[worktree]]
repo = "joshmedeski/sesh"
path = "~/c/sesh"
worktree_dir = "w"
scripts = { hud = "hud --no-pages --page sesh && exit" }
```

Scripts under `[scripts.defaults]` are available in every session, including ones with no config, such as those opened from zoxide. They come last in the order above, so a default `build` only fills in when the project doesn't have its own:

```toml
[scripts.defaults]
git = "lazygit"
hud = "hud --no-pages --page repo && exit"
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

Set where scripts run and whether they stay open under `[scripts]`; `--split` (`-s`) and `--window` override `target`, and `--keep` turns keep on:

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

These keys can be changed in [`[picker.keys]`](picker.md#picker-keys), and only reach the picker when the terminal reports them.

Extra arguments are passed to the script. Put `--` before any that start with `-`, so sesh doesn't read them as its own flags: `sesh scripts run dev -- --port 3000` runs `pnpm run dev -- --port 3000`.

Bind it in your `tmux.conf`:

```sh
bind -N "scripts (via sesh)" R display-popup -E -w 60% -h 60% "sesh scripts picker"
bind -N "build (via sesh)" b run-shell "sesh scripts run build"
bind -N "dev server (via sesh)" D run-shell "sesh scripts run dev --window --keep"
```

In a Rex popup, set `SESH_REX_BLOCK` to the block the popup was opened from, so `--split` splits that block instead of the popup.

## Open URLs from the pane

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

## Connect to a window or pane

`sesh connect` also accepts an exact window or pane. It switches to the session that has it and focuses it:

```sh
sesh connect sesh:2
sesh connect --switch "$TMUX_PANE"
```

| Multiplexer | Pane | Window | By position |
| --- | --- | --- | --- |
| tmux | `%63` (`$TMUX_PANE`) | `@4` | `session:window` or `session:window.pane` |
| Rex | `block:<id>` (`$REX_BLOCK`) | `window:<id>` | `session:window` |
| herdr | `w1:p2` | `w1:t2` | `session:tab` |
| herdr-app | `t7` (`$HC_TERMINAL_ID`) or `p12` | tab ID | `session:tab` |

IDs keep pointing at the same pane when others open or close, so they suit scripts that run in a pane and come back to it later, like a notification you click. Use full IDs on Rex. If the window or pane no longer exists, sesh exits with an error and creates nothing, so you can fall back to the session:

```sh
sesh connect --switch "$REX_BLOCK" || sesh connect --switch my-session
```

A session, config entry, or directory with the same name wins over a window or pane.

## Connect to root

While working in a nested session, you may way to connect to the root session of a git worktree or git repository. To do this, you can use the `--root` flag with the `sesh connect` command.

I recommend adding this to your `tmux.conf`:

```sh
bind -N "switch to root session (via sesh) " 9 run-shell "sesh connect --root $(pwd)"
```

## Filter by root

If you want to filter your search by the root of the active project, you can modify your piker by using the `sesh root` command:

```sh
bind-key "R" display-popup -E -w 40% "sesh connect \"$(
  sesh list -i -H | gum filter --value \"$(sesh root)\" --limit 1 --fuzzy --no-sort --placeholder 'Pick a sesh' --prompt='⚡'
)\""
```

I have this bound to `<prefix>+R` so I can use an alternative binding.

**Note:** This will only work if you are in a git worktree or git repository. For now, git worktrees expect a `.bare` folder.
