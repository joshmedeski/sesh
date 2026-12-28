---
title: 会话配置
description: 在 sesh.toml 中定义启动命令、别名、窗口、窗格和通配符
order: 5
---

## 默认会话

可以配置默认会话以在连接到会话时运行命令。这对于运行开发服务器或启动 tmux 插件很有用。

此外，您可以定义一个在预览会话目录时运行的预览命令。这对于使用 [eza](https://github.com/eza-community/eza) 或 [lsd](https://github.com/lsd-rs/lsd) 等工具显示文件很方便。

注意：`{}` 将自动替换为会话的路径。

```toml
[default_session]
startup_command = "nvim -c ':Telescope find_files'"
preview_command = "eza --all --git --icons --color=always {}"
```

若要在项目有 README 时预览它，没有时列出目录内容，可以用 [glow](https://github.com/charmbracelet/glow) 渲染 README，并回退到 `ls`：

```toml
[default_session]
preview_command = "glow -s dark {}/README.md 2>/dev/null || ls {}"
```

如果要在特定会话上禁用默认启动命令，可以设置 `disable_startup_command = true`。

## 会话配置

启动命令是在创建会话时运行的命令。它对于为给定项目设置环境非常有用。例如，您可能希望运行 `npm run dev` 来自动启动开发服务器。

**注意：** 如果使用 `--command/-c` 标志，则不会运行启动脚本。

我喜欢在会话启动时使用一个打开 nvim 的命令。

您还可以定义一个预览命令，以使用 [bat](https://github.com/sharkdp/bat) 或您选择的任何其他文件预览器显示特定文件的内容。

```toml
[[session]]
name = "Downloads 📥"
path = "~/Downloads"
startup_command = "ls"

[[session]]
name = "tmux config"
path = "~/c/dotfiles/.config/tmux"
startup_command = "nvim tmux.conf"
preview_command = "bat --color=always ~/c/dotfiles/.config/tmux/tmux.conf"
```

会话还可以设置 `icon` 来替换它在选择器中的来源图标 —— 请参阅 [自定义图标](picker.md#自定义图标)。

会话还可以设置 `scripts` 来覆盖 `sesh scripts` 检测到的脚本 —— 请参阅 [运行项目脚本](commands.md#运行项目脚本)。

## 会话别名

模糊匹配很适合发现会话，但 `wp` 的首个结果会随着会话的增减而变化，因此肌肉记忆始终难以形成。别名为会话提供一个简短、固定、始终可靠的名称：

```toml
[[session]]
name = "wallpaper"
path = "~/c/wallpaper"
alias = "wp"
alias_auto_connect = true

[[session]]
name = "dotfiles"
path = "~/.config"
alias = "dot"
```

别名必须唯一（不区分大小写）—— 如果两个会话使用了相同的别名，sesh 会在启动时报错。

在命令行中，`sesh connect wp` 的行为与 `sesh connect wallpaper` 完全相同。在选择器中，带别名的会话会显示一个标签，便于发现：

```
>  wp wallpaper
   dot dotfiles
   my-project
```

精确输入别名会解析到该会话且仅此一个，不论模糊匹配会如何排序 —— 关键就在于结果永远不会变化：

```
filter: wp

>  wp wallpaper
```

任何未精确匹配别名的输入都照常进行模糊匹配，因此 `w` 和 `wpx` 的行为与其他查询一样。即使别名对应的会话不在当前列表中，别名也能解析 —— 例如您运行的是 `sesh picker --tmux` 而该会话尚未启动。

当 `alias_auto_connect = true` 时，输入完整别名会立即连接 —— 无需按 <kbd>Enter</kbd>。这是按会话选择开启的，因为它只对您经常跳转的少数几个会话才有价值。

允许共享前缀的别名（`w` 和 `wp`）。`[picker] alias_auto_connect_delay`（默认 `150ms`）是自动连接触发前的宽限时间，留出时间输入较长的那个。如果您打字较慢可以调高它，或将其设为 `"0s"`，在别名完整输入的瞬间立即触发。

如需在单次调用中继续输入超出别名的内容，请使用 `--no-alias-auto` 运行选择器。

### 浏览别名

以 `/` 作为第一个字符输入时，选择器会只显示带别名的会话，这样即使您不记得快捷方式，也能从“我记得给它设置过快捷方式”直接找到会话：

```
filter: /

>  wp  wallpaper
   dot dotfiles
   tc  tmux config
```

接下来的输入会进一步缩小范围，先按前缀匹配别名（`/t` 找到 `tc`），然后回退到会话名称（`/config` 也能找到 `tc`，因为别名优先，而名称可以在任意位置匹配）。会话未运行的别名同样会显示。

在此模式下输入完整的别名会立即连接，无论是否设置了 `alias_auto_connect` —— 输入 `/` 即表示接下来输入的是要跳转的快捷方式。`alias_auto_connect_delay` 依然适用，因此 `/w` 还有机会变成 `/wp`，`--no-alias-auto` 也依然会阻止自动连接。

只有位于开头的 `/` 才生效，因此 `code/app` 会正常筛选。但以路径 *开头* 的查询 —— `/Users/you/code` —— 会进入别名模式，因此如果您习惯这样筛选，请选择其他前缀符号：

```toml
[picker]
alias_filter_prefix = "@"   # 或设为 "" 以关闭此模式
```

## 路径替换

如果要在启动或预览命令中使用所选会话的路径，可以使用 `{}` 占位符。  
在运行命令时，它将被替换为会话的路径。

一个使用示例是以下内容，其中 `tmuxinator` default_project 使用路径作为键/值对，使用 [ERB 语法](https://github.com/tmuxinator/tmuxinator?tab=readme-ov-file#erb)：

```toml
[default_session]
startup_command = "tmuxinator start default_project path={}"
preview_command = "eza --all --git --icons --color=always {}"
```

## 多个窗口

如果您希望会话有多个窗口，可以在配置中定义窗口。然后，您可以在会话中使用这些窗口布局。这些窗口可以根据需要重用多次，并且可以向每个会话添加任意数量的窗口。

注意：如果您没有在窗口中指定路径，它将使用会话的路径。

```toml
[[session]]
name = "Downloads 📥"
path = "~/Downloads"
startup_command = "ls"

[[session]]
name = "tmux config"
path = "~/c/dotfiles/.config/tmux"
startup_command = "nvim tmux.conf"
preview_command = "bat --color=always ~/c/dotfiles/.config/tmux/tmux.conf"
windows = [ "git" ]

[[window]]
name = "git"
startup_script = "git pull"
```

### 窗格

窗口可以拆分为多个窗格。使用 `[[pane]]` 定义每个窗格，并在窗口的 `panes` 中按名称引用。窗口自身的窗格运行 `startup_script` 并始终位于第一个；列出的窗格按顺序排列在其后，在窗口的路径中启动，并运行各自的 `startup_command`。

```toml
[[session]]
name = "my app"
path = "~/c/my-app"
windows = [ "dev" ]

[[window]]
name = "dev"
startup_script = "nvim"
panes = [ "server", "tests" ]
layout = "main-vertical"

[[pane]]
name = "server"
startup_command = "npm run dev"

[[pane]]
name = "tests"
startup_command = "npm test -- --watch"
focus = true
```

| 字段 | 描述 |
|-------|-------------|
| `[[window]]` `panes` | 要拆分到窗口中的 `[[pane]]` 名称，按顺序排列 |
| `[[window]]` `layout` | 应用于窗口的 tmux 布局：`main-vertical`、`main-horizontal`、`tiled`、`even-horizontal`、`even-vertical`，或自定义布局字符串 |
| `[[window]]` `zoom` | 创建窗格后缩放（全屏）获得焦点的窗格 |
| `[[pane]]` `name` | 在窗口的 `panes` 中使用的名称 |
| `[[pane]]` `startup_command` | 在窗格中运行的命令 |
| `[[pane]]` `focus` | 激活此窗格，而不是窗口自身的窗格 |
| `[[pane]]` `zoom` | 缩放（全屏）此窗格，同时也会使其获得焦点 |

第一个设置了 `focus` 或 `zoom` 的窗格生效，且缩放的窗格优先于 `focus` 和窗口的 `zoom`。窗格可以在多个窗口中重用。

会话的第一个窗口可以在 `[[session]]`、`[[wildcard]]` 或 `[default_session]` 中使用相同的 `panes`、`layout` 和 `zoom`。其 `startup_command` 在窗口自身的窗格中运行。按 `[[session]]`、`[[wildcard]]`、`[default_session]` 的顺序，第一个设置了 `panes` 或 `layout` 的配置生效，并一同使用其 `zoom`。设置了 `disable_startup_command` 的会话不会继承 `[default_session]` 的窗格。

```toml
[[session]]
name = "my app"
path = "~/c/my-app"
startup_command = "nvim"
panes = [ "server" ]
layout = "main-vertical"
```

如果某个窗口、窗格或布局无法创建，sesh 会在此停止，在 tmux 状态栏中显示该错误，并且 `sesh connect` 以非零状态退出。

## 通配符配置

通配符配置让您可以定义适用于所有匹配 glob 模式的目录的会话设置，而无需为每个项目创建一个 `[[session]]` 条目。当某个目录下的所有项目都应使用相同的启动命令时，这非常有用。

```toml
[[wildcard]]
pattern = "~/projects/*"
startup_command = "nvim"

[[wildcard]]
pattern = "~/work/*"
startup_command = "make dev"
preview_command = "ls -la"

[[wildcard]]
pattern = "~/repos/**"
startup_command = "git status"
```

当您运行 `sesh connect ~/projects/myapp` 时，sesh 会将该路径与您的通配符模式进行匹配，并自动创建以目录命名（使用 git 远程或文件夹名称）的会话，运行配置的启动命令，并将该路径添加到 zoxide。

可用字段：

| 字段 | 描述 |
|-------|-------------|
| `pattern` | 匹配目录的 glob 模式（例如 `~/projects/*`） |
| `startup_command` | 创建会话时运行的命令（支持用 `{}` 表示路径） |
| `preview_command` | 预览会话时运行的命令 |
| `disable_startup_command` | 设为 `true` 以禁止运行启动命令 |
| `windows` | 要使用的窗口布局（`[[window]]` 配置中的窗口名称数组） |
| `panes`、`layout`、`zoom` | 会话第一个窗口的窗格 —— 请参阅 [窗格](#窗格) |
| `icon` | 匹配的会话在选择器中显示的图标 —— 请参阅 [自定义图标](picker.md#自定义图标) |

**注意：** 模式使用 Go 的 `filepath.Match` 语法，支持 `*`（任意序列）、`?`（单个字符）和 `[...]`（字符类）。您也可以在模式末尾使用 `/**` 进行递归匹配 —— `~/projects/**` 匹配 `~/projects/foo`、`~/projects/foo/bar` 以及任何更深层的嵌套。单个 `*` 只匹配一层：`~/projects/*` 匹配 `~/projects/foo`，但不匹配 `~/projects/foo/bar`。显式的 `[[session]]` 配置始终优先于通配符匹配。如果有多个通配符匹配，配置中排在最前的优先。
