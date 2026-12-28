---
title: Frecency
description: How sesh ranks directories, and how to use zoxide or another backend
order: 9
---

Sesh ranks the directories you use by frecency, how often and how recently you used them, and lists them after your sessions. The ranking lives in a plain text file at `$XDG_DATA_HOME/sesh/frecency.txt` (default `~/.local/share/sesh/frecency.txt`), in the same format and with the same scoring as [zoxide](https://github.com/ajeetdsouza/zoxide)'s `db.txt`. No other tool is needed, and listing or connecting starts no extra process.

Sesh learns from the directories you connect to. Every `sesh connect` records a visit, so open directories through sesh instead of `cd`'ing into them: a directory you work in gets its own session, and coming back to it is one connect away. A new directory shows up in the list after the first time you connect to it, for example with `sesh connect ~/c/new-project`.

To rank the directories you `cd` into as well, keep [zoxide as the backend](#migrating-from-zoxide). Its shell hook keeps learning, and sesh lists what it ranks.

The rows keep the source label `zoxide` (in `-z`, `--json`, `sort_order`, icons and so on), so existing configs and scripts keep working.

## Migrating from zoxide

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

## Custom Frecency Backend (fasd, autojump, etc.)

Sesh ranks directories with its [built-in frecency store](frecency.md), but you can point it at an external tool such as [zoxide](https://github.com/ajeetdsouza/zoxide), [fasd](https://github.com/clvv/fasd), [fasder](https://github.com/khwang0/fasder), [autojump](https://github.com/wting/autojump), or [memy](https://github.com/xvello/memy) by overriding the commands in a `[frecency]` table. This is useful for tools that track files _and_ directories, unlike zoxide which tracks directories only.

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
