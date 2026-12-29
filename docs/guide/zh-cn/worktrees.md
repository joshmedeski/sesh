---
title: Worktree
description: 连接到 GitHub issue 或 pull request 对应的 git worktree 或 jj 工作区
order: 6
---

`sesh worktree connect <number>` 会将 GitHub issue 或 pull request 对应的 git worktree
作为 tmux 会话连接，如果 worktree 尚不存在则先创建它 —— 与 `sesh connect` 相同的“创建或附加”约定。
使用 `[[worktree]]` 块配置每个仓库：

```toml
# macOS：从 tmux 外部连接后激活此终端应用
terminal = "wezterm"

[[worktree]]
repo = "nutiliti/nutiliti"          # GitHub org/repo
path = "~/c/nu"                      # 本地仓库根目录
worktree_dir = "w"                   # worktree 存放位置（相对于 path，或绝对路径）；默认 ".wk"
branch_template = "jam/{number}-1"   # {number} 为 issue/PR 编号；默认 "{number}"
base_branch = "origin/main"          # 新 worktree 基于此分支创建；默认 "origin/main"
fetch = true                         # 创建前执行 git fetch；默认 true
create_command = "pnpm i"            # 仅在创建 worktree 的那次连接时运行一次
startup_command = "nu_setup"         # 连接到已存在的 worktree 时运行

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

用法：

```bash
sesh worktree connect 2345                       # 从当前目录检测仓库，连接到 issue/PR 2345 的 worktree
sesh worktree connect 2345 --repo joshmedeski/sesh   # 显式指定仓库（无需当前目录）
sesh worktree connect 2345 --pr                  # 强制使用 pull request 路径
sesh worktree connect 2345 --switch              # 切换（而非附加）—— 用于在 tmux 外部调用
sesh worktree connect 2345 -c 'claude'          # 运行 claude（冷启动时替换 startup_command；会话已运行时在新窗口中运行）
sesh worktree connect 2345 --background         # 创建但不附加或切换客户端
sesh worktree connect https://github.com/nutiliti/nutiliti/issues/2345   # URL 可以代替编号
sesh worktree connect --clipboard                # 从剪贴板读取引用（编号或 URL）
```

大多数标志也有短格式：`--repo`/`-r`、`--pr`/`-p`、`--switch`/`-s`、`--command`/`-c`、`--clipboard`/`-l`。

冷启动时，`--command` 会替换会话配置的 `startup_command`（以及 `default_session.startup_command`），
只打开一个运行该命令的窗口——与 `sesh connect -c` 一致。如果 worktree 是刚创建的且配置了 `create_command`，
则会先运行 `create_command`，然后在同一个窗口中运行 `--command`。当会话已在运行时，`--command` 会在一个以其程序命名的
新建窗口中运行，因此再次运行绝不会把输入敲进已在运行的窗口。配合 `--background` 可以连续启动多个
worktree，而不离开当前位置。

`sesh` 通过 `gh` 自动检测 `<number>` 是 issue 还是 PR。对于您自己的 PR，它会解析其关闭的 issue
（回退到 PR 标题或正文中第一个 `#N` 引用）；对于他人的 PR，它会创建一个分离的 worktree 并运行 `gh pr checkout`。

如果 issue URL 对应的 worktree 已存在，`sesh` 会直接连接，不访问 GitHub，也不执行 fetch。您自己的 PR 也是如此：
`sesh` 会将 PR 解析到的 issue 记住 24 小时，浏览器扩展会在您每次打开 PR 页面时刷新它。

在 tmux 外部使用 `--switch` 调用时，`sesh` 会将活动的 tmux 客户端切换到新会话，并（在 macOS 上）激活 `terminal` 应用。

## 所有仓库的默认值

`[default_worktree]` 用于设置 `[[worktree]]` 块中未填写的选项：

```toml
[default_worktree]
worktree_dir = "w"
branch_template = "{number}"
```

它支持 `worktree_dir`、`branch_template`、`fetch`、`startup_command`、`create_command` 和 `icon`。
块中的值始终优先。此处的 `worktree_dir` 必须位于仓库内部，因为共用文件夹会混淆编号相同的 issue；
如需绝对路径，请在块中设置。与 `[default_session]` 一样，它只从主配置文件读取，不从导入的文件读取。

未设置 `icon` 的块会先使用 `path` 相同的 `[[session]]` 的图标，因此每个仓库的图标只需设置一次。
如果没有，则使用 `[default_worktree]` 的图标。

更改 `worktree_dir` 不会移动已有的 worktree，`sesh` 也不会再找到旧文件夹中的 worktree。

## Jujutsu (jj) 仓库

当 `path` 包含 `.jj` 目录（仅 jj 或共置仓库）时，`sesh worktree` 会创建 jj workspace 而不是 git worktree：

- 对于 issue，运行 `jj workspace add --name <number> -r <base_branch>`，然后在新的工作副本提交上创建一个按
  `branch_template` 命名的 bookmark。提交时请使用 `jj bookmark set` 移动它。
- git 形式的 `base_branch`（`origin/main`）会被转换为 `main@origin`；包含 `@` 或 `(` 的值
  （`main@origin`、`trunk()`）会作为 revset 原样使用。
- 对于他人的 PR，使用 `jj git fetch --branch` 获取 PR 分支并在其上添加 workspace。来自 fork 的 PR
  会先添加一个以 fork 所有者命名的远程仓库。重新连接时会再次获取并在更新后的 head 上运行 `jj new`。
- `sesh worktree browse --pr` 按 bookmark 名称查找 PR，找不到时回退到 workspace 的 PR 编号。

## `create_command` 与 `startup_command`

两者互斥，运行哪一个取决于本次连接是否创建了 worktree：

| | 本次连接创建了 worktree | worktree 已存在 |
|---|---|---|
| `create_command` | 运行 | — |
| `startup_command` | — | 运行 |

`create_command` 是新 worktree 所需的一次性设置 —— `pnpm i`、生成 `.env`、生成客户端代码 ——
如果每次重新连接都执行就是浪费。`startup_command` 是每次回到 worktree 时想要执行的操作，
例如打开编辑器。创建时有意不运行 `startup_command`，因此创建时只会执行 `create_command`；
如果两者都需要，请将它们串联：`create_command = "pnpm i && nvim"`。

无论哪种情况，命令只会在 **tmux 会话** 是新建时发送，因此重新附加到仍然存活的会话不会运行任何命令。

## 从浏览器连接到 worktree（macOS）

配置 `[browser]` 后，`sesh worktree connect --browser` 会读取浏览器当前标签页的 URL，
提取 GitHub `org/repo` 和 issue/PR 编号，然后连接到对应的 worktree —— 无需输入编号，也无需位于仓库中。

```toml
[browser]
application = "Helium"
# url_command = "URL of active tab of front window"  # 可选；Safari 使用 "URL of current tab of front window"
```

```bash
# 在最前面的标签页打开 github.com/joshmedeski/sesh/issues/409 时：
sesh worktree connect --browser   # 或：sesh wt c -b
```

URL 中的 `org/repo`（或 GitLab 的 `group/project`）会按 `repo` 和主机与您的 `[[worktree]]` 条目匹配。
未设置 `host` 的条目默认使用 `github.com`（设置 `forge = "gitlab"` 时为 `gitlab.com`），因此自托管实例需要设置 `host`。
支持 GitHub 的 `/issues/N` 和 `/pull/N` 以及 GitLab 的 `/-/issues/N` 和 `/-/merge_requests/N`
URL，包括自定义主机。仅限 macOS。

在其他平台上，您可以复制浏览器 URL，然后将其作为位置参数粘贴，或使用 `--clipboard` 标志。

## 从剪贴板连接到 worktree

`--clipboard`（`-l`）改为从系统剪贴板读取 issue/PR 引用，并接受 URL 或纯编号：

```bash
sesh worktree connect --clipboard   # 或：sesh wt c -l
```

与 `--browser` 一样，URL 引用的 `org/repo` 会按 `repo` 与您的 `[[worktree]]` 条目匹配，
`--repo` 会覆盖它。

在 Linux 上，`--clipboard` 在 Wayland 下通过 `wl-paste`（来自 `wl-clipboard`）读取，
在 X11 下回退到 `xclip` 或 `xsel`；请安装其中之一。在没有剪贴板的会话中 —— 无头服务器，
或没有 `DISPLAY` 的 SSH tmux —— `--clipboard` 会报错。

## 在浏览器中打开 worktree 的 issue 或 PR

`sesh worktree browse` 方向相反：从您当前聚焦的会话出发，打开该 worktree 所属的 issue。
在 tmux 或 Rex 内部它使用调用所在的会话；从外部（Leader Key 或 Raycast 绑定）调用时，它使用 sesh 解析出的客户端上的会话。

```bash
sesh worktree browse           # 打开 https://github.com/<repo>/issues/<n>
sesh worktree browse --pr      # 打开该 worktree 分支对应的 PR（通过 gh）
sesh worktree browse --print   # 打印 URL 而不是打开它
```

设置了 `[browser].application` 时（macOS），URL 会在该应用中打开，否则在系统默认浏览器中打开。
当编号是 PR 时，GitHub 会将 `/issues/<n>` 重定向到 `/pull/<n>`，因此他人 PR 的检出无需 `--pr` 也能正常工作。

在 Rex 中，[插件](multiplexers.md#rex-插件)将它绑定到 <kbd>cmd+i</kbd>。

## 列出 worktree 及其 issue 标题

`sesh worktree list` 会显示某个仓库的所有 worktree，并在编号旁边显示 issue 标题，
让您一眼就能区分 `409` 和 `411`：

```bash
sesh worktree list --path ~/c/nu/w          # 或：sesh wt ls --path ~/c/nu/w
sesh worktree list --repo nutiliti/nutiliti # 改为按名称选择仓库
sesh worktree list                          # 从当前目录检测仓库
sesh worktree list --json                   # 机器可读的输出
sesh worktree list --refresh                # 忽略缓存，重新获取所有标题
```

```
89   Tmuxifier Support
409  Add git worktree support: `sesh worktree create <number>`
411  Add Windows and psmux compatibility
```

`--path` 和 `--repo` 是选择同一个 `[[worktree]]` 块的两种方式。只有以数字命名的目录才被视为
worktree，这正是 `sesh worktree connect` 创建的目录。

标题缓存在 `$XDG_CACHE_HOME/sesh/github-issues.v1.json`（回退到 `~/.cache/sesh`），
因此列出通常是即时的。只有新的或超过 24 小时 TTL 的编号才需要发起请求，并且它们会通过一次批量
GraphQL 查询获取，而不是每个 worktree 调用一次 `gh`。如果刷新失败 —— 离线、被限流 ——
仍会显示缓存的标题，而不会让列出失败。

`--refresh` 会重新获取所有标题和状态，不论缓存是否新鲜，适用于自上次列出以来标题被编辑或 issue 被关闭的情况，
并将获取的结果写回缓存。缓存本身随时可丢弃：删除该文件与执行一次 `--refresh` 效果相同。

## 交互式选择 worktree

`sesh worktree picker` 将同样的列表放入选择器中，并连接到您选择的项。每一行显示 issue 编号、
按状态着色的徽章以及标题：

```bash
sesh worktree picker                          # 或：sesh wt p
sesh worktree picker --repo nutiliti/nutiliti # 按名称选择仓库
sesh worktree picker --path ~/c/nu/w          # 或按 worktree 根目录选择
sesh worktree picker --query 409              # 预填筛选内容
sesh worktree picker --icons                  # 胶囊形徽章（需要 nerd font）
sesh worktree picker --switch                 # 切换，用于在 tmux 外部调用
sesh worktree picker --refresh                # 打开时重新获取标题
```

```
>  89   OPEN    Tmuxifier Support
  409   MERGED  Add git worktree support: `sesh worktree connect <number>`
  411   CLOSED  Add Windows and psmux compatibility
  412
```

徽章遵循 GitHub 自己的配色 —— 绿色表示 open，紫色表示 merged，红色表示 closed。
issue 无法解析的 worktree（已删除，或该编号从来不是 issue）只显示编号。

启用 `show_icons`（或 `--icons`）后，徽章会用 nerd font 半圆修饰成胶囊形 —— `OPEN` ——
而不是用填充空格形成方角。两种形式宽度相同，因此标题始终对齐。

输入时会同时按编号和标题筛选，因此 `409`、`worktree support` 和 `409 worktree` 都能找到同一行。
`enter` 连接，`esc` 不连接直接退出，`ctrl+j`/`ctrl+k` 移动 —— 与会话选择器的按键相同。

选择器会先显示缓存的标题，然后在已显示的行背后重新获取：自上次列出以来被重命名或关闭的 issue
会在选择器打开片刻后自动更正，无需您手动请求。在此期间各行始终可用 —— 您的查询和所在的行都会保留 ——
而且由于这次刷新并非您主动请求，失败时会被静默忽略，保留缓存的标题。

`ctrl+r` 可随时请求同样的重新获取，并且由于是您主动请求的，失败时会报告。`--refresh` 则在打开时、
绘制第一行之前执行，是获取相同标题的较慢方式。

连接通过 `sesh worktree connect` 完成，因此选中的 worktree 会进入该命令本会创建的同一个会话，
包括执行 `startup_command`。

## 用 GitHub issue 标题丰富会话名称

`sesh` 可以重命名会话，使其包含分支对应的 GitHub issue 标题，例如
`400-status` → `400-status — warm the status cache`。它从分支名称中解析 issue 编号，
并使用 `gh` CLI（必须已安装并完成认证）进行查询。

添加一个可选的 tmux 钩子，使每个新会话都在后台被丰富：

```tmux
set-hook -g session-created 'run-shell -b "sesh rename --enrich"'
```

当分支没有可解析的 issue 时，该命令不执行任何操作（会话保留其普通名称），并且它会自我修复：
切换到没有 issue 的分支会将会话重命名回其基本名称。重新连接到该目录会附加到已丰富的会话，
而不是创建重复的会话。
