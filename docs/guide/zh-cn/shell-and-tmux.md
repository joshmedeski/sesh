---
title: Shell 与 tmux 集成
description: 使用 fzf、television、gum 或 zsh 将 sesh 绑定到快捷键，并自定义列表格式
order: 2
---

一旦您的多路复用器设置好，`sesh list` 将列出您所有的会话和 zoxide 结果，而 `sesh connect {session}` 将连接到一个会话（如果尚不存在，则自动创建）。最好通过将其集成到您的 shell 和多路复用器中来使用。以下示例使用 tmux。

## fzf

将 sesh 集成到工作流中的最简单方法是使用 [fzf](https://github.com/junegunn/fzf)。您可以用它来选择要连接的会话：

```sh
sesh connect $(sesh list | fzf)
```

## tmux + fzf

为了与 tmux 集成，您可以向 tmux 配置（`tmux.conf`）添加一个绑定。例如，以下命令会将 `ctrl-a T` 绑定为以 tmux 弹出窗口的形式打开 fzf 提示（使用 `fzf-tmux`），并使用不同的命令列出活动会话（`sesh list -t`）、已配置的会话（`sesh list -c`）、zoxide 目录（`sesh list -z`）和查找目录（`fd...`）。

```sh
bind-key "T" run-shell "sesh connect \"$(
  sesh list --icons | fzf-tmux -p 80%,70% \
    --no-sort --ansi --border-label ' sesh ' --prompt '⚡  ' \
    --header '  ^a all ^t tmux ^g configs ^x zoxide ^d kill ^f find' \
    --bind 'tab:down,btab:up' \
    --bind 'ctrl-a:change-prompt(⚡  )+reload(sesh list --icons)' \
    --bind 'ctrl-t:change-prompt(🪟  )+reload(sesh list -t --icons)' \
    --bind 'ctrl-g:change-prompt(⚙️  )+reload(sesh list -c --icons)' \
    --bind 'ctrl-x:change-prompt(📁  )+reload(sesh list -z --icons)' \
    --bind 'ctrl-f:change-prompt(🔎  )+reload(fd -H -d 2 -t d -E .Trash . ~)' \
    --bind 'ctrl-d:execute(sesh kill {2..})+change-prompt(⚡  )+reload(sesh list --icons)' \
    --preview-window 'right:55%' \
    --preview 'sesh preview {}'
)\""
```

> **macOS：** 如果弹出窗口响应缓慢，请尝试将上述绑定中的 `sesh list --icons | fzf-tmux -p 80%,70% \` 替换为 `sesh list --icons | fzf --tmux 80%,70% \`。使用 fzf 内置的 tmux 弹出窗口可能会有所改善。

您可以根据需要自定义此项，有关不同选项的更多信息，请参阅 `man fzf`。

要持续刷新活动 tmux 会话的预览，请在预览命令中添加 `--watch`：

```sh
--preview 'sesh preview --watch {}'
```

监视模式只轮询活动的 tmux 会话；目录和已配置会话的预览仍然只渲染一次。默认间隔为 500 毫秒，可以通过 `--interval 100ms` 更改。

## 自定义列表格式

`--format` 让外部选择器可以控制 `sesh list` 每一行的渲染方式，而不改变默认输出。可用的占位符如下：

| 占位符 | 值 |
| --- | --- |
| `{name}` | 正常的显示名称，设置 `--icons` 时包含来源图标 |
| `{session}` | 原始会话名称 |
| `{source}` | 会话来源（`tmux`、`config`、`zoxide` 等） |
| `{path}` | 会话路径 |
| `{active_window_name}` | 活动 tmux 窗口的名称；非 tmux 会话为空 |
| `{active_window_name_prefix}` | 活动窗口名称后跟一个空格；没有时为空 |

例如，与 tmux 插件 [tmux-nerd-font-window-name](https://github.com/joshmedeski/tmux-nerd-font-window-name) 结合使用：

```sh
sesh list --icons --format '{active_window_name_prefix}{name}'
```

```text
📝 🪟 neovim-config
🤖 🪟 sesh
📁 dotfiles
```

如果要用活动窗口图标 *代替* 运行中会话的图标，同时保留 config/zoxide 等的来源图标，只需排除 `running` 来源图标：

```sh
sesh list --icons --icons-exclude running --format '{active_window_name_prefix}{name}'
```

可以直接在格式中使用 `{fg:COLOR}` 和 `{/fg}` 设定前景色范围。这样样式保留在格式中，而不是将颜色绑定到特定占位符：

```sh
sesh list --icons --icons-exclude running \
  --format '{fg:yellow}{active_window_name_prefix}{/fg}{name}'
```

颜色可以应用于行的任何部分，例如：

```sh
sesh list --format '{fg:gray}{source}{/fg} {fg:bright-cyan}{active_window_name}{/fg} {name}'
```

支持的颜色有 `black`、`red`、`green`、`yellow`、`blue`、`magenta`、`cyan`、`white` 及其 `bright-*` 变体。`gray`/`grey` 是 `bright-black` 的别名。`--no-color` 会移除格式中的颜色标记以及内置的来源图标着色。

活动窗口名称通过一次 tmux 调用实时获取，并且仅在格式使用了活动窗口名称占位符时才会获取。tmux 查询失败只会让这些占位符为空。`--format` 不能与 `--json` 一起使用。

`sesh list --json` 报告连接时实际会使用的内容：每个会话解析后的 `Icon`（与选择器显示的相同）、它的 `Alias`、`AliasAutoConnect` 和 `Tmuxp`、匹配的 `Wildcard` 模式，以及应用了 `[[wildcard]]` 和 `[default_session]` 回退后的 `StartupCommand`、`PreviewCommand`、`WindowNames` 和 `WindowConfigs`。无论是否设置了 `[picker] show_windows`，tmux 会话都包含其实时的 `TmuxWindows`（`Name`、`Index`、`Path`、`Active`）。位于 `[[worktree]]` 根目录下的会话包含 `Worktree`（`Repo`、`Number`、`Title`、`State`、`Name`、`RefType`），其中 `Title` 和 `State` 读取自 `sesh worktree list` 填充的 issue 缓存。`RefType` 报告 forge 引用类型（`"issue"` 或 `"pull_request"`），而 `Name` 以 forge 特定的形式携带 worktree 目录名：例如，GitLab 合并请求 worktree 报告 `Number: 101`、`Name: "mr-101"` 和 `RefType: "pull_request"`，而名为 `101` 的目录报告 `Name: "101"` 和 `RefType: "issue"`。其他会话均为 `null`。

任意格式化的行只是显示输出，`sesh connect` 不会将其解析回来。使用 fzf 时，请将原始会话名称保留在隐藏字段中，只显示格式化字段：

```sh
selected="$(
  sesh list --icons --format $'{session}\t{active_window_name_prefix}{name}' |
    fzf --delimiter=$'\t' --with-nth=2
)"
sesh connect "${selected%%$'\t'*}"
```

## tmux + [television](https://github.com/alexpasmantier/television)

如果您更喜欢使用 television 而不是 fzf，您可以向 tmux 配置添加一个绑定，在 tmux 弹出窗口中打开 [sesh 通道](https://alexpasmantier.github.io/television/community/channels-unix/#sesh)。

```sh
bind-key "T" display-popup -E -w 80% -h 70% -d '#{pane_current_path}' -T 'Sesh' tv sesh
```

使用 `Ctrl-s` 循环浏览源，使用 `Ctrl-d` 终止高亮的会话。

## gum + tmux

如果您更喜欢使用 [charmbracelet's gum](https://github.com/charmbracelet/gum)，那么您可以使用以下命令连接到会话：

```sh
bind-key "K" display-popup -E -w 40% "sesh connect \"$(
 sesh list -i | gum filter --limit 1 --no-sort --fuzzy --placeholder 'Pick a sesh' --height 50 --prompt='⚡'
)\""
```

**注意：** 与 fzf 相比，gum 提供的功能较少，但我发现它的匹配算法更快，并且感觉更现代。

> [!WARNING]
> 从 [gum v0.15.0](https://github.com/charmbracelet/gum/releases/tag/v0.15.0) 开始，您必须添加 `--no-strip-ansi` 才能正确显示图标。

请参阅我的视频 [排名前 4 的模糊 CLI](https://www.youtube.com/watch?v=T0O2qrOhauY)，以获取更多可与 sesh 集成的工具灵感。

## sesh 选择器

Sesh 内置了一个选择器，可以作为 tmux 弹出窗口使用：

```sh
bind-key "K" display-popup -h 90% -w 50% -E "sesh picker -i"
```

## zsh 键位绑定

如果您使用 zsh，可以将以下键位绑定添加到您的 `.zshrc` 文件中以连接到会话：

```sh
function sesh-sessions() {
  {
    exec </dev/tty
    exec <&1
    local session
    session=$(sesh list -t -c | fzf --height 40% --reverse --border-label ' sesh ' --border --prompt '⚡  ')
    zle reset-prompt > /dev/null 2>&1 || true
    [[ -z "$session" ]] && return
    sesh connect $session
  }
}

zle     -N             sesh-sessions
bindkey -M emacs '\es' sesh-sessions
bindkey -M vicmd '\es' sesh-sessions
bindkey -M viins '\es' sesh-sessions
```

将其添加到您的 `.zshrc` 后，您可以按 `Alt-s` 打开 fzf 提示以连接到会话。

## 推荐的 tmux 设置

我建议您将这些设置添加到您的 `tmux.conf` 中，以便更好地体验此插件。

```sh
bind-key x kill-pane # 跳过 "kill-pane 1? (y/n)" 提示
set -g detach-on-destroy off  # 关闭会话时不要退出 tmux
```

## 上一个

默认的 `<prefix>+L` 命令将“将附加的客户端切换回上一个会话”。但是，如果在设置了 `detach-on-destroy off` 的情况下关闭会话，则找不到上一个会话。为了解决这个问题，我有一个 `sesh last` 命令，它将始终将客户端切换到倒数第二个已附加的会话。

将以下内容添加到您的 `tmux.conf` 中以覆盖默认的 `last-session` 命令：

```sh
bind -N "last-session (via sesh) " L run-shell "sesh last"
```
