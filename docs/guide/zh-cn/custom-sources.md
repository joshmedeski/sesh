---
title: 自定义来源
description: 通过任意 shell 命令列出并连接会话，并附有配方
order: 7
---

来源就是一条列出会话名称的 shell 命令，外加连接其中某个会话的方式。用 `[[source]]` 块添加您自己的来源，它们就会出现在 `sesh list`、`sesh picker`、`sesh list --json` 以及基于它们的所有 fzf 或 tmux 绑定中，`sesh connect <name>` 也能启动它们。

```toml
[[source]]
name = "devbox"
list_command = "grep '^Host ' ~/.ssh/config | awk '{print $2}'"
startup_command = "ssh {}"

[icons.devbox]
icon = "󰒋"
color = "cyan"
```

| 字段 | 必填 | 含义 |
|---|---|---|
| `name` | 是 | 来源名称，用于 `--source`、`sort_order`、`default_sources`、`[icons.<name>]`、`{source}` 和 `sesh list --json`。不能是 `running`、`pane`、`config`、`zoxide`、`tmux` 或 `tmux-pane`。 |
| `list_command` | 是 | 一条 shell 命令，其输出列出会话。 |
| `connect_command` | 否 | 创建会话的 shell 命令。`{}` 会被替换为会话名称。sesh 随后会切换到该会话：命令输出最后一行所指的会话，否则为 `{}`。 |
| `startup_command` | 否 | 在 `connect_command` 为空时使用。sesh 创建会话并在其中运行此命令，与 `[[session]]` 的启动命令相同。`{}` 是会话名称。 |
| `preview_command` | 否 | 一个 shell 命令，`sesh preview` 和选择器会为该来源的会话显示其输出。`{}` 为会话名称。如果同名会话正在运行，则改为预览它的窗格。 |
| `mux` | 否 | 仅在此[多路复用器](multiplexers.md)下启用该来源：`tmux`、`herdr`、`herdr-app` 或 `rex`。为空表示全部启用。 |

`{}` 会以 shell 引号形式替换，因此包含空格或引号的名称仍然是一个参数。

**列出。** `list_command` 通过您的 `$SHELL` 运行。输出的每个非空行都是一个会话名称。如果输出是一个 JSON 对象数组，则每个对象是一行：`name` 必填，`path` 可选（会展开 `~`），其他键会被忽略。重复列出的名称保留第一个。命令失败、未安装或运行超过 5 秒时，该来源不列出任何内容并记录一条警告；它永远不会导致 `sesh list` 失败。

**连接。** 设置了 `connect_command` 时，sesh 会运行它，然后切换到该会话，使用 `-b` / `--background` 时则留在原处。该命令必须创建一个会话，并且不能附加到它。如果它输出的最后一行是一个正在运行的会话名称，sesh 会切换到该会话，因此命令可以自行决定会话名称（参见下方的 Rex 主机配方）。否则会话名称必须恰好为 `{}`；如果两者都不存在，`sesh connect` 会失败。没有 `connect_command` 时，sesh 会在该行的 `path`（没有时为您的主目录）中创建会话并在其中运行 `startup_command`，适用于任何多路复用器。如果同名会话已在运行，sesh 会切换过去。来源会话优先于同名的 `[[session]]` 块或目录；当两个来源列出同一名称时，配置顺序中靠前的来源优先。

**选择来源。** `sesh list` 和 `sesh picker` 上的 `--source <name>` 只显示该来源，可以重复使用，也可以与 `-t`、`-c` 和 `-z` 组合。不带来源参数时，列表显示 `running`、`config`、内置来源、按配置顺序排列的每个 `[[source]]`，然后是 `zoxide`。设置 `default_sources` 可以更改这个列表；未包含在其中的来源仍可通过 `--source` 列出，`sesh connect` 也仍能找到它：

```toml
default_sources = ["running", "config", "devbox", "zoxide"]
```

来源行按 `sort_order` 排序；当存在同名的运行中会话时，`-d` / `--hide-duplicates` 会隐藏它们；它们会与 zoxide 一起保存在[缓存](configuration.md#缓存)中。没有 `[icons]` 条目时，它们使用一个共享的默认图标。

导入的文件中的 `[[source]]` 块也会被合并，因此一个配方可以放在单独的文件中：`import = ["~/.config/sesh/sources.toml"]`。

## Tmuxinator

Sesh 内置了一个来源：您的 [tmuxinator](https://github.com/tmuxinator/tmuxinator) 项目。当 `tmuxinator` 位于 `PATH` 中且 sesh 驱动 tmux 时会列出它们，无需任何配置：

```sh
sesh list                      # 项目与其他所有内容一起列出
sesh list --source tmuxinator  # 仅列出 tmuxinator 项目
sesh picker --source tmuxinator
sesh connect dotfiles          # 启动 dotfiles 项目，如果已在运行则切换过去
```

它等同于下面这个 `[[source]]`，而名为 `tmuxinator` 的 `[[source]]` 会替换它：

```toml
[[source]]
name = "tmuxinator"
mux = "tmux"
list_command = "tmuxinator list -n | tail -n +2"
connect_command = "tmuxinator start --no-attach --name {} {}"
```

`-T` 在 `sesh list` 和 `sesh picker` 上仍然可用，作为 `--source tmuxinator` 的隐藏别名。在 `sesh connect` 上它已弃用且不起任何作用，因为不加它也会按名称匹配项目。`[default_session]` 和 `[[session]]` 中的 `tmuxinator` 与 `tmuxp` 字段同样已弃用。其中只有 `[[session]]` 里的 `tmuxinator` 真正起过作用：它会把值输入到新会话中，与 `startup_command` 相同。请改为按名称连接到该项目。

## 配方

### tmuxifier

tmuxifier 会自行切换到会话，且无法跳过附加，因此只能在 tmux 内部使用。每个布局中 `initialize_session` 的名称必须与布局文件名一致，因为 sesh 在加载后会按该名称查找会话。

```toml
[[source]]
name = "tmuxifier"
mux = "tmux"
list_command = "tmuxifier list-sessions"
connect_command = "tmuxifier load-session {}"
```

### SSH 主机

为 `~/.ssh/config` 中的每个主机创建一个会话，打开时建立 SSH 连接，并用 `ssh -G` 预览该主机的设置。它会列出 `Host` 行上的每个别名，跳过 `*.internal`、`!bastion` 这类通配和否定模式，并跟随 `Include` 行（包括嵌套的）。它是一个 awk 程序，因此无论您的 `$SHELL` 是什么都能工作：

```toml
[[source]]
name = "ssh"
list_command = '''cd ~/.ssh && awk '
  function scan(file,   line, f, n, i, k, cmd, inc) {
    while ((getline line < file) > 0) {
      n = split(line, f); k = tolower(f[1])
      if (k == "host") for (i = 2; i <= n; i++) { if (f[i] !~ /[*?!]/) print f[i] }
      else if (k == "include") for (i = 2; i <= n; i++) {
        cmd = "ls -dp " f[i] " 2>/dev/null"
        while ((cmd | getline inc) > 0) if (inc !~ /\/$/) scan(inc)
        close(cmd)
      }
    }
    close(file)
  }
  BEGIN { scan("config") }
' '''
startup_command = "ssh {}"
preview_command = "ssh -G {}"
```

### Tailscale 机器

为您 tailnet 中每台在线的机器创建一个会话，打开时建立 SSH 连接：

```toml
[[source]]
name = "tailscale"
list_command = "tailscale status --json | jq -r '(.Peer // {})[] | select(.Online) | .DNSName | split(\".\")[0]'"
startup_command = "ssh {}"
```

### Rex 主机

为 `rex hosts` 中的每台机器显示一行。选择一行会在该机器上新建一个会话（与 Rex 自带的 New Session 相同）并切换过去。Rex 会为会话分配一个随机标签，因此两次选择同一主机会打开第二个会话。命令输出的最后一行 `<label>@<host>` 就是 sesh 要切换到的会话，而 `all_hosts = true` 让 sesh 能看到它。该命令在 `sh` 下运行，因此无论您的 `$SHELL` 是什么都能工作：

```toml
[rex]
all_hosts = true

[[source]]
name = "rex-hosts"
mux = "rex"
list_command = "rex hosts --json | jq -r '.hosts[].host.label'"
connect_command = '''env SESH_REX_HOST={} sh -c '
  id=$(rex -S "$SESH_REX_HOST" new) || exit 1
  label=$(rex -S "$SESH_REX_HOST" session inspect "$id" --json | jq -er .label) || exit 1
  printf "%s@%s\n" "$label" "$SESH_REX_HOST"
' '''
```

### Kubernetes 上下文

为每个 kubeconfig 上下文创建一个会话，并在其中打开 [k9s](https://k9scli.io)：

```toml
[[source]]
name = "k8s"
list_command = "kubectl config get-contexts -o name"
startup_command = "k9s --context {}"
```

### 另一种 tmuxinator 项目列表

用您自己的命令替换内置来源，例如直接读取项目文件：

```toml
[[source]]
name = "tmuxinator"
mux = "tmux"
list_command = "ls ~/.config/tmuxinator | sed 's/\\.yml$//'"
connect_command = "tmuxinator start --no-attach --name {} {}"
```

### 项目文件夹

为 `~/code` 中的每个目录创建一个会话，无需等 zoxide 记住它们。输出 JSON 为每个会话指定其目录。会话会在该目录中启动，预览也会显示它：

```toml
[[source]]
name = "projects"
list_command = "find ~/code -mindepth 1 -maxdepth 1 -type d | jq -R '{name: (split(\"/\") | last), path: .}' | jq -s ."
startup_command = "nvim"
```

### Neovim 会话

为每个用 `:mksession ~/.local/share/nvim/session/<name>.vim` 保存的文件创建一个会话，打开时恢复它：

```toml
[[source]]
name = "nvim"
list_command = "ls ~/.local/share/nvim/session | sed 's/\\.vim$//'"
startup_command = "nvim -S ~/.local/share/nvim/session/{}.vim"
```

### 每个来源一个 fzf 绑定

只用一个来源重新加载列表：

```sh
--bind 'ctrl-s:change-prompt(󰒋  )+reload(sesh list --source devbox --icons)'
```

欢迎提交拉取请求，在这里分享您的配方。
