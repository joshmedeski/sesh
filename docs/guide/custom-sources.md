---
title: Custom sources
description: List and connect to sessions from any shell command, with recipes
order: 7
---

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
| `mux` | no | Only enable the source under this [multiplexer](multiplexers.md): `tmux`, `herdr`, `herdr-app` or `rex`. Empty means all of them. |

`{}` is replaced shell-quoted, so a name with spaces or quotes stays one argument.

**Listing.** `list_command` runs through your `$SHELL`. Each non-empty line of its output is a session name. If the output is a JSON array of objects instead, each object is a row: `name` is required, `path` is optional (`~` is expanded) and other keys are ignored. A name listed twice keeps the first. A command that fails, isn't installed, or takes longer than 5 seconds lists nothing and logs a warning; it never fails `sesh list`.

**Connecting.** With `connect_command`, sesh runs it and then switches to the session, or stays put with `-b` / `--background`. The command must create a session and must not attach to it. If the last line it prints names a running session, sesh switches to that one, so a command can pick its own session name (see the Rex hosts recipe below). Otherwise the session must be named exactly `{}`; if neither exists afterwards, `sesh connect` fails. Without `connect_command`, sesh creates the session in the row's `path` (your home directory when there is none) and runs `startup_command` in it, on any multiplexer. If a session with that name is already running, sesh switches to it. A source session wins over a `[[session]]` block or a directory with the same name, and when two sources list the same name the first one in config order wins.

**Picking sources.** `--source <name>` on `sesh list` and `sesh picker` shows only that source, and can be repeated or combined with `-t`, `-c` and `-z`. Without a source flag, the list shows `running`, `config`, the built-in sources, every `[[source]]` in config order, then `zoxide`. Set `default_sources` to change that list; a source left out of it is still listed by `--source` and still found by `sesh connect`:

```toml
default_sources = ["running", "config", "devbox", "zoxide"]
```

Source rows sort where `sort_order` puts them, are hidden by `-d` / `--hide-duplicates` when a running session has the same name, and are kept in the [cache](configuration.md#cache) with zoxide. Without an `[icons]` entry they get a shared default glyph.

`[[source]]` blocks are merged from imported files too, so a recipe can live in a file of its own: `import = ["~/.config/sesh/sources.toml"]`.

## Tmuxinator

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

## Recipes

### tmuxifier

tmuxifier switches to the session itself and has no way to skip attaching, so this works inside tmux only. Each layout's `initialize_session` name has to match the layout's file name, since that is the name sesh looks for after loading it.

```toml
[[source]]
name = "tmuxifier"
mux = "tmux"
list_command = "tmuxifier list-sessions"
connect_command = "tmuxifier load-session {}"
```

### SSH hosts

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

### Tailscale machines

One session per machine online in your tailnet, which opens with an SSH connection:

```toml
[[source]]
name = "tailscale"
list_command = "tailscale status --json | jq -r '(.Peer // {})[] | select(.Online) | .DNSName | split(\".\")[0]'"
startup_command = "ssh {}"
```

### Rex hosts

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

### Kubernetes contexts

One session per kubeconfig context, which opens [k9s](https://k9scli.io) on it:

```toml
[[source]]
name = "k8s"
list_command = "kubectl config get-contexts -o name"
startup_command = "k9s --context {}"
```

### A different tmuxinator project list

Replace the built-in with your own command, for example to read the project files directly:

```toml
[[source]]
name = "tmuxinator"
mux = "tmux"
list_command = "ls ~/.config/tmuxinator | sed 's/\\.yml$//'"
connect_command = "tmuxinator start --no-attach --name {} {}"
```

### A project folder

One session per directory in `~/code`, listed before zoxide has learned them. Printing JSON gives each session its directory. Sessions start there, and the preview shows it:

```toml
[[source]]
name = "projects"
list_command = "find ~/code -mindepth 1 -maxdepth 1 -type d | jq -R '{name: (split(\"/\") | last), path: .}' | jq -s ."
startup_command = "nvim"
```

### Neovim sessions

One session per file saved with `:mksession ~/.local/share/nvim/session/<name>.vim`, which reopens it:

```toml
[[source]]
name = "nvim"
list_command = "ls ~/.local/share/nvim/session | sed 's/\\.vim$//'"
startup_command = "nvim -S ~/.local/share/nvim/session/{}.vim"
```

### An fzf binding per source

Reload the list with one source:

```sh
--bind 'ctrl-s:change-prompt(󰒋  )+reload(sesh list --source devbox --icons)'
```

Share a recipe by opening a pull request that adds it here.
