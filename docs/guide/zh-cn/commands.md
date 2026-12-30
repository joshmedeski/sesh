---
title: 命令
description: 管理窗口、创建目录、运行项目脚本、打开 URL 以及跳转到根会话
order: 3
---

## 窗口管理

`sesh window`（别名 `w`）让您可以在会话中列出、切换和创建 tmux 窗口 —— 类似于 `sesh list` 和 `sesh connect` 对会话的作用。它是一组子命令：

```sh
sesh window list      # 列出会话的窗口
sesh window connect   # 选择一个窗口，不存在时创建
```

### 列出窗口

```sh
sesh window list           # 当前附加的会话
sesh window list -t work   # 另一个会话
sesh window list -j        # 以 json 格式
```

### 按名称切换到现有窗口

```sh
sesh window connect editor
```

如果目标会话中存在名为 `editor` 的窗口，sesh 会选中它。如果不存在，sesh 会创建它。

### 在目录中创建新窗口

```sh
sesh window connect ~/projects/my-app
```

目录参数会以其基本名称（`my-app`）命名窗口，并以该目录为根目录。再次运行会选中第一次创建的窗口，而不是打开重复的窗口。

### 在窗口中运行命令

```sh
sesh window connect claude -t 'second brain' -c 'claude "summarize my notes"'
```

在 **新创建** 的窗口中，该命令会成为窗口的进程，因此命令退出时窗口也会关闭。在 **已存在** 的窗口中，命令会被输入到正在运行的程序中。如果希望每次调用都获得一个全新的窗口而不是复用名称，请传入 `--new`。

### 指定目标会话

使用 `--target` / `-t` 管理当前附加会话以外的会话中的窗口：

```sh
sesh window list -t work
sesh window connect ~/projects/my-app -t work
```

目标的解析方式与 `sesh connect` 解析会话的方式相同 —— 跨 tmux、zoxide、配置和自定义来源 —— 如果尚未运行则会启动它，且不会让您离开当前所在的会话。使用 `-b` / `--background` 创建窗口但不跳转过去；从终端外触发 sesh 时使用 `-s` / `--switch`。

> [!NOTE]
> `sesh window <name>` 和 `sesh window -s <session>` 已被 `sesh window connect <name>` 和 `sesh window list -t <session>` 取代。`--session` 仍可作为 `--target` 的已弃用别名使用，而 `-s` 在 `sesh window connect` 上现在表示 `--switch`，与 `sesh connect` 保持一致。

### fzf 集成

您可以将这两个子命令与 fzf 结合，交互式地切换窗口：

```sh
sesh window connect "$(sesh window list | fzf)"
```

或者作为 tmux 键位绑定：

```sh
bind-key "W" run-shell "sesh window connect \"$(sesh window list | fzf-tmux -p 60%,50% --prompt '🪟  ')\""
```

## 创建目录并连接

`sesh mkdir`（别名 `md`）将 `mkdir` 和 `sesh connect` 合并为一步：如果目录不存在则创建它，然后将其作为会话连接 —— 无需先 `cd` 进入，也无需等待 zoxide 收录。

```sh
sesh mkdir my-new-project
```

`<path>` 同时接受 **相对** 路径（相对于当前工作目录解析）和 **绝对** 路径，也支持用 `~` 表示主目录：

```sh
sesh mkdir my-new-project        # 相对于当前目录
sesh mkdir ~/projects/my-app     # 相对于主目录
sesh mkdir /Users/josh/dev/api   # 绝对路径
```

向 `sesh connect`、`sesh mkdir` 或 `sesh clone` 传入 `-b` / `--background`，即可创建会话而不移动客户端；命令会输出会话名，便于脚本继续使用：

```sh
sesh connect -b ~/c/api -c "npm run dev"
```

## 替换当前会话

向 `sesh connect`、`sesh mkdir`、`sesh clone`、`sesh picker`、`sesh worktree connect` 或 `sesh worktree picker` 传入 `-k` / `--kill-current`，即可在切换到新会话后结束当前所在的会话。适用于已经用完的会话，例如只是为了创建新项目而打开的 `~/Code` 会话：

```sh
sesh mkdir -k ~/Code/new-project
sesh worktree connect -k 134
```

只有在切换成功后才会结束当前会话，如果连接的就是当前所在的会话则不会结束。在会话之外没有可结束的会话，此时 `--kill-current` 只会正常连接。该选项适用于 tmux 和 Rex，且不能与 `--background` 一起使用。

如需一个替换当前会话的选择器，可以在常用的绑定旁再加一个：

```sh
bind-key "X" display-popup -E -w 40% -h 50% "sesh picker -k"
```

## 重新连接已重命名的会话

连接到某个目录时，即使您重命名过会话，sesh 也会复用该目录正在运行的会话。sesh 先按目录的常规名称查找会话，再查找目录相同的会话。如果有多个匹配，则选择最近使用的那个。`sesh worktree connect` 和浏览器扩展也是如此。

在 `sesh.toml` 中定义的会话只按名称匹配。在 Rex 和 herdr 终端界面中，会话的目录是其活动窗格当前所在的目录，因此当该窗格位于其他目录时，sesh 找不到已重命名的会话。在这两者中，sesh 还会跳过您当前所在的会话，这样在 `cd` 之后运行 `sesh connect .` 仍可启动新会话。

## 运行项目脚本

`sesh scripts` 会查找当前会话目录中的项目脚本并在其中运行。它按以下顺序查找：

1. `sesh.toml` 中与会话同名（若没有，则以会话目录为 `path`）的 `[[session]]` 的 `scripts` 表，叠加在包含该会话的仓库或 worktree 目录所属 `[[worktree]]` 块的 `scripts` 之上，同名时以会话脚本为准
2. `justfile` 中的 recipe（用 `just` 运行，跳过私有 recipe）
3. `Makefile` 中的目标（用 `make` 运行）
4. `package.json` 中的脚本，用当前文件夹或上级文件夹中最近的锁文件对应的包管理器运行（因此 monorepo 中的包会使用工作区的包管理器）：`bun`、`pnpm`、`yarn` 或 `npm`，没有锁文件时使用 `npm`
5. `sesh.toml` 中的 `[scripts.defaults]` 表，在每个会话中都可用

当多个来源有同名脚本时，按上述顺序排在前面的来源优先，因此会话 `scripts` 表中的脚本会替换检测到的同名脚本。

`[[worktree]]` 块上的脚本会跟随仓库进入每个 worktree，因此无需为每个会话重复配置：

```toml
[[worktree]]
repo = "joshmedeski/sesh"
path = "~/c/sesh"
worktree_dir = "w"
scripts = { hud = "hud --no-pages --page sesh && exit" }
```

`[scripts.defaults]` 下的脚本在每个会话中都可用，包括没有配置的会话，例如从 zoxide 打开的会话。它们在上述顺序中排在最后，因此默认的 `build` 只在项目没有自己的 `build` 时才生效：

```toml
[scripts.defaults]
git = "lazygit"
hud = "hud --no-pages --page repo && exit"
```

```sh
sesh scripts list            # 脚本名称，每行一个
sesh scripts list --json     # 每个脚本的名称、来源、命令和描述
sesh scripts picker          # 选择一个并运行
sesh scripts run build       # 按名称运行
sesh scripts run test -w -k  # 在新窗口中运行，并保持打开
```

脚本会在当前窗格旁的分屏窗格中运行，或者加上 `--window`（`-w`）在以脚本命名的新窗口中运行。无法分屏的多路复用器（如 Herdr 桌面应用）会改为打开窗口。

分屏或窗口在脚本成功时关闭，失败时保持打开，以便您查看错误。`--keep`（`-k`）则无论如何都保持打开。在 herdr 中，脚本会输入到新窗格的 shell 中，因此总是保持打开。

`--foreground`（`-f`）则在当前终端中、在会话目录下运行脚本，并等待它结束。失败时同样会暂停，因此运行它的弹窗或快捷键不会在您看到错误之前就消失。

脚本的运行位置以及是否保持打开在 `[scripts]` 中设置；`--split`（`-s`）和 `--window` 会覆盖 `target`，`--keep` 会开启保持打开：

```toml
[scripts]
target = "window"  # "split"（默认）或 "window"
keep = true        # 脚本成功后仍保持分屏或窗口打开
```

在选择器中，<kbd>enter</kbd> 上的修饰键会为本次运行翻转这些默认值：

| 按键 | 运行位置 | 输出 |
|---|---|---|
| <kbd>enter</kbd> | 默认 | 默认 |
| <kbd>ctrl+enter</kbd> | 默认 | 翻转 |
| <kbd>shift+enter</kbd> | 另一种（分屏 ↔ 窗口） | 默认 |
| <kbd>ctrl+shift+enter</kbd> | 另一种 | 翻转 |

这些按键可以在 [`[picker.keys]`](picker.md#选择器按键) 中修改，并且只有在终端上报时才能传到选择器。

额外的参数会传给脚本。以 `-` 开头的参数前要加 `--`，这样 sesh 不会把它们当作自己的标志：`sesh scripts run dev -- --port 3000` 会运行 `pnpm run dev -- --port 3000`。

在您的 `tmux.conf` 中绑定它：

```sh
bind -N "scripts (via sesh)" R display-popup -E -w 60% -h 60% "sesh scripts picker"
bind -N "build (via sesh)" b run-shell "sesh scripts run build"
bind -N "dev server (via sesh)" D run-shell "sesh scripts run dev --window --keep"
```

在 Rex 弹出层中，将 `SESH_REX_BLOCK` 设为打开弹出层的 block，这样 `--split` 会分割该 block，而不是弹出层本身。

## 打开窗格中的 URL

`sesh url` 会在选择器中列出当前 tmux 或 Rex 窗格里的所有链接，并在浏览器中打开你选中的链接。
按 Enter 打开高亮的 URL；按 Tab 可以标记多个一次性打开。传入 `--preview` 可在列表旁显示预览窗格（默认关闭），它会显示 GitHub issue
和 PR（标题、状态和正文），其他页面则以 markdown 形式显示。
sesh 会自行提取页面的主要内容；设置 `preview_command` 或安装
[defuddle](https://github.com/kepano/defuddle) 即可改用它们。
`sesh url <url>...` 会直接打开给定的 URL，不读取窗格，也不显示选择器。

除了 `http(s)`、`ftp` 和 `file` URL，它还能识别裸 `www.` 域名、IP 地址、`git@` 远程地址、
带引号的 `"org/repo"` 字符串、JS/TS `import` 包名，以及 `#1234`——它会链接到
`path` 或其 worktree 包含当前会话或窗格的 `[[worktree]]` 仓库中的 issue，否则链接到窗格所在目录的 GitHub `origin`。

在 `tmux.conf` 中将其绑定到弹出窗口：

```sh
bind -N "open URLs from the pane (via sesh)" u display-popup -E -w 80% -h 80% "sesh url"
```

单独输入 URL 的编号（`1`–`9`）会在短暂延迟后打开它。在延迟内继续输入，数字则会用于筛选列表，
因此 `123` 会找到 `…/issues/123`。设置 `number_jump = false` 可关闭此功能，
设置 `number_jump_delay` 可修改延迟（默认 `150ms`）。

`--history <lines>` 还会搜索相应行数的回滚历史。在 `sesh.toml` 中设置默认值：

```toml
[url]
history = 2000
extra_filter = "grep -oE 'JIRA-[0-9]+' | sed 's#^#https://jira.example.com/browse/#'"
preview_command = "defuddle parse {url} --markdown"
number_jump = true
number_jump_delay = "300ms"
```

## 连接到窗口或窗格

`sesh connect` 也接受确切的窗口或窗格。它会切换到所属的会话并聚焦该窗口或窗格：

```sh
sesh connect sesh:2
sesh connect --switch "$TMUX_PANE"
```

| 多路复用器 | 窗格 | 窗口 | 按位置 |
| --- | --- | --- | --- |
| tmux | `%63`（`$TMUX_PANE`） | `@4` | `session:window` 或 `session:window.pane` |
| Rex | `block:<id>`（`$REX_BLOCK`） | `window:<id>` | `session:window` |
| herdr | `w1:p2` | `w1:t2` | `session:tab` |
| herdr-app | `t7`（`$HC_TERMINAL_ID`）或 `p12` | 标签页 ID | `session:tab` |

打开或关闭其他窗格时，ID 仍指向同一个窗格，因此适合在窗格中运行、稍后再返回该窗格的脚本，例如可点击的通知。在 Rex 上请使用完整的 ID。如果窗口或窗格已不存在，sesh 会报错退出且不会创建任何内容，因此您可以回退到会话：

```sh
sesh connect --switch "$REX_BLOCK" || sesh connect --switch my-session
```

如果会话、配置条目或目录与窗口或窗格同名，则前者优先。

## 连接到根目录

在嵌套会话中工作时，您可能希望连接到 git worktree 或 git 存储库的根会话。为此，您可以将 `--root` 标志与 `sesh connect` 命令一起使用。

我建议将此添加到您的 `tmux.conf` 中：

```sh
bind -N "switch to root session (via sesh) " 9 run-shell "sesh connect --root $(pwd)"
```

## 按根目录筛选

如果要按活动项目的根目录筛选搜索，可以使用 `sesh root` 命令修改您的选择器：

```sh
bind-key "R" display-popup -E -w 40% "sesh connect \"$(
  sesh list -i -H | gum filter --value \"$(sesh root)\" --limit 1 --fuzzy --no-sort --placeholder 'Pick a sesh' --prompt='⚡'
)\""
```

我已将其绑定到 `<prefix>+R`，因此我可以使用备用绑定。

**注意：** 这仅在您位于 git worktree 或 git 存储库中时才有效。目前，git worktree 需要一个 `.bare` 文件夹。
