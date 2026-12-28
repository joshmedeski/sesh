---
title: Session configuration
description: Define startup commands, aliases, windows, panes, and wildcards in sesh.toml
order: 5
---

## Default Session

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

## Session Configuration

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

A session can also set `icon` to replace the source glyph it gets in the picker — see [Custom icons](picker.md#custom-icons).

A session can also set `scripts` to override the scripts `sesh scripts` detects — see [Run project scripts](commands.md#run-project-scripts).

## Session Aliases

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

### Browsing aliases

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

## Path substitution

If you want to use the path of the selected session in your startup or preview command, you can use the `{}` placeholder.  
This will be replaced with the session's path when the command is run.

An example of this in use is the following, where the `tmuxinator` default_project uses the path as key/value pair using [ERB syntax](https://github.com/tmuxinator/tmuxinator?tab=readme-ov-file#erb):

```toml
[default_session]
startup_command = "tmuxinator start default_project path={}"
preview_command = "eza --all --git --icons --color=always {}"
```

## Multiple windows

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

### Panes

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

## Wildcard Configuration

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
| `icon` | Icon shown for matching sessions in the picker — see [Custom icons](picker.md#custom-icons) |

**Note:** Patterns use Go's `filepath.Match` syntax which supports `*` (any sequence), `?` (single character), and `[...]` (character classes). You can also use `/**` at the end of a pattern for recursive matching -- `~/projects/**` matches `~/projects/foo`, `~/projects/foo/bar`, and any deeper nesting. A single `*` only matches one level: `~/projects/*` matches `~/projects/foo` but not `~/projects/foo/bar`. Explicit `[[session]]` configs always take priority over wildcard matches. If multiple wildcards match, the first one in config order wins.
