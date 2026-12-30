---
title: 多路复用器
description: 在 tmux、psmux、herdr、Herdr 桌面应用或 Rex 中使用 sesh
order: 8
---

终端多路复用器可让您创建和管理多个终端会话。无论您使用哪种多路复用器，Sesh 都旨在使管理这些会话更容易。

Sesh 支持以下终端多路复用器：

- **tmux**（默认）
- **herdr**（终端界面）
- **herdr-app**（Herdr 桌面应用）
- **rex**（[Rex](https://www.superlogical.com/rex)）

默认情况下，sesh 根据运行环境选择多路复用器：在 herdr 终端界面的窗格内（设置了 `HERDR_ENV`）驱动 herdr，在 Herdr 桌面应用的终端内（设置了 `HC_TERMINAL_ID`）驱动 herdr-app，在未运行 tmux 的 Rex 终端内（设置了 `REX_BLOCK` 且未设置 `TMUX`）驱动 rex，在其他地方驱动 tmux，因此同一份配置可同时适用于所有这些环境。如需固定，请在 `sesh.toml` 中设置 `multiplexer`：

```toml
multiplexer = "herdr" # "auto"（默认）、"tmux"、"herdr"、"herdr-app" 或 "rex"
```

每个多路复用器都有各自的运行中会话图标；如需更改，请参阅[来源图标](picker.md#来源图标)。

## 兼容 tmux 的多路复用器 (psmux)

使用 tmux 后端时，您可以在 `sesh.toml` 中设置 `tmux_command`，将 sesh 配置为使用任何兼容 tmux 的多路复用器，例如 [psmux](https://github.com/psmux/psmux)：

```toml
tmux_command = "psmux"
```

这会替换 sesh 运行的所有命令（创建会话、切换、附加等）中的 `tmux` 可执行文件。所配置的多路复用器必须支持 tmux 的 CLI 接口。

## Herdr（终端界面）

Sesh 可以驱动 [herdr](https://herdr.dev) 终端界面。一个 sesh 会话对应一个 herdr 工作区（workspace），一个 sesh 窗口对应一个标签页（tab）；列出、连接、预览、启动命令、`sesh window` 和 `sesh rename` 的用法都完全相同。Sesh 通过 herdr 的 socket API 与其通信，因此需要一个正在运行的 herdr 服务（herdr 0.8.2 或更高版本）。

在 herdr 上运行时的注意事项：

- Herdr 工作区标签不要求唯一。Sesh 会连接到第一个标签匹配的工作区，并且在任何接受会话名称的地方都接受工作区 ID（例如 `wJ`）。
- `sesh list --panes` 和窗格目标（`window/pane`）仅适用于 tmux，tmuxinator 也是如此。
- 从 herdr 外部附加时，会先聚焦该工作区，然后启动 `herdr` 客户端（如果设置了 `HERDR_BIN_PATH` 则使用它，否则使用 `PATH` 中的 `herdr`）。
- 终止打开选择器的那个工作区时，选择器也会关闭，因为 herdr 会在弹出窗口所属的标签页关闭时一并关闭该弹出窗口。

## Herdr 桌面应用

Sesh 也可以驱动 Herdr 桌面应用（`herdr-app`）。一个 sesh 会话对应一个空间（space），一个 sesh 窗口对应一个标签页（tab）；列出、连接、预览、启动命令、`sesh window` 和 `sesh rename` 的用法都完全相同。Sesh 不使用 socket，而是调用应用的命令行工具：用 `herdr-app ls` 和 `herdr-app do` 管理空间和标签页，用 herdr-core 的 `hc send` 和 `hc read` 向终端输入和预览终端。两者都需要在 `PATH` 中，并且应用窗口必须处于打开状态。

在桌面应用上运行时的注意事项：

- 空间名称不要求唯一。Sesh 会连接到第一个名称匹配的空间，并且在任何接受会话名称的地方都接受空间 ID。
- `sesh list --panes` 和窗格目标（`window/pane`）仅适用于 tmux，tmuxinator 也是如此。
- 从应用外部连接时，会选中该空间并将窗口置于前台；没有可附加的终端。
- 如需以弹窗形式打开 `sesh picker`，请在用 `hc run --bg` 启动的终端中运行它，并在 mod 中用覆盖层显示该终端（`openOverlay({ layout: { type: "block", content: { terminal } } })`）；选择器退出时覆盖层会自动关闭。

## Rex

Sesh 可以驱动 [Rex](https://www.superlogical.com/rex)。一个 sesh 会话对应一个 Rex 会话；列出、连接、预览、启动命令、`sesh last`、`sesh rename` 以及在选择器中关闭会话的用法都完全相同。Sesh 使用 `rex` 命令行工具，它需要在 `PATH` 中。

> [!IMPORTANT]
> 在 Rex 中使用 sesh 之前，请先在 Rex 设置的“通用”中开启 **Remote Control（远程控制）**。Sesh 通过请求 Rex 应用显示目标会话来切换会话，而未开启远程控制时应用会拒绝该请求。此时 sesh 仍会创建会话，但不会切换过去，并报错：
>
> ```
> Error: Rex.app is not accepting actions. Turn on Remote Control in its Settings under General.
> ```
>
> 如果是从选择器弹窗中连接，这条错误会随弹窗一起消失，看起来就像 Rex 跳回了你原来所在的会话。

在 Rex 上运行时的注意事项：

- `sesh list --panes`、窗格目标（`window/pane`）、`sesh window`、`[[window]]` 配置以及 tmuxinator 仅适用于 tmux。
- `sesh last` 会回到你在当前会话之前所在的会话。Rex 不提供会话最近一次显示的时间，因此 sesh 会记录自己执行的切换。如果你只通过 Rex 自带的侧边栏或快捷键访问过某个会话，`sesh last` 可能会跳过它。

### 其他机器上的会话

Sesh 可以列出并连接 `rex hosts` 中每台机器上的会话，而不仅限于本机。此功能默认关闭：

```toml
[rex]
all_hosts = true
```

远程会话显示为 `<会话>@<主机>`（例如 `api@Mini`）。它们与本地会话一起按 Rex 应用最近一次显示的时间排序，因此 `sesh last` 可以在机器之间跳转。连接时 sesh 会请求 Rex 应用显示该远程会话，所以应用也需要已连接到该主机。2 秒内无法连接的主机不会出现在列表中。

> [!NOTE]
> 每台远程机器也需要配置好 sesh，因为当前显示的是该机器上的会话时，[Rex 插件](#rex-插件)运行的是该主机自己的 sesh。在每台主机上安装最新版本的 sesh，并确保它在登录 shell 的 `PATH` 中。如需从该主机跳转到你的其他机器，还要在其 `sesh.toml` 中设置 `all_hosts = true`，并把这些机器加入它的 `rex hosts`。你正在使用的机器上需要 Rex Server 1.0.2 或更高版本。插件本身只需安装在这台机器上，但在主机上也运行 `sesh rex install` 可以保持该主机的缓存最新，并让这些操作在 Rex for iOS 中可用。

### Rex 插件

sesh 自带一个 Rex 插件，它的选择器在终端弹窗中打开 sesh TUI，也可以实验性地改为在 Rex 自带的命令面板中打开。它还能用 `sesh last` 跳回上一个会话等，并保持缓存最新。用以下命令安装：

```sh
sesh rex install
```

它会在 Rex 的 `init.lua` 旁边写入一个小型加载器 `sesh.lua`，并在 `init.lua` 末尾添加以下带有建议快捷键的 `setup` 调用：

```lua
require("sesh").setup({
  keys = {
    picker = "cmd+k",
    worktree_picker = "cmd+shift+k",
    url = "cmd+o",
    last = "cmd+l",
    root = "cmd+9",
    scripts = "cmd+r",
    browse = "cmd+i",
  },
})
```

它会先展示改动并询问确认（`--yes` 跳过询问），会跟随符号链接，并把改动前的 `init.lua` 备份为 `init.lua.bak`。然后运行 `rex config check`，检查失败时恢复原文件，最后运行 `rex config reload`。`init.lua` 的位置依次是 `$REX_CONFIG`、`$XDG_CONFIG_HOME/rex/init.lua`、`~/.config/rex/init.lua`。`sesh rex uninstall` 会删除该 `setup` 调用和加载器。

每次加载配置时，加载器都会运行 `sesh rex lua`，它会输出内置在 sesh 二进制文件中的插件，因此插件始终与已安装的 sesh 版本一致。升级 sesh 后运行 `rex config reload` 即可。再次运行 `sesh rex install` 会更新加载器，但不会改动已有的 `require("sesh")` 调用以及你在其中设置的选项。

| Action | `keys` 名称 | 作用 |
| --- | --- | --- |
| `sesh_picker` | `picker` | 从 `sesh list` 中选择会话并连接。在 `"ui"` 模式下，输入列表中没有的路径时，会相对当前窗格连接到该路径。 |
| `sesh_worktree_picker` | `worktree_picker` | 从当前窗格所在仓库的 worktree 中选择一个，并运行 `sesh worktree connect`。 |
| `sesh_url` | `url` | 选择当前窗格中的一个链接并打开。窗格中没有链接时显示提示。 |
| `sesh_last` | `last` | 运行 `sesh last`。 |
| `sesh_root` | `root` | 连接到当前窗格 git 根目录对应的会话。 |
| `sesh_scripts` | `scripts` | 从当前会话的脚本中选择一个，并用 `sesh scripts run` 运行。会话中没有脚本时显示提示。 |
| `sesh_browse` | `browse` | 用 `sesh worktree browse` 打开当前窗格所在 worktree 对应的 issue 或 pull request。窗格不在 worktree 中时显示提示。 |
| `sesh_kill` | `kill` | 在命令面板中列出运行中的会话，并终止你选择的会话。列表会保持打开，方便继续终止其他会话。 |

插件只绑定 `keys` 中列出的快捷键，你可以修改或删除其中任意一个。`cmd+k` 会替换 Rex 自带的 Change Session。这些 action 名称是稳定的，因此也可以在 `init.lua` 的任意位置用 `rex.bind` 绑定它们，或用 `rex do sesh_picker` 运行。

`sesh_picker` 接受可选的 `source` 参数，会传给 `sesh list --source`，因此可以让某个快捷键只显示一个来源：

```lua
rex.bind("cmd+e", "sesh_picker", { source = "running" })
rex.bind("cmd+shift+r", "sesh_picker", { source = "zoxide" })
```

`keys.scripts_run` 把快捷键直接绑定到项目脚本，在当前会话中运行 `sesh scripts run`，不经过选择器。值可以是脚本名，也可以是脚本名加参数的列表。每一项对应一个 `sesh_scripts_run_<name>_<flags>` action，例如 `sesh_scripts_run_build_split`：

```lua
require("sesh").setup({
  keys = {
    scripts_run = {
      ["cmd+b"] = "build",
      ["cmd+shift+b"] = { "build", "--split" },
      ["cmd+d"] = { "dev", "--window", "--keep" },
      ["cmd+h"] = { "hud", popup = { 0.1, 0.1, 0.8, 0.8 } },
    },
  },
})
```

未传 `--split`、`--window` 或 `--keep` 时，脚本在哪里运行、运行后是否保持打开，由 `sesh.toml` 中的 [`[scripts]`](commands.md#运行项目脚本) 决定。

`popup` 则改为在 Rex 弹窗中通过 `sesh scripts run --foreground` 运行脚本。它的值就是弹窗的 `bounds`，即以窗口比例表示的 `{ x, y, width, height }`，因此 `{ 0.1, 0.1, 0.8, 0.8 }` 会居中并占满窗口的 80%。脚本退出时弹窗随之关闭；当前会话没有该脚本时，会显示提示而不是打开弹窗。

每个选择器有两种模式。`"terminal"` 是默认值，在由 `bounds` 定位的弹窗中打开 sesh TUI（`sesh picker`、`sesh worktree picker`、`sesh url`、`sesh scripts picker`），带有预览和 TUI 的快捷键。`"ui"` 是实验性的，使用 Rex 的命令面板。顶层的 `mode` 设置所有选择器，选择器自己的 `mode` 会覆盖它：

```lua
require("sesh").setup({
  mode = "ui",
  worktree_picker = { mode = "terminal" },
  scripts = { mode = "terminal", bounds = { 0.2, 0.3, 0.6, 0.4 }, args = { "--window" } },
})
```

`"ui"` 模式缺少 TUI 的部分功能。命令面板的宽度是固定的且无法调整，因此较长的行（例如 worktree 标题）会被截断，`bounds` 也不起作用。输入别名不会像 [`alias_auto_connect`](sessions.md#会话别名) 那样自动连接。没有预览，TUI 的快捷键中也只支持 <kbd>ctrl+x</kbd>。使用其他模式名会在加载配置时报错。

在 `"ui"` 会话选择器中按 <kbd>ctrl+x</kbd> 会切换到运行中的会话列表，此时按 <kbd>enter</kbd> 会直接终止高亮的会话，不再确认。再按一次 <kbd>ctrl+x</kbd> 返回，按 <kbd>esc</kbd> 关闭。Rex 不会告诉插件当前高亮的是哪一行，因此无法在第一个列表中直接终止会话。该快捷键只在命令面板打开时有效，需要 Rex for Mac 1.0.1 或更高版本。可以用 `picker = { kill_key = "ctrl+d" }` 更换快捷键，或设为 `false` 将其关闭。

`args` 为每种模式运行的命令添加参数，并替换该模式的默认参数：

| 选择器 | `"ui"` 运行 | `"terminal"` 运行 | `bounds` 默认值 |
| --- | --- | --- | --- |
| `picker` | `sesh list --json`（默认 `--hide-attached --hide-duplicates`） | `sesh picker`（默认 `--hide-attached --hide-duplicates --preview`） | `{ 0.05, 0.05, 0.9, 0.9 }` |
| `worktree_picker` | `sesh worktree list --json` | `sesh worktree picker` | `{ 0, 0, 1, 1 }` |
| `url` | `sesh url --list` | `sesh url` 及事先运行的 `--list` 检查 | `{ 0.25, 0.1, 0.5, 0.8 }` |
| `scripts` | `sesh scripts run` | `sesh scripts picker` | `{ 0.2, 0.3, 0.6, 0.4 }` |

`bounds` 以窗口比例 `{ x, y, 宽, 高 }` 指定弹窗位置。在 `url.args` 中设置 `{ "--history", "2000" }` 会在两种模式下都搜索回滚记录，在 `scripts.args` 中设置 `{ "--window" }` 会在两种模式下都在新窗口中运行脚本。

- `cache` 默认开启，会保持一个 `rex do` 脚本在后台运行，在会话被创建、关闭、重命名或切换时调用 `sesh cache refresh`（参见[缓存多路复用器会话](configuration.md#缓存多路复用器会话)）。设为 `false` 可跳过。
- `bin` 是 sesh 的路径。默认情况下，加载器先使用 `$SESH_BIN`，然后依次查找 `/opt/homebrew/bin`、`/usr/local/bin`、`~/go/bin`、`~/.local/bin`、Nix profile 和 mise shims 中的第一个 `sesh`。Rex 运行命令时不会使用你 shell 的 `PATH`。

加载器也位于本仓库的 `rex/lua/sesh/init.lua`，因此可以用 Rex 插件管理器加载它，而不必运行 `sesh rex install`。对于 [Amber](https://github.com/rawnly/amber)，使用 `{ "joshmedeski/sesh", main = "sesh", opts = { ... } }`。仍然需要安装 sesh 二进制文件。

切换会话需要开启 **Remote Control**（见上文）。
