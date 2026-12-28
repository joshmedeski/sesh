---
title: Shell and tmux integration
description: Bind sesh to a key with fzf, television, gum, or zsh, and format its list
order: 2
---

Once your multiplexer is set up, `sesh list` will list all your sessions and zoxide results, and `sesh connect {session}` will connect to a session (automatically creating it if it doesn't exist yet). It is best used by integrating it into your shell and multiplexer. The examples below use tmux.

## fzf

The easiest way to integrate sesh into your workflow is to use [fzf](https://github.com/junegunn/fzf). You can use it to select a session to connect to:

```sh
sesh connect $(sesh list | fzf)
```

## tmux + fzf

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

## Custom list formatting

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

## tmux + [television](https://github.com/alexpasmantier/television)

If you prefer to use television instead of fzf, you can add a binding to your tmux config that opens the [sesh channel](https://alexpasmantier.github.io/television/community/channels-unix/#sesh) in a tmux popup.

```sh
bind-key "T" display-popup -E -w 80% -h 70% -d '#{pane_current_path}' -T 'Sesh' tv sesh
```

Use `Ctrl-s` to cycle through the sources, and `Ctrl-d` to kill the highlighted session.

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

## sesh picker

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

## Last

The default `<prefix>+L` command will "Switch the attached client back to the last session." However, if you close a session while `detach-on-destroy off` is set, the last session will not be found. To fix this, I have a `sesh last` command that will always switch the client to the second to last session that has been attached.

Add the following to your `tmux.conf` to overwrite the default `last-session` command:

```sh
bind -N "last-session (via sesh) " L run-shell "sesh last"
```
