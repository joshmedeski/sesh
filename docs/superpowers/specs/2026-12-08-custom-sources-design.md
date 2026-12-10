# Custom Sources Design

**Issue:** [#235](https://github.com/joshmedeski/sesh/issues/235)
**Supersedes:** [#89](https://github.com/joshmedeski/sesh/issues/89) (tmuxifier support)
**Related:** [#570](https://github.com/joshmedeski/sesh/pull/570) (tmuxinator docs and deprecations)
**Date:** 2026-12-08

## Goal

Let users add session sources in `sesh.toml` without changing sesh's Go code. A source is a
shell command that lists session names, plus how to connect to one of them.

Tmuxinator and tmuxifier are the same integration written twice: run a command to list names,
run a command to start one, then switch to it. Each one touches about fifteen places in the
codebase (a package, a `Lister` method, a `CachingLister` passthrough, a connector strategy,
a `ListOptions` field, flags on three commands, dedup rules, icons, deps wiring). With this
design:

- tmuxinator becomes a built-in recipe (data, not a package), so existing users see no change
- tmuxifier (#89) becomes a README recipe with no code
- the #235 use cases (SSH hosts, remote devboxes, monorepo discovery) become config

`sesh list` and `sesh connect` stay the interface. The built-in picker, fzf bindings, tmux
bindings, scripts and other tools that read `sesh list --json` all get custom sources without
any changes of their own.

## Non-goals

- **Core sources stay built in.** Running sessions and panes (the mux layer), `[[session]]`,
  and the wildcard, worktree and dir strategies do more than list and connect, so they don't
  fit this contract. Zoxide is already swappable through `[frecency]`, and it needs query, add,
  remove and score, which this contract doesn't have.
- **No per-row actions, columns or templates.** Sources only provide session names.
- **No rules.** Changing a session's behaviour based on project contents (raised in #235) is a
  separate idea.
- **`[[session]] tmuxinator` is unchanged.** It stays deprecated as #570 left it.
- **No source-qualified connect.** `sesh connect --source devbox web` waits until someone
  reports a name collision.

## Config

```toml
default_sources = ["running", "config", "devbox", "zoxide"]

[[source]]
name = "devbox"
list_command = "grep '^Host ' ~/.ssh/config | awk '{print $2}'"
startup_command = "ssh {}"

[[source]]
name = "tmuxifier"
mux = "tmux"
list_command = "tmuxifier list-sessions"
connect_command = "tmuxifier load-session {}"

[icons.devbox]
icon = "󰒋"
color = "cyan"
```

### `[[source]]` fields

| Field             | Required | Meaning                                                                                                                                     |
| ----------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `name`            | yes      | Source name. Used as the session's `Src`, in `--source`, `sort_order`, `default_sources`, `[icons.<name>]`, `{source}` and `list --json`.   |
| `list_command`    | yes      | Shell command whose output lists the sessions. See [List output](#list-output).                                                             |
| `connect_command` | no       | Shell command that creates the session. `{}` is replaced with the session name. sesh switches to the session afterwards.                    |
| `startup_command` | no       | Used when `connect_command` is empty. Runs in the new session the same way a `[[session]]` startup command does. `{}` is the session name.   |
| `mux`             | no       | Only enable the source under this multiplexer (`tmux`, `herdr`, `herdr-app`, `rex`). Empty means every multiplexer.                         |

`{}` follows the `[frecency]` convention, and values are substituted shell-quoted by
`shell.ShellCmd`.

### `default_sources`

The sources plain `sesh list` and `sesh picker` show when no source flag is given. This is
how users remove a source from their default list. It is a separate key from `sort_order`:
reusing `sort_order` would change behaviour for configs that list only some sources and
expect the rest to trail.

When unset, the default is `running`, `config`, the enabled built-in sources, every
`[[source]]` in config order, then `zoxide`.

Removing a source from `default_sources` doesn't stop `sesh connect` from resolving its
names, in the same way that `sesh list -z` doesn't stop config sessions from connecting.

### Go model

```go
SourceConfig struct {
	Name           string `toml:"name"`
	ListCommand    string `toml:"list_command"`
	ConnectCommand string `toml:"connect_command"`
	StartupCommand string `toml:"startup_command"`
	Mux            string `toml:"mux"`
}
```

Added to `Config` as `SourceConfigs []SourceConfig \`toml:"source"\`` and
`DefaultSources []string \`toml:"default_sources"\``. Mirrored into `sesh.schema.json` per
the `config-schema-sync` skill. `configurator.resolveImports` appends imported
`SourceConfigs`, so a recipe can live in its own file and be pulled in with `import`.

### Validation

Config load fails when:

- `name` or `list_command` is empty
- `name` is a core source: `running`, `pane`, `config`, `zoxide`, or the legacy aliases
  `tmux` and `tmux-pane`
- two `[[source]]` entries share a name
- a `default_sources` entry is not a known source

`[icons.<name>]` accepts configured source names. Today `icon.go` rejects them with
`icons: unknown source`.

## List output

`list_command` runs through `shell.ShellCmd`, which uses `$SHELL -c`, the same as
`preview_command`.

- **JSON:** if the output parses as a JSON array of objects, each object is a row. `name` is
  required and `path` is optional (`~` is expanded). Rows without `name` are skipped and
  unknown keys are ignored.
- **Plain text:** otherwise, each non-empty trimmed line is a session name with no path.
- If a name appears twice in one source, the first one wins.

The JSON form matches the "array of objects becomes rows" convention other tools use for
`sesh list --json`, so one command can feed both.

**Failure never fails `sesh list`.** A non-zero exit, a missing binary, or a timeout gives
the source zero sessions and logs a `slog.Warn` with the source name and stderr. This is
what `tmuxinator.List()` does today.

**Timeout:** 5 seconds per `list_command`. `ShellCmd` has no timeout today, so this needs a
context-aware variant. It's a constant, with no config setting until someone asks for one.

## Listing

- **Registration:** configured sources are added to the lister's strategy map next to
  `running`, `config` and `zoxide`. `srcStrategies` is a package-level map today, so it
  moves onto `RealLister`. Each row is a `SeshSession` with `Src = name`, `Name`, and `Path`
  when one was given.
- **Concurrency:** `ListSources` already runs sources in parallel, so custom sources run
  alongside the rest.
- **Cache:** custom sources start a process, so they join `cachedSources` next to zoxide.
  `sesh cache refresh` rebuilds them.
- **Flags:** `--source <name>` (repeatable) on `list` and `picker` replaces
  `ListOptions.Tmuxinator` with `Sources []string`. `ListSources` already rejects unknown
  names. `-T/--tmuxinator` stays as a hidden alias for `--source tmuxinator`. There is no
  short flag because `-s` is taken by `--separator-aware` on `picker`.
- **Dedup:** every custom source gets the rule tmuxinator has today: dropped when a running
  session has the same name, tier 1.
- **Icons:** `[icons.<name>]` sets the glyph and color. A custom source without one gets a
  shared default glyph, so `--icons` rows stay aligned in fzf. `RemoveIcon` already loops
  over the glyph table, so `sesh connect "<glyph> devbox1"` strips it once the source is
  registered there.
- **Picker `ctrl+x`:** does nothing on custom source rows, the same as config and tmuxinator
  rows today.
- **Preview:** unchanged. Rows with a path preview like a directory, and rows without one
  preview the way tmuxinator rows do today.

## Connecting

### Resolution

One `sourceStrategy` replaces `tmuxinatorStrategy`, in the same position in the chain:

```
pane → running → sources → config → config wildcard → dir → zoxide
```

`FindSourceSession(name)` replaces `FindTmuxinatorConfig` on `Lister`:

- With `cache = true`, it checks the cached snapshot first. Today `CachingLister` passes
  `FindTmuxinatorConfig` straight to the inner lister, so every connect runs
  `tmuxinator list`.
- Otherwise it calls `ListSources` on the enabled custom sources concurrently and returns the
  first match in config order.

Callers like fzf only pass a name. That means `sesh connect` for a zoxide directory still
runs each source's `list_command` when the cache is off, which tmuxinator users already pay
today.

### Connect modes

**`connect_command` set.** sesh runs it through `ShellCmd` with `{}` set to the session name.
Then, unless `--background` is set, it calls `mux.SwitchOrAttach(name)`. This is
`connectToTmuxinator` with the command moved into config. The rule for recipe authors: the
command creates a session named exactly `{}` and does not attach to it. If the session doesn't
exist after the command finishes, connect fails with an error naming the source and session.

`ensureSession` (window and pane connects) runs `connect_command` without switching. That's
the generalised version of the `Src == "tmuxinator"` branch in `connector/session.go`.

**`connect_command` empty.** The source is treated like a `[[session]]`: `mux.NewSession(name,
path)` (in `$HOME` when the row has no path), then `startup_command` with `{}` substituted,
through the existing startup path, then switch. This works on every multiplexer.

Neither mode adds the path to zoxide, the same as tmuxinator today.

### `mux` gating

A source whose `mux` doesn't match the active multiplexer is skipped entirely, for both
listing and connecting. This replaces `tmuxinator.NewDisabled()` in `seshcli/deps.go`, which
turns tmuxinator off when the mux isn't tmux.

## Built-in tmuxinator

```go
var builtinSources = []model.SourceConfig{{
	Name:           "tmuxinator",
	Mux:            "tmux",
	ListCommand:    "tmuxinator list -n | tail -n +2",
	ConnectCommand: "tmuxinator start --no-attach --name {} {}",
}}
```

- It's enabled when `tmuxinator` is on `PATH`, checked once with `exec.LookPath` while
  building deps.
- A user `[[source]]` named `tmuxinator` replaces it. This is the one exception to the
  duplicate-name rule.
- `tail -n +2` drops the `tmuxinator projects:` header that `parseTmuxinatorConfigsOutput`
  drops today. Blank lines are skipped by the plain-text parser.
- The tmuxinator glyph in `icon.go` stays as its default icon.

## Recipes

A README section, "Custom sources", replaces the tmuxinator section #570 adds, and covers:

- tmuxifier (closes #89)
- SSH hosts from `~/.ssh/config`
- overriding the built-in tmuxinator
- a JSON source with paths
- an fzf reload binding: `--bind 'ctrl-s:change-prompt(󰒋  )+reload(sesh list --source devbox --icons)'`

New recipes from the community are added to this section, not to Go code.

## Code removed

- the `tmuxinator/` package, including `disabled.go`, and `model/tmuxinator_config.go`
- `lister/tmuxinator.go` and `connector/tmuxinator.go`
- `Lister.FindTmuxinatorConfig` and its `CachingLister` passthrough
- `ListOptions.Tmuxinator` and the hard-coded `tmuxinator` entries in `srcs()`,
  `srcStrategies`, `dedupRules`, `sourceTier` and `cachedSources`
- the `Src == "tmuxinator"` branch in `connector/session.go`
- the tmuxinator wiring and `NewDisabled` in `seshcli/deps.go`
- the visible `-T` flag on `list` and `picker` (kept as a hidden alias)

**Kept:** the `[[session]] tmuxinator` field and its startup use (deprecated in #570), and
the deprecated `-T` on `connect`. `seshcli/cache.go`'s help text changes from "zoxide and
tmuxinator" to "zoxide and custom sources".

## Testing

- **lister:** plain-text and JSON parsing, a failing or missing command gives an empty source
  without failing `List`, the timeout, `mux` gating, the `default_sources` default and
  override, and `--source` filtering.
- **connector:** the `connect_command` path (runs the command, switches, skips the switch
  with `--background`, errors when the session is missing), the startup path (`NewSession`
  plus the startup command with `{}`), sources resolving ahead of config and zoxide, and
  cache-first resolution.
- **tmuxinator parity:** the built-in recipe produces the same names as today's parser for
  the `TestListConfigs` fixture, and runs `tmuxinator start --no-attach --name sys sys`
  exactly as `TestStart` expects today.
- **configurator:** imports merge `[[source]]`, and each validation error.
- **icon:** custom source glyphs from `[icons]`, the default glyph, and `RemoveIcon`
  stripping both.
- `just test` passes, and `sesh.schema.json` matches `model/config.go`.

## Rollout

- One PR from `main`. The `jam/89-1` branch is 61 commits behind and older than the mux
  layer and `[icons]`, so it isn't rebased. #89 closes with the tmuxifier recipe.
- #570 lands on its own. Its man page and CI work don't depend on this.
- Nothing breaks: tmuxinator users see the same list, connects and icons, and `-T` keeps
  working.

## Open questions

1. **tmuxifier attaches on its own.** `load-session` switches inside tmux and attaches outside
   it. Inside tmux, sesh's switch afterwards does nothing. Outside tmux, tmuxifier attaches and
   blocks before sesh can attach. If tmuxifier has no no-attach mode, the recipe is documented
   as working inside tmux only. Check this before publishing the recipe.
2. **Default glyph** for custom sources without an `[icons]` entry.
3. **Is 5 seconds right?** For SSH-based discovery it may be too short on a cold cache.
4. **Path dedup against zoxide.** Should a custom source row with a `path` also hide the
   zoxide row for the same directory? Tmuxinator rows have no path, so no rule exists for
   this today.
