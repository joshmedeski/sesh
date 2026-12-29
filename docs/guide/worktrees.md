---
title: Worktrees
description: Connect to a git worktree or jj workspace for a GitHub issue or pull request
order: 6
---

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

When the worktree for an issue URL already exists, `sesh` connects without contacting GitHub
or fetching. The same goes for your own PRs: `sesh` remembers the issue a PR resolved to for
24 hours, and the browser extension refreshes it each time you open the PR page.

When invoked outside tmux with `--switch`, `sesh` switches the active tmux client to
the new session and (on macOS) activates the `terminal` app.

## Defaults for every repo

`[default_worktree]` sets what a `[[worktree]]` block leaves out:

```toml
[default_worktree]
worktree_dir = "w"
branch_template = "{number}"
```

It accepts `worktree_dir`, `branch_template`, `fetch`, `startup_command`,
`create_command` and `icon`. A value in a block always wins. `worktree_dir` has to stay
inside the repo here, since a shared folder would mix up issues with the same number;
use an absolute path in a block instead. Like `[default_session]`, it is only read from
the main config file, not from imports.

A block with no `icon` first takes the one from the `[[session]]` with the same `path`, so
a repo's icon only has to be set once. The `[default_worktree]` icon is used when there
isn't one.

Changing `worktree_dir` doesn't move worktrees that already exist, and `sesh` stops
finding the ones in the old folder.

## Jujutsu (jj) repositories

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

## `create_command` vs `startup_command`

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

## Connecting to a worktree from the browser (macOS)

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
entries by `repo` and host. A block without `host` is on `github.com`, or `gitlab.com`
with `forge = "gitlab"`, so set `host` for a self-hosted instance. GitHub `/issues/N` and `/pull/N` and GitLab `/-/issues/N` and
`/-/merge_requests/N` URLs are supported, including custom hosts. macOS only.

On other platforms, you can copy the browser URL and either paste it as positional
argument or use the `--clipboard` flag.

## Connecting to a worktree from the clipboard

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

## Opening a worktree's issue or PR in the browser

`sesh worktree browse` goes the other way: from the session you're focused on,
it opens the issue the worktree belongs to. Inside tmux or Rex it uses the calling session;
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

In Rex, the [plugin](multiplexers.md#rex-plugin) binds this to <kbd>cmd+i</kbd>.

## Listing worktrees with their issue titles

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

## Picking a worktree interactively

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

## Enrich session names with the GitHub issue title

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
