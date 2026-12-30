---
title: 选择器 TUI
description: 配置内置选择器及其按键、图标和预览窗格
order: 4
---

选择器 TUI 可以通过一些选项进行配置，以自定义其行为，这个选择器是外部模糊选择器的一个有用替代品。该表以前叫 `[tui]`。该名称已弃用，未来版本可能会移除，但在没有 `[picker]` 时仍然有效。

```toml
[picker]
prompt = "> "
placeholder = "Filter sessions... "
show_icons = false
show_windows = false
group_separator = false
show_worktree_titles = false
window_name_format = "#{window_name}"
alias_auto_connect_delay = "150ms"
alias_filter_prefix = "/"
preview = false
preview_width = 60
preview_min_width = 100
preview_border = "line"
```

当 `show_windows = true` 时，每一行还会在会话名称之后以暗色列出该会话中的窗口名称。放不下的窗口名称会汇总为 `+N`：

```
>  sesh editor server logs
   dotfiles nvim shell
   my-project code server db +2
   scratch
```

窗口名称仅用于显示：选中某一行仍然只返回会话名称，输入窗口名称也不会匹配到它所属的会话。活动 tmux 会话的窗口名称通过一次 tmux 调用获取，因此无论您有多少会话，该选项的开销都相同。

`window_name_format` 接受任何 tmux 格式。tmux 会解析条件表达式、回退变量和 `#()` 命令。例如，以下格式在存在窗格标题时使用窗格标题，否则使用窗口名称：

```toml
window_name_format = "#{?#{pane_title},#{pane_title},#{window_name}}"
```

`alias_auto_connect_delay` 和 `alias_filter_prefix` 用于调整别名 —— 请参阅 [会话别名](sessions.md#会话别名)。

## 选择器按键

`[picker.keys]` 可以重新绑定所有 sesh 选择器的按键。每个操作接受一个按键列表，替换其默认按键，空列表则取消绑定。绑定到某个操作的按键会从默认拥有它的操作中移除。

```toml
[picker.keys]
accept = ["enter"]
cancel = ["esc", "ctrl+c"]
up = ["up", "ctrl+k", "ctrl+p"]
down = ["down", "ctrl+j", "ctrl+n"]
half_page_up = ["ctrl+u"]
half_page_down = ["ctrl+d"]
mark = ["tab"]                      # 在允许的选择器中标记多行
kill = ["ctrl+x"]
preview = ["ctrl+o"]
keep = ["ctrl+enter"]               # 仅用于 sesh scripts picker
swap = ["shift+enter"]              # 仅用于 sesh scripts picker
swap_keep = ["ctrl+shift+enter"]    # 仅用于 sesh scripts picker
```

带修饰键的 `enter`（如 `shift+enter`）只有在终端上报时才能传到选择器。Rex 和 kitty 会上报；tmux 需要 `set -s extended-keys on`。

## 图标

图标默认关闭，因为内置图标需要 [Nerd Font](https://www.nerdfonts.com)。想让选择器的显示更丰富，请安装一款 Nerd Font，将其设为终端字体，然后启用 `show_icons`：

```toml
[picker]
show_icons = true
```

之后每一行都会显示一个表示会话来源的图标：运行中的会话、config、zoxide、tmuxinator 或自定义来源。没有 Nerd Font 时，这些图标会显示为空白或方框。如果不想安装，也可以启用 `show_icons` 并用 emoji 替换它们：通过[自定义图标](#自定义图标)按会话设置，或通过[来源图标](#来源图标)按来源设置。

如果只想在某一次运行中显示图标，请向 `sesh picker` 传递 `--icons`（`-i`）。

## 自定义图标

来源图标表示会话是在哪里找到的，而不是它是什么，因此 `[[session]]` 和 `[[wildcard]]` 块可以指定自己的图标。它可以是任意字符串：emoji 或 Nerd Font 字形。

```toml
[[session]]
name = "sesh"
path = "~/c/sesh"
icon = "🚀"

[[session]]
name = "notes"
path = "~/second-brain"
icon = "📓"

[[wildcard]]
pattern = "~/c/work/*"
icon = "🏠"
```

```
> 🚀 sesh
  📓 notes
  🏠 work-api
```

最具体的匹配优先：先是精确的 `[[session]]` 名称，然后是它的 `path` —— 因此 zoxide 以派生名称列出的同一目录也会获得该图标 —— 最后是 `[[wildcard]]` 模式。如果有多个模式匹配，配置中排在最前的优先，与 `startup_command` 的规则相同。没有自定义图标的条目保留其来源图标，`icon = ""` 视为未设置。

自定义图标不加样式渲染：emoji 自带颜色，nerd font 字形使用默认前景色。图标列会按您配置的最宽图标进行填充，因此某一行的双宽 emoji 不会让其名称与其他行错位。

如果某个图标仍然偏移一列，请在其后添加一个空格：

```toml
[[session]]
name = "update"
path = "~/c/update"
icon = "⬆️ "   # 注意末尾的空格
```

各终端对 emoji 宽度的判断不一致，而 TUI 无法查询您的终端采用了哪种方式。带有变体选择符的 emoji —— `⬆️` 是 `U+2B06` 加 `U+FE0F`，`🖼️` 和 `🖥️` 也是如此 —— 按两个单元格计算，但 WezTerm 等终端只用一个单元格绘制，导致该行变短。末尾的空格会计入该行，但不计入列宽，因此可以修正这一个图标而不影响其他内容。

这仅适用于选择器。`sesh list --icons` 保留来源图标，因为解析其输出的脚本和外部选择器会裁剪已知宽度的图标 —— 请参阅 [#246](https://github.com/joshmedeski/sesh/issues/246)。当 `show_icons = false` 时，自定义图标也会被完全隐藏。

## 来源图标

来源图标本身可以在 `[icons]` 下按来源更改。每一项可以设置 `icon`、`color` 或两者；未设置的部分保留内置值。

| 键 | 用于 | 默认图标 | 默认颜色 |
|---|---|---|---|
| `tmux` | 在 tmux 上运行的会话 | `` | `blue` |
| `herdr` | 在 herdr 终端 UI 上运行的会话 | `󰳆` | `blue` |
| `herdr-app` | 在 Herdr 桌面应用上运行的会话 | `󰳆` | `blue` |
| `rex` | 在 Rex 上运行的会话，包括其他 `rex hosts` | `󰘳` | `magenta` |
| `config` | `[[session]]` 条目 | `` | `bright-black` |
| `zoxide` | zoxide 目录 | `` | `cyan` |
| `tmuxinator` | tmuxinator 项目 | `` | `yellow` |
| `pane` | `sesh list --panes` 条目 | `` | `green` |
| `<name>` | 同名 [`[[source]]`](custom-sources.md) 的行 | `` | `white` |

正在运行的会话使用 sesh 当前驱动的[多路复用器](multiplexers.md)对应的图标，因此在 Rex 上应修改 `rex`，而不是 `tmux`。如果您在多个多路复用器之间切换，请分别设置：

```toml
[icons]
tmux = { icon = "🪟", color = "magenta" }
herdr = { icon = "🐑" }
herdr-app = { icon = "🐑", color = "green" }
rex = { icon = "🦖", color = "bright-magenta" }
zoxide = { icon = "📁" }
config = { color = "bright-yellow" }
```

`color` 可以是 `black`、`red`、`green`、`yellow`、`blue`、`magenta`、`cyan`、`white` 或某个 `bright-*` 变体，具体色调由您的终端主题决定。未知的来源或颜色会在加载配置时报错。

与按会话设置的图标不同，来源图标同时适用于 `sesh list --icons` 和选择器，`sesh connect` 会将其去除。只要图标中不含空格，按第一个空格拆分的脚本（fzf 的 `{2..}`）就能继续工作。在选择器中，`[[session]]`、`[[wildcard]]` 或 `[[worktree]]` 的图标仍然优先于来源图标。

## 匹配分隔符

默认情况下，筛选条件中的空格只匹配空格，因此 `my app` 找不到 `my-app`。启用 `separator_aware` 后，空格、`-`、`_`、`/` 和 `\` 会被视为同一个字符：

```toml
separator_aware = true
```

这是顶层设置，因此请将其放在 `sesh.toml` 中第一个表之前，而不是 `[picker]` 下。如果只想在某一次运行中启用，请向 `sesh picker` 传递 `--separator-aware`（`-s`）；传递 `--separator-aware=false` 则会关闭它。

## 以筛选条件启动

`--query`（`-q`）会在打开选择器时预先填好筛选内容，这对于将列表限定在部分会话的 tmux 键位绑定非常方便：

```sh
bind-key "P" display-popup -h 90% -w 50% -E "sesh picker -q work/"
```

查询内容的效果与您手动输入完全相同，因此会话加载后列表会立即被缩小，按退格键又会放宽。前缀符号同样有效 —— `-q '#'` 会直接进入 [按编号跳转](#按编号跳转)，`-q /` 会进入 [别名模式](sessions.md#会话别名)。

只匹配到一个会话的查询不会自动连接；选择器会打开并高亮该行，等待您按 <kbd>enter</kbd>。在开启 `alias_auto_connect` 时完整拼出别名的查询也不会自动连接 —— 自动连接只奖励真正手动输入的情况，因此脚本化的 `--query` 永远不会连接到您没有看到的地方。

此选项仅对单次调用有效，没有对应的 `[picker]` 配置：默认查询会在每次启动时悄悄隐藏会话。

## 按编号跳转

以 `#` 作为第一个字符输入时，各行会被编号，下一个数字将变成跳转 —— 这是无需阅读名称就能到达前几个会话的最快方式：

```
filter: #

> 1 sesh
  2 dotfiles
  3 my-project
```

按 <kbd>3</kbd> 会立即连接到 `my-project`。只有 `1`–`9` 可以跳转，并且只有前九行会被编号。

编号跟随可见列表，因此在前缀符号后输入的内容会先缩小列表，再对剩余项重新编号 —— `#a` 然后按 <kbd>2</kbd> 会跳转到 `a` 的第二个匹配项。如果该位置没有对应的行，数字不会执行任何操作，也不会被当作筛选内容。

只有位于开头的 `#` 才生效，因此 `feat#123` 会正常筛选。如果您配置了 `alias_filter_prefix = "#"`，别名模式优先，此模式将无法使用。

## 移除一行

<kbd>ctrl+x</kbd> 会移除高亮的行，具体含义取决于该行的来源：活动的 tmux 会话会被终止，zoxide 条目会从 frecency 后端中删除。无论哪种情况，都会先弹出确认对话框。

您删除或重命名的目录会一直出现在选择器中，直到 zoxide 得知此事，因此在 zoxide 行上按 <kbd>ctrl+x</kbd> 可以在您发现它的地方直接清理：

```
╭────────────────────────────────────────────────────────╮
│                                                        │
│    Do you want to remove this directory from zoxide?   │
│                                                        │
│                    ~/c/some-old-project                │
│                                                        │
│                      Yes      No                       │
│                                                        │
╰────────────────────────────────────────────────────────╯
```

在 tmux 行上，它会运行 `tmux kill-session`，这相当于内置启动器版本的 [fzf 设置](shell-and-tmux.md#fzf) 中的 <kbd>ctrl+d</kbd> 绑定：

```
╭────────────────────────────────────────────────────────╮
│                                                        │
│          Do you want to kill this tmux session?        │
│                                                        │
│                       my-project                       │
│                                                        │
│                      Yes      No                       │
│                                                        │
╰────────────────────────────────────────────────────────╯
```

<kbd>y</kbd> 或 <kbd>enter</kbd> 确认，<kbd>n</kbd>、<kbd>q</kbd> 或 <kbd>esc</kbd> 取消，<kbd>←</kbd>/<kbd>→</kbd> 或 <kbd>tab</kbd> 在按钮之间移动。对话框打开期间输入的任何内容都不会进入筛选框，因此无论确认与否，列表都保持原样。

只有 tmux 和 zoxide 行可以被移除 —— `[[session]]` 块或 tmuxinator 项目这类自定义来源行描述的是可能存在的会话，移除它们需要编辑文件，因此 <kbd>ctrl+x</kbd> 会给出提示且不执行任何操作。只有在命令真正成功后该行才会消失；如果后端拒绝执行，会报告错误并保留该行。

允许终止您当前附加的会话：tmux 会将您的客户端移到另一个会话，如果这是最后一个会话则退出。选择器也会随之关闭，因为它就运行在那里。

zoxide 移除会从内置 frecency 存储中删除该目录，或运行您设置的 `remove_command` —— 请参阅 [自定义 frecency 后端](frecency.md#自定义-frecency-后端fasdautojump-等)。当 `cache = true` 时，移除 zoxide 条目之后还会重写缓存，因此下次启动时不会再列出刚刚移除的内容。终止 tmux 会话无需重写，因为 tmux 会话不会被缓存。

## 预览窗格

当 `preview = true` 时，高亮的会话会在列表旁边预览，输出与 `sesh preview` 完全相同 —— 活动 tmux 窗格通过 `capture-pane` 显示，已配置的会话使用您的 `preview_command`，其他情况则显示目录列表：

```
> sesh                │ $ eza --icons
  dotfiles            │  README.md    main.go
  my-project          │  picker/      previewer/
```

该窗格默认关闭，可随时按 `ctrl+o` 切换。

`preview_width` 是保证分配给窗格的终端宽度百分比。会话列表最多 60 列，因此在宽终端上超出该上限的部分都会在此比例之外额外分给预览；在窄终端上，列表永远不会被压缩到 40 列以下。

`preview_border` 选择两个窗格之间的分隔线：`line`（默认）、`thick`、`double`，或 `none` 表示完全没有分隔线。关闭后，分隔线所占的列会让给预览文本：

```toml
[picker]
preview_border = "none"
```

```
> sesh                 $ eza --icons
  dotfiles              README.md    main.go
  my-project            picker/      previewer/
```

`preview_min_width`（默认 `100`）是允许分栏的最窄终端宽度。低于该宽度时选择器只渲染列表，窗口有足够空间后窗格会自动恢复 —— 在小型 tmux 弹出窗口中很方便。预览命令在光标移动时于后台运行，因此慢速命令永远不会阻塞列表，失败的命令会在窗格中报告，而不会导致选择器崩溃。
