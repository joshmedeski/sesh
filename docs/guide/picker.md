---
title: Picker TUI
description: Configure the built-in picker, its keys, icons, and preview pane
order: 4
---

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

`alias_auto_connect_delay` and `alias_filter_prefix` tune aliases — see [Session Aliases](sessions.md#session-aliases).

## Picker keys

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

## Icons

Icons are off by default because the built-in ones need a [Nerd Font](https://www.nerdfonts.com). For a richer picker, install one, set it as your terminal's font, and turn on `show_icons`:

```toml
[picker]
show_icons = true
```

Each row then gets a glyph for where the session came from: a running session, config, zoxide, tmuxinator, or a custom source. Without a Nerd Font those glyphs show up as blanks or boxes. If you'd rather not install one, you can still turn on `show_icons` and replace them with emoji, per session with [custom icons](#custom-icons) or per source with [source icons](#source-icons).

To turn icons on for a single run, pass `--icons` (`-i`) to `sesh picker`.

## Custom icons

A source glyph says where a session was found, not what it is, so `[[session]]` and `[[wildcard]]` blocks can name their own icon instead. It can be any string: an emoji or a Nerd Font glyph.

```toml
[[session]]
name = "sesh"
path = "~/c/sesh"
icon = "🚀"

[[session]]
name = "notes"
path = "~/second-brain"
icon = "📓"

[[wildcard]]
pattern = "~/c/work/*"
icon = "🏠"
```

```
> 🚀 sesh
  📓 notes
  🏠 work-api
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

## Source icons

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
| `<name>` | rows of a [`[[source]]`](custom-sources.md) with that name | `` | `white` |

Running sessions take the icon of the [multiplexer](multiplexers.md) sesh is driving, so on Rex you change `rex`, not `tmux`. Set each one you use if you switch between them:

```toml
[icons]
tmux = { icon = "🪟", color = "magenta" }
herdr = { icon = "🐑" }
herdr-app = { icon = "🐑", color = "green" }
rex = { icon = "🦖", color = "bright-magenta" }
zoxide = { icon = "📁" }
config = { color = "bright-yellow" }
```

`color` is one of `black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`, or a `bright-*` variant, so your terminal theme decides the exact shade. An unknown source or color is an error when the config loads.

Unlike per-session icons, source icons apply to `sesh list --icons` as well as the picker, and `sesh connect` strips them back off. Scripts that split on the first space (fzf's `{2..}`) keep working as long as the icon has no spaces in it. A `[[session]]`, `[[wildcard]]`, or `[[worktree]]` icon still wins over the source icon in the picker.

## Matching separators

By default, a space in the filter only matches a space, so `my app` doesn't find `my-app`. Turn on `separator_aware` to treat spaces, `-`, `_`, `/`, and `\` as the same character:

```toml
separator_aware = true
```

This is a top-level setting, so put it above the first table in `sesh.toml`, not under `[picker]`. For a single run, pass `--separator-aware` (`-s`) to `sesh picker`, or `--separator-aware=false` to turn it off.

## Starting with a filter

`--query` (`-q`) opens the picker with its filter already typed out, which is handy for tmux keybinds that scope the list to one slice of your sessions:

```sh
bind-key "P" display-popup -h 90% -w 50% -E "sesh picker -q work/"
```

The query goes in exactly as if you'd typed it, so the list is narrowed the moment sessions load, and backspacing widens it again. Sigils work too — `-q '#'` opens straight into [number jumping](#jumping-by-number) and `-q /` into [alias mode](sessions.md#session-aliases).

A query that matches a single session doesn't connect on its own; the picker opens with that row highlighted and waits for <kbd>enter</kbd>. Neither does a query that spells out an alias with `alias_auto_connect` on — auto-connect stays a reward for actually typing it, so a scripted `--query` never connects somewhere you didn't look.

This is per-invocation only, with no `[picker]` equivalent: a default query would silently hide sessions on every launch.

## Jumping by number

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

## Removing a row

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

On a tmux row it runs `tmux kill-session` instead, which is the built-in launcher's equivalent of the <kbd>ctrl+d</kbd> binding in the [fzf setup](shell-and-tmux.md#fzf):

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

The zoxide removal deletes the directory from the built-in frecency store, or runs the `remove_command` you set — see [Custom Frecency Backend](frecency.md#custom-frecency-backend-fasd-autojump-etc). With `cache = true`, removing a zoxide entry also rewrites the cache so the next launch doesn't list what just went away. Killing a tmux session needs no rewrite because tmux sessions are not cached.

## Preview pane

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
