---
title: Browser extension
description: Open the GitHub repo, issue, or pull request you are looking at in your terminal
order: 12
---

The sesh extension opens the repo, issue, or pull request you're looking at. Click its toolbar button, or press `⌘I` (`Ctrl+I` on Linux), and sesh switches to the right session:

- **Issues and pull requests** open their worktree, which sesh creates first if it doesn't exist. This needs a `[[worktree]]` block for the repo; without one, sesh opens the repo instead.
- **Any other page of a repo** opens the session for your main checkout.

## Install

The extension isn't in the Chrome Web Store yet, so you build it yourself. You need sesh, [just](https://just.systems), and [pnpm](https://pnpm.io).

**1. Build the extension** from a checkout of the sesh repo:

```sh
git clone https://github.com/joshmedeski/sesh.git
cd sesh
just ext-build
```

**2. Let your browser start sesh:**

```sh
sesh browser install
```

**3. Load it in your browser.** Open `chrome://extensions`, turn on **Developer mode**, choose **Load unpacked**, and pick the `extension` folder. In Ardia, use **Load Unpacked Extension** under **Settings › Profiles › Extensions** instead.

**4. Reload any GitHub tabs** you already had open.

The extension works on macOS and Linux with Chrome, Chromium, Brave, Edge, Vivaldi, and Helium, plus Arc and Ardia on macOS.

Browsers keep extensions separate for each profile, so load it again in every profile you want to use it in. `sesh browser install` covers all of a browser's profiles at once.

## The status card

The sesh icon sits in the bottom-left corner of every GitHub repo page. The dot on it shows what you have on your computer:

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 0;">
<span style="position: relative; flex: none; width: 32px; height: 32px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="32" height="32" alt="" style="display: block; width: 32px; height: 32px; margin: 0; border-radius: 8px; box-shadow: 0 0 0 1px #3d444d;">
<span style="position: absolute; right: -4px; bottom: -4px; width: 9px; height: 9px; border-radius: 50%; background: #3fb950; box-shadow: 0 0 0 2px #151b23;"></span>
</span>
</div>

Hover over it, or press `⌥I` (`Alt+I` on Linux), to see the details. Click anywhere on it to open the session. It follows your system's light or dark setting.

These are the states you'll see:

**Green:** a session is running.

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<span style="position: absolute; right: -4px; bottom: -4px; width: 9px; height: 9px; border-radius: 50%; background: #3fb950; box-shadow: 0 0 0 2px #151b23;"></span>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">~/c/sesh/w/456</strong><br><span style="color: #9198a1;">Session sesh/w/456 is running</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Open worktree <span style="margin-left: 4px; color: #9198a1; font: 12px/1 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;">⌘+i</span></kbd>
</div>

**Blue:** the repo or worktree is on your computer, but has no session yet.

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<span style="position: absolute; right: -4px; bottom: -4px; width: 9px; height: 9px; border-radius: 50%; background: #4493f8; box-shadow: 0 0 0 2px #151b23;"></span>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">~/c/sesh</strong><br><span style="color: #9198a1;">Ready to open</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Open repo <span style="margin-left: 4px; color: #9198a1; font: 12px/1 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;">⌘+i</span></kbd>
</div>

**Yellow:** there's no worktree for this issue or pull request yet. The button creates it.

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<span style="position: absolute; right: -4px; bottom: -4px; width: 9px; height: 9px; border-radius: 50%; background: #d29922; box-shadow: 0 0 0 2px #151b23;"></span>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">joshmedeski/sesh</strong><br><span style="color: #9198a1;">No worktree yet</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Create worktree <span style="margin-left: 4px; color: #9198a1; font: 12px/1 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;">⌘+i</span></kbd>
</div>

Yellow also means sesh found no checkout of the repo. Clone it first.

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<span style="position: absolute; right: -4px; bottom: -4px; width: 9px; height: 9px; border-radius: 50%; background: #d29922; box-shadow: 0 0 0 2px #151b23;"></span>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">someone/other</strong><br><span style="color: #9198a1;">No checkout found on this machine</span></span>
</div>

**Red:** the browser reached sesh, but something went wrong.

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<span style="position: absolute; right: -4px; bottom: -4px; width: 9px; height: 9px; border-radius: 50%; background: #f85149; box-shadow: 0 0 0 2px #151b23;"></span>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">Something went wrong</strong><br><span style="color: #9198a1;">This version of sesh is too old for the extension. Update sesh.</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Retry</kbd>
</div>

**Not connected:** the browser can't reach sesh.

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
</span>
<span style="min-width: 0;"><strong style="color: inherit;">🚫 sesh not connected</strong><br><span style="color: #9198a1;">Native host has exited.</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Retry</kbd>
</div>

The button shows the current shortcut, if one is set. The dot is gray while sesh looks up the repo, and you see animated green dots while it opens a session. The details open by themselves while a session is opening or when something goes wrong. The lookup runs when the page loads and again when you come back to the tab. Looking it up doesn't change anything on your computer.

The badge on the toolbar button shows the result: `✓` when the session opened, or `!` when something went wrong. Hover over the button to read the error.

## How it works

sesh finds the checkout from its git remotes, looking in your `[[worktree]]` blocks, the directories you've visited, and running sessions. If the checkout has a `[[session]]` in your config, that's the one it opens. Issues and pull requests work with the same GitHub and GitLab URLs as [`sesh worktree connect`](worktrees.md).

`sesh browser install` registers sesh with each browser it finds, so the browser can start it. The browser runs sesh only while it looks up a page or opens a session. Nothing stays running and no port is opened. Run the command again after you move sesh or change your `PATH`.

## Settings and shortcut

Things to set in your `sesh.toml`:

- `terminal`, so sesh can bring your terminal to the front (macOS)
- `multiplexer`, if you use anything other than tmux. The browser starts sesh outside your terminal, so `auto` always picks tmux

To change either shortcut, open `chrome://extensions/shortcuts`. In Ardia, you can also get there from **Extension commands** under **Settings › Shortcuts**. While the extension is on, its shortcut replaces the page's own, such as `⌘I` for italics in a GitHub comment.
