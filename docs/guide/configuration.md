---
title: Configuration
description: Set up sesh.toml, editor autocomplete, naming, sorting, and the cache
order: 10
---

You can configure sesh by creating a `sesh.toml` file in your `$XDG_CONFIG_HOME/sesh` or `$HOME/.config/sesh` directory.

```sh
mkdir -p ~/.config/sesh && touch ~/.config/sesh/sesh.toml
```

## Custom Config Path

You can specify a custom config file path using the `--config` (or `-C`) flag. This is useful for NixOS wrappers, maintaining separate work/private configurations, or testing.

```sh
sesh -C /path/to/custom/sesh.toml list
sesh --config /path/to/custom/sesh.toml connect my-session
```

The flag works with any subcommand. When specified, the file must exist or sesh will return an error. Without the flag, sesh uses the default config path.

## Schema (Editor Autocomplete)

Sesh provides a [JSON Schema](https://json-schema.org/) for `sesh.toml` that enables autocomplete, validation, and documentation in your editor. This works with any editor that supports the [taplo](https://taplo.tamasfe.dev/) TOML language server.

### Quick Setup

Add this line to the top of your `sesh.toml`:

```toml
#:schema https://github.com/joshmedeski/sesh/raw/main/sesh.schema.json
```

That's it! Taplo will read the directive and apply the schema automatically.

### Neovim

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

## Blacklist

You may want to blacklist certain tmux sessions from showing up in the results. For example, you may want to exclude your `scratch` directory from the results.

```sh
blacklist = ["scratch"]
```

To surface blacklisted sessions for management, pass `-b` (or `--blacklisted`) to `sesh list`. It composes with source flags, so `sesh list -b -t` lists blacklisted running sessions only.

## Directory Length

Control how many directory components are used for session names. Default is 1 (only the directory basename).

```toml
dir_length = 2  # Uses last 2 directories: "projects/sesh" instead of just "sesh"
```

> [!NOTE]
> Works great with [tmux-floax](https://github.com/omerxx/tmux-floax)

## Jujutsu (jj) Repositories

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

## Session Name Substitution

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

## Sorting

If you'd like to change the order of the sessions shown, you can configure `sort_order` in your `sesh.toml` file

```toml
sort_order = [
    "tmuxinator", # show first
    "config",
    "running",
    "zoxide", # show last
]
```

The default order is `running`, `config`, the [custom sources](custom-sources.md) (tmuxinator first), and then `zoxide`. `sort_order` only orders the sources that are listed; to change which ones are listed, use [`default_sources`](custom-sources.md).

`running` is every session that exists right now in the [multiplexer](multiplexers.md) sesh is driving, whether that is tmux, herdr, herdr-app, or rex. It replaces the `tmux` source name, which still works in `sort_order`, `--icons-exclude`, and as `--tmux` (now `--running`, `-t`) but is deprecated. Likewise, the panes from `--panes` are the `pane` source, and `tmux-pane` is a deprecated alias for it. `sesh list --json` and the `{source}` format placeholder still report the old names (`tmux` and `tmux-pane`) so existing integrations keep working.

You can omit session types if you only care about the order of specific ones.

```toml
sort_order = [
  "config", # resulting order: config, running, tmuxinator, zoxide
]
```

### Merging sources into one score-ordered group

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

### Group separator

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

## Cache

> [!WARNING]
> This feature is experimental and may not work as expected.

Sesh can cache session lists to speed up repeated calls. Caching is opt-in and disabled by default. When enabled, sesh stores the results of the slow sources, the [custom sources](custom-sources.md) and an external [frecency backend](frecency.md#custom-frecency-backend-fasd-autojump-etc), at `$XDG_CACHE_HOME/sesh/sessions.v2.gob` (default `~/.cache/sesh/sessions.v2.gob`) and uses a stale-while-revalidate strategy with a 5-second TTL. The built-in frecency store is one file read, as fast as the cache, so it is always listed live:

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

A kill binding in an fzf picker (like `ctrl-d` in the [tmux + fzf binding](shell-and-tmux.md#tmux--fzf)) needs no `sesh cache refresh`: the next `sesh list` reads the tmux sessions live.

### Caching multiplexer sessions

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

rex: the [Rex plugin](multiplexers.md#rex-plugin) runs these refreshes for you.

## Listing Configurations

Session configurations will load by default if no flags are provided (the return after tmux sessions and before zoxide results). If you want to explicitly list them, you can use the `-c` flag.

```sh
sesh list -c
```
