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

The sesh extension opens the repo, issue, or pull request you're looking at. Click its toolbar button, or press `⌘I` (`Ctrl+I` on Linux), and sesh switches to the right session:

- **Issues and pull requests** open their worktree, which sesh creates first if it doesn't exist. This needs a `[[worktree]]` block for the repo; without one, sesh opens the repo instead.
- **Any other page of a repo** opens the session for your main checkout.

It works on macOS and Linux with Chrome, Chromium, Brave, Edge, Vivaldi, and Helium, plus Arc and Ardia on macOS.

sesh finds the checkout from its git remotes, looking in your `[[worktree]]` blocks, the directories you've visited, and running sessions. If the checkout has a `[[session]]` in your config, that's the one it opens. Issues and pull requests work with the same GitHub and GitLab URLs as [`sesh worktree connect`](worktrees.md).

The extension isn't in the Chrome Web Store yet, so build it from a checkout of the sesh repo (this needs [pnpm](https://pnpm.io)):

```sh
just ext-build
sesh browser install
```

Then open `chrome://extensions`, turn on **Developer mode**, choose **Load unpacked**, and pick the `extension` folder. In Ardia, use **Load Unpacked Extension** under **Settings › Profiles › Extensions** instead.

Browsers keep extensions separate for each profile, so load it again in every profile you want to use it in. `sesh browser install` covers all of a browser's profiles at once.

`sesh browser install` registers sesh with each browser it finds, so the browser can start it. The browser runs sesh only while it handles a click. Nothing stays running and no port is opened. Run the command again after you move sesh or change your `PATH`.

On every page of a GitHub repo, a bar at the bottom shows whether the browser can reach sesh and whether you have the repo or worktree. sesh looks it up when the page loads and again when you come back to the tab, without changing anything on your computer. Use the button in the bar to open the repo or worktree, or to create the worktree if there isn't one yet.

The badge on the toolbar button shows the result: `✓` when the session opened, or `!` when something went wrong. Hover over the button to read the error.

Things to set in your `sesh.toml`:

- `terminal`, so sesh can bring your terminal to the front (macOS)
- `multiplexer`, if you use anything other than tmux. The browser starts sesh outside your terminal, so `auto` always picks tmux

To change the shortcut, open `chrome://extensions/shortcuts`. In Ardia, you can also get there from **Extension commands** under **Settings › Shortcuts**. While the extension is on, its shortcut replaces the page's own, such as `⌘I` for italics in a GitHub comment.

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
