# Chrome Web Store listing

The text and answers used in the [developer dashboard](https://chrome.google.com/webstore/devconsole/). The API can't update these fields, so paste any change in by hand.

## Store listing

- **Category:** Developer Tools
- **Language:** English
- **Screenshots:** the PNG files in this folder, in order
- **Store icon:** `extension/icons/128.png`
- **Homepage URL:** https://github.com/joshmedeski/sesh
- **Support URL:** https://github.com/joshmedeski/sesh/issues

### Description

```text
Open the GitHub repo, issue, or pull request you're looking at in your terminal.

Click the toolbar button, or press ⌘I (Ctrl+I on Linux), and sesh switches to the right terminal session:

• Issues and pull requests open their git worktree. If there isn't one yet, sesh creates it.
• Any other page of a repo opens the session for your main checkout.

A small sesh icon in the corner of each repo page shows what you already have on your computer: a running session, a checkout that's ready to open, or nothing yet. Hover over it for the details.

This extension needs sesh, a free and open source terminal session manager for tmux and other multiplexers. After you install sesh, run this once so your browser can start it:

sesh browser install

Works on macOS and Linux.

Setup guide: https://www.joshmedeski.com/projects/sesh/browser-extension/
Source code: https://github.com/joshmedeski/sesh
```

## Privacy

- **Privacy policy URL:** https://www.joshmedeski.com/projects/sesh/browser-extension/#privacy
- **Remote code:** No, I am not using remote code

### Single purpose

```text
Open the GitHub repository, issue, or pull request in the current tab as a terminal session, using the sesh command line tool installed on the user's computer.
```

### Permission justifications

**activeTab**

```text
When the user clicks the toolbar button or presses its shortcut, the extension reads the current tab's URL so sesh can open the matching repository, issue, or pull request.
```

**nativeMessaging**

```text
The extension is a front end for sesh, a command line tool the user installs separately. Native messaging is how it asks sesh whether a repository is on the computer and tells it to open a session. The extension can't do anything without it.
```

**scripting**

```text
When the extension is installed or updated, it adds its own bundled content script to GitHub tabs that are already open, so the status card appears without the user having to reload them. It only injects files from the extension package.
```

**Host permission: https://github.com/\***

```text
The extension shows a status card on GitHub repository pages with the state of the user's local checkout. It uses the page's URL to identify the repository, issue, or pull request. Apart from adding the card, it doesn't read or change the page.
```

## Test instructions

```text
The extension needs the sesh command line tool on macOS or Linux.

1. Install it with "brew install sesh" (other options: https://www.joshmedeski.com/projects/sesh/installation/). It also needs tmux and zoxide.
2. Run "sesh browser install".
3. Clone https://github.com/joshmedeski/sesh, and run "zoxide add <path to the clone>".
4. Start tmux in a terminal and leave it open.
5. Visit https://github.com/joshmedeski/sesh. The sesh icon appears in the bottom-left corner. Hover over it to see the path of the clone.
6. Click the card. tmux switches to a session for the clone.

Without sesh installed, the card says "sesh not connected".
```
