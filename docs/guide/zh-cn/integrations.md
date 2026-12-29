---
title: 集成
description: 在浏览器、Raycast、Ulauncher、Walker 和编码 agent 中使用 sesh
order: 11
---

## Raycast 扩展

适用于 [Raycast](https://www.raycast.com/) 的 [sesh 配套扩展](https://www.raycast.com/joshmedeski/sesh) 使在终端外使用 sesh 变得容易。

请记住以下限制：

- 在使用扩展之前，tmux 必须正在运行
- 扩展会缓存几秒钟的结果，因此可能不总是最新的

<a title="Install sesh Raycast Extension" href="https://www.raycast.com/joshmedeski/sesh"><img src="https://www.raycast.com/joshmedeski/sesh/install_button@2x.png?v=1.1" height="64" alt="" style="height: 64px;"></a>

## 浏览器扩展

sesh 扩展会打开您正在查看的仓库、issue 或 pull request。点击工具栏按钮，或按 `⌘I`（Linux 上为 `Ctrl+I`），sesh 就会切换到相应的会话：

- **issue 和 pull request** 会打开对应的 worktree；如果不存在，会先创建它。这需要为仓库配置 `[[worktree]]` 块；如果没有配置，sesh 会改为打开仓库。
- **仓库的其他页面** 会打开主检出目录的会话。

它支持 macOS 和 Linux 上的 Chrome、Chromium、Brave、Edge、Vivaldi 和 Helium，以及 macOS 上的 Arc 和 Ardia。

sesh 通过 git 远程仓库查找检出目录，查找范围包括 `[[worktree]]` 配置块、您访问过的目录以及正在运行的会话。如果配置中有该检出目录的 `[[session]]`，则会打开它。issue 和 pull request 支持的 GitHub 和 GitLab URL 与 [`sesh worktree connect`](worktrees.md) 相同。

该扩展尚未上架 Chrome 应用商店，因此请从 sesh 仓库的检出目录构建（需要 [pnpm](https://pnpm.io)）：

```sh
just ext-build
sesh browser install
```

然后打开 `chrome://extensions`，启用 **Developer mode**，选择 **Load unpacked**，并选中 `extension` 文件夹。在 Ardia 中，请改用 **Settings › Profiles › Extensions** 下的 **Load Unpacked Extension**。

浏览器会为每个配置文件单独保存扩展，因此请在每个要使用它的配置文件中分别加载。`sesh browser install` 一次即可覆盖浏览器的所有配置文件。

`sesh browser install` 会在找到的每个浏览器中注册 sesh，使浏览器能够启动它。浏览器只在处理点击时运行 sesh，不会有常驻进程，也不会打开端口。移动 sesh 或更改 `PATH` 后，请重新运行该命令。

在 GitHub 仓库的每个页面上，底部的状态栏会显示浏览器能否连接到 sesh，以及您是否有该仓库或 worktree。sesh 会在页面加载时以及您返回该标签页时查询，不会更改您电脑上的任何内容。点击状态栏中的按钮即可打开仓库或 worktree；如果还没有 worktree，则会创建它。

工具栏按钮上的徽标会显示结果：`✓` 表示会话已打开，`!` 表示出错。将鼠标悬停在按钮上可查看错误信息。

需要在 `sesh.toml` 中设置的选项：

- `terminal`，让 sesh 能将您的终端置于最前面（macOS）
- `multiplexer`，如果您使用的不是 tmux。浏览器在终端之外启动 sesh，因此 `auto` 总是选择 tmux

要更改快捷键，请打开 `chrome://extensions/shortcuts`。在 Ardia 中，也可以通过 **Settings › Shortcuts** 下的 **Extension commands** 进入该页面。扩展启用时，它的快捷键会取代网页自身的快捷键，例如 GitHub 评论框中用于斜体的 `⌘I`。

## Ulauncher 扩展

对于使用 [Ulauncher](https://ulauncher.io/) 的 Linux 用户，有两个扩展可以在终端外使用 sesh：

- [Sesh Session Manager](https://ext.ulauncher.io/-/github-jacostag-sesh-ulauncher)
- [SESHion Manager](https://ext.ulauncher.io/-/github-mrinfinidy-seshion-manager)

以下是 Sesh Session Manager 需要注意的限制：

- 在使用扩展之前，tmux 必须正在运行

## Walker 启动器用法 (Linux)

直接在 `$XDG_CONFIG_HOME/config.toml` 上创建一个动作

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

### 对于 dmenu 模式，您可以使用：

#### Fish shell:

set ssession $(sesh l -t -T -d -H | walker -d -f -k -p "Sesh sessions"); sesh cn --switch $ssession

#### Bash/Zsh:

ssession=$(sesh l -t -T -d -H | walker -d -f -k -p "Sesh sessions"); sesh cn --switch $ssession

##### 对于 dmenu 启动器，请将 walker -dfk 替换为 dmenu 或 rofi)

## Agent skill

Sesh 附带一个 [agent skill](https://agentskills.io)，教会编码 agent 通过 sesh 开始工作，而不是直接调用 `tmux new-session`、`tmux new-window` 和 `tmux send-keys`。安装了它的 agent 会根据工作是否属于已打开的内容来选择会话或窗口，在 tmux、zoxide、配置和自定义来源之间解析名称和目录，复用已在运行的内容而不是重复创建，并且在工作只是后台步骤时让您留在原处。

使用 [`skills`](https://github.com/vercel-labs/skills) CLI 安装：

```sh
# 全局安装，适用于所有项目
npx skills add joshmedeski/sesh -g

# 或仅安装到当前项目
npx skills add joshmedeski/sesh
```

它适用于 Claude Code、Codex、Cursor、OpenCode 以及 [数十种其他 agent](https://github.com/vercel-labs/skills#supported-agents) —— `skills add` 会询问要安装到哪些 agent，也可以通过 `-a claude-code` 指定。

该 skill 位于 [`skills/sesh/SKILL.md`](https://github.com/joshmedeski/sesh/blob/main/skills/sesh/SKILL.md)，并与 CLI 一起进行版本管理，因此 `npx skills update sesh` 会获取更新。如果想手动安装，请将该文件复制或符号链接到 `~/.claude/skills/sesh/SKILL.md`（或您的 agent 对应的 skills 目录）。
