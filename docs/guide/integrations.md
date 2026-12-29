---
title: Integrations
description: Use sesh from your browser, Raycast, Ulauncher, Walker, and coding agents
order: 11
---

## Raycast Extension

The [sesh companion extension](https://www.raycast.com/joshmedeski/sesh) for [Raycast](https://www.raycast.com/) makes it easy to use sesh outside of the terminal.

Here are limitations to keep in mind:

- tmux has to be running before you can use the extension
- The extension caches results for a few seconds, so it may not always be up to date

<a title="Install sesh Raycast Extension" href="https://www.raycast.com/joshmedeski/sesh"><img src="https://www.raycast.com/joshmedeski/sesh/install_button@2x.png?v=1.1" height="64" alt="" style="height: 64px;"></a>

## Browser extension

Open the GitHub repo, issue, or pull request you're looking at in your terminal. See [Browser extension](browser-extension.md) for how to install it and how it works.

## Ulauncher Extension

For Linux users using [Ulauncher](https://ulauncher.io/) there are two extensions to use sesh outside the terminal:

- [Sesh Session Manager](https://ext.ulauncher.io/-/github-jacostag-sesh-ulauncher)
- [SESHion Manager](https://ext.ulauncher.io/-/github-mrinfinidy-seshion-manager)

Here are limitations to keep in mind for Sesh Session Manager:

- tmux has to be running before you can use the extension

## Walker launcher usage (Linux)

Create an action directly on $XDG_CONFIG_HOME/config.toml

```
[[plugins]]
name = "sesh"
prefix = ";s "
src_once = "sesh list -d -c -t -T"
cmd = "sesh connect --switch %RESULT%"
keep_sort = false
recalculate_score = true
show_icon_when_single = true
switcher_only = true
```

### For the dmenu mode you can use:

#### Fish shell:

set ssession $(sesh l -t -T -d -H | walker -d -f -k -p "Sesh sessions"); sesh cn --switch $ssession

#### Bash/Zsh:

ssession=$(sesh l -t -T -d -H | walker -d -f -k -p "Sesh sessions"); sesh cn --switch $ssession

##### For dmenu launchers replace walker -dfk with dmenu or rofi)

## Agent skill

Sesh ships an [agent skill](https://agentskills.io) that teaches coding agents to start work through sesh instead of shelling out to `tmux new-session`, `tmux new-window`, and `tmux send-keys`. An agent that has it will pick a session or a window depending on whether the work belongs to something already open, resolve names and directories across tmux, zoxide, config, and custom sources, reuse what's already running instead of duplicating it, and leave you where you are when the work is a background step.

Install it with the [`skills`](https://github.com/vercel-labs/skills) CLI:

```sh
# globally, for every project
npx skills add joshmedeski/sesh -g

# or into the current project only
npx skills add joshmedeski/sesh
```

It works with Claude Code, Codex, Cursor, OpenCode, and [dozens of other agents](https://github.com/vercel-labs/skills#supported-agents) — `skills add` will ask which ones to install to, or take `-a claude-code` to pick.

The skill lives at [`skills/sesh/SKILL.md`](https://github.com/joshmedeski/sesh/blob/main/skills/sesh/SKILL.md) and is versioned with the CLI, so `npx skills update sesh` picks up changes. To install it by hand instead, copy or symlink that file to `~/.claude/skills/sesh/SKILL.md` (or your agent's equivalent skills directory).
