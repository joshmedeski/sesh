---
title: 配置
description: 设置 sesh.toml、编辑器自动补全、命名、排序和缓存
order: 10
---

您可以通过在 `$XDG_CONFIG_HOME/sesh` 或 `$HOME/.config/sesh` 目录中创建 `sesh.toml` 文件来配置 sesh。

```sh
mkdir -p ~/.config/sesh && touch ~/.config/sesh/sesh.toml
```

## 自定义配置路径

您可以使用 `--config`（或 `-C`）标志指定自定义配置文件路径。这对于 NixOS 包装器、维护独立的工作/私人配置或测试非常有用。

```sh
sesh -C /path/to/custom/sesh.toml list
sesh --config /path/to/custom/sesh.toml connect my-session
```

该标志适用于任何子命令。指定时，文件必须存在，否则 sesh 将返回错误。如果没有该标志，sesh 将使用默认配置路径。

## Schema（编辑器自动补全）

Sesh 为 `sesh.toml` 提供了一个 [JSON Schema](https://json-schema.org/)，可以在编辑器中启用自动补全、校验和文档提示。它适用于任何支持 [taplo](https://taplo.tamasfe.dev/) TOML 语言服务器的编辑器。

### 快速设置

将以下行添加到 `sesh.toml` 的顶部：

```toml
#:schema https://github.com/joshmedeski/sesh/raw/main/sesh.schema.json
```

就这样！Taplo 会读取该指令并自动应用 schema。

### Neovim

请确保已安装 taplo：

```sh
brew install taplo
```

如果您使用 [nvim-lspconfig](https://github.com/neovim/nvim-lspconfig)，taplo 配合上面的 `#:schema` 指令应当开箱即用。或者，您也可以直接配置 schema 关联：

```lua
require("lspconfig").taplo.setup({
  settings = {
    taplo = {
      schema = {
        associations = {
          [".*sesh\\.toml$"] = "https://github.com/joshmedeski/sesh/raw/main/sesh.schema.json",
        },
      },
    },
  },
})
```

## 黑名单

您可能希望将某些 tmux 会话列入黑名单，使其不显示在结果中。例如，您可能希望从结果中排除 `scratch` 目录。

```sh
blacklist = ["scratch"]
```

如需显示被列入黑名单的会话以便管理，请向 `sesh list` 传入 `-b`（或 `--blacklisted`）。它可以与来源标志组合使用，因此 `sesh list -b -t` 只列出被列入黑名单的运行中会话。

## 目录长度

控制会话名称使用的目录组件数量。默认为 1（仅目录的基本名称）。

```toml
dir_length = 2  # 使用最后两个目录："projects/sesh" 而不是 "sesh"
```

> [!NOTE]
> 与 [tmux-floax](https://github.com/omerxx/tmux-floax) 配合使用效果很好

## Jujutsu (jj) 仓库

Sesh 为 [Jujutsu](https://github.com/jj-vcs/jj) 仓库命名会话的方式与 git 仓库相同：打开子目录时会解析到仓库根目录，通过 `jj workspace add` 创建的工作区会以其父仓库命名。共置仓库（同时包含 `.jj` 和 `.git`）使用 git 策略。`git_namer_use_worktree_root` 和 `git_dir_length` 同样适用于 jj，工作区被视为 worktree。

`sesh clone` 默认使用 git。设置 `vcs = "jj"` 即可改用 `jj git clone`，也可以通过 `--vcs` 为单条命令指定。`--` 之后的参数会传给克隆命令：

```toml
vcs = "jj"
```

```sh
sesh clone https://github.com/joshmedeski/sesh               # 使用 vcs 配置
sesh clone --vcs git https://github.com/joshmedeski/sesh     # 强制使用 git
sesh clone --vcs jj https://github.com/joshmedeski/sesh -- --no-colocate
```

## 会话名称替换

有些目录会产生冗长、重复的会话名称 —— `~/c/dotfiles/.config` 下的所有内容都会带上整个前缀。
`name_substitution` 规则会重写用于生成名称的路径，让您可以缩短或重新标记它。

```toml
[[name_substitution]]
find = "~/c/dotfiles/.config/"
replace = ""
```

有了这条规则，连接到 `~/c/dotfiles/.config/nvim` 会创建名为 `nvim` 的会话，而不是完整路径。
对于所有基于路径的来源 —— zoxide、目录和通配符 —— 规则都会与折叠了主目录的路径（以 `~` 开头）进行匹配。
现有的 tmux 会话保留其名称；如果没有规则匹配，命名会回退到通常的 git 和目录策略，
因此添加规则永远不会改变其他任何内容的命名方式。

规则按顺序应用，每条规则都会看到前一条的结果，因此它们可以组合使用。`find` 默认按字面匹配；
设置 `regex = true` 可将其视为 [Go 正则表达式](https://pkg.go.dev/regexp/syntax)，
这样 `replace` 就可以用 `$1`、`$2` 等引用捕获组：

```toml
[[name_substitution]]
find = ".*/workspace/[0-9]+_(.*)"
replace = "ws-$1"
regex = true
```

> [!NOTE]
> 会话名称不能包含 `:`，空格会被转换为 `_`，因此 `replace` 中的这些字符会在
> 最终名称中被规范化。`.` 会被保留，但在低于 3.7 的 tmux 版本中也会被转换为 `_`。

## 排序

如果您想更改显示的会话顺序，可以在 `sesh.toml` 文件中配置 `sort_order`

```toml
sort_order = [
    "tmuxinator", # 首先显示
    "config",
    "running",
    "zoxide", # 最后显示
]
```

默认顺序是 `running`、`config`、[自定义来源](custom-sources.md)（tmuxinator 在前），然后是 `zoxide`。`sort_order` 只决定已列出来源的顺序；要更改列出哪些来源，请使用 [`default_sources`](custom-sources.md)。

`running` 是 sesh 当前驱动的[多路复用器](multiplexers.md)中此刻存在的所有会话，无论是 tmux、herdr、herdr-app 还是 rex。它取代了 `tmux` 来源名称；`tmux` 在 `sort_order`、`--icons-exclude` 中以及作为 `--tmux`（现为 `--running`、`-t`）仍然可用，但已弃用。同样，`--panes` 列出的窗格属于 `pane` 来源，`tmux-pane` 是它已弃用的别名。`sesh list --json` 和 `{source}` 格式占位符仍然报告旧名称（`tmux` 和 `tmux-pane`），因此现有集成可以继续工作。

如果您只关心特定会话类型的顺序，可以省略它们。

```toml
sort_order = [
  "config", # 结果顺序：config, running, tmuxinator, zoxide
]
```

### 将多个来源合并为一个按分数排序的组

默认情况下，每个来源都是独立的一块，因此您每天打开的配置会话仍然排在几周未访问的 zoxide 路径之下。
在 `sort_order` 中嵌套来源，即可将它们合并为一块，按 zoxide 分数从高到低排序：

```toml
sort_order = [
  "running",             # 活动会话固定在顶部
  ["config", "zoxide"],  # 合并，按 zoxide 分数排序
]
```

来自本身没有分数的来源的会话 —— 例如 `[[session]]` 块 —— 会借用 zoxide 为其路径记录的分数，
因此它们按该目录的实际访问频率排序。zoxide 从未见过的路径分数为 0，排在组的末尾。

各组仍按列出的顺序出现，平铺的 `sort_order` 行为与以往完全相同：合并是可选的。

### 组分隔线

一旦来源交错排列，仅凭位置就很难看出活动 tmux 会话与其他内容之间的边界。
`group_separator` 会在选择器中的各 `sort_order` 组之间绘制一条淡色分隔线：

```toml
[picker]
group_separator = true
```

分隔线永远不可选中，光标会直接跳过它。在筛选时它会被隐藏，因为此时结果按匹配质量重新排序，
各组不再对应连续的区间。

## 缓存

> [!WARNING]
> 此功能为实验性功能，可能无法按预期工作。

Sesh 可以缓存会话列表以加快重复调用。缓存是可选的，默认禁用。启用后，sesh 会将较慢的数据源（[自定义来源](custom-sources.md)和外部 [frecency 后端](frecency.md#自定义-frecency-后端fasdautojump-等)）的结果存储在 `$XDG_CACHE_HOME/sesh/sessions.v2.gob`（默认为 `~/.cache/sesh/sessions.v2.gob`），并使用 TTL 为 5 秒的 stale-while-revalidate 策略。内置 frecency 存储只需读取一个文件，与缓存一样快，因此始终实时列出：

- **冷启动**：缓存不存在，获取较慢的数据源并写入缓存
- **新鲜命中**（5 秒内）：使用缓存的结果
- **过期命中**（5 秒后）：使用缓存的结果，并在后台刷新缓存

缓存也会在 `sesh connect` 和 `sesh mkdir` 之后自动刷新。

```toml
cache = true
```

默认情况下，tmux 会话从不缓存。列出它们只是一次通过本地套接字的调用，只需几毫秒，因此每次列表都显示实时会话，缓存不会保存过时或为空的 tmux 会话列表。来自 `[[session]]` 块的会话以及 `--panes` 的窗格同样实时列出。数据源顺序、黑名单、`--hide-attached`、`--hide-duplicates` 和格式化的行为与未启用缓存时相同。

其他对 zoxide 或自定义来源的更改，包括通过 `sesh picker` 连接时添加的 zoxide 条目，会在下一次过期命中刷新后出现。运行 `sesh cache refresh` 可立即重新获取它们并重写缓存；缓存禁用时它不执行任何操作。无需为 `session-created` 和 `session-closed` 设置 tmux 钩子。

如需在单次运行中跳过缓存，请向 `sesh list` 或 `sesh picker` 传入 `--no-cache`。它会实时获取较慢的数据源并将其写回缓存，因此下一次使用缓存的启动也是最新的。缓存禁用时它不执行任何操作。

```sh
sesh list --no-cache
sesh picker --no-cache
```

fzf 选择器中的终止绑定（如 [tmux + fzf 绑定](shell-and-tmux.md#tmux--fzf)中的 `ctrl-d`）无需 `sesh cache refresh`：下一次 `sesh list` 会实时读取 tmux 会话。

### 缓存多路复用器会话

设置 `cache_multiplexer = true` 可同时缓存多路复用器的会话（tmux 或 rex，取决于 sesh 当前驱动的是哪一个），这样列表或选择器打开时完全不需要询问多路复用器。它仅在 `cache = true` 时生效，默认关闭。

```toml
cache = true
cache_multiplexer = true
```

此时缓存为每个多路复用器使用单独的文件，即 `sessions.v2.tmux.gob` 或 `sessions.v2.rex.gob`，与 `sessions.v2.gob` 位于同一目录。会话保持实时列表给出的顺序：最近连接的在前，当前会话标记为已连接，供 `--hide-attached` 使用。`--no-cache` 仍会实时列出它们并写回缓存。在 `sesh picker` 中终止会话会刷新缓存；窗口名称（`show_windows`）仍然实时读取。

每当会话被创建、关闭、重命名或切换时，运行 `sesh cache refresh` 以保持缓存最新。它会重新读取会话并重写缓存，并发运行会被串行化，因此一连串事件结束后磁盘上是最新的状态。没有钩子时，缓存仍会在下一次过期命中刷新时跟上。

tmux，在 `tmux.conf` 中：

```tmux
set-hook -g session-created 'run-shell -b "sesh cache refresh"'
set-hook -g session-closed 'run-shell -b "sesh cache refresh"'
set-hook -g session-renamed 'run-shell -b "sesh cache refresh"'
set-hook -g client-session-changed 'run-shell -b "sesh cache refresh"'
```

rex：[Rex 插件](multiplexers.md#rex-插件)会自动执行这些刷新。

## 列出配置

如果未提供任何标志，会话配置将默认加载（在 tmux 会话之后和 zoxide 结果之前返回）。如果要显式列出它们，可以使用 `-c` 标志。

```sh
sesh list -c
```
