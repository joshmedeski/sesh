<p align="center">
  <img src="sesh-hero.jpg" alt="双手在键盘上打字，绿色闪电从每个指尖射入按键" />
</p>

<h1 align="center">Sesh，智能多路复用器会话管理器</h1>

<p align="center">
  <a href="https://github.com/joshmedeski/sesh/actions/workflows/test.yml">
    <img alt="tests" src="https://github.com/joshmedeski/sesh/actions/workflows/test.yml/badge.svg" />
  </a>
  <a href="https://pkg.go.dev/github.com/joshmedeski/sesh/v2">
    <img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/joshmedeski/sesh/v2.svg" />
  </a>
  <a href="https://opensource.org/licenses/MIT">
    <img src="https://img.shields.io/badge/License-MIT-yellow.svg" />
  </a>
</p>

<div align="center">

[English](README.md) | [简体中文](README.zh-cn.md)

</div>

Sesh 是一个 CLI 工具，可帮助您快速轻松地创建和管理终端多路复用器会话。它支持 [tmux](https://github.com/tmux/tmux)、[herdr](https://herdr.dev)（包括其终端界面和桌面应用）和 [Rex](https://www.superlogical.com/rex)。

- **智能创建会话** - 根据 git 仓库、git 远程或目录自动为会话命名
- **frecency 排名** - 立即跳转到您最常用的项目，内置存储可导入您的 zoxide 历史
- **会话配置** - 在 `sesh.toml` 中为每个项目定义启动命令、窗口、窗格和预览命令
- **通配符配置** - 将设置应用于所有匹配 glob 模式的项目
- **内置选择器** - 交互式会话选择器，也可以与 fzf、television 或 gum 集成
- **智能 URL 打开器** - 从当前 tmux 窗格中选择链接并在浏览器中打开，可预览 GitHub issue、PR 和网页，并将裸 `#1234` 引用解析为您仓库中的 issue
- **克隆并连接** - 一步克隆 git 仓库并启动会话
- **创建目录并连接** - 一步创建新目录（相对或绝对路径）并启动会话
- **切换到上一个会话** - 在最近的两个会话之间无缝切换
- **根会话导航** - 跳转到 git worktree 或仓库的根目录
- **Nerd Font 图标** - 在选择器中显示会话类型图标
- **Shell 补全** - 支持 Bash、Zsh、Fish 和 PowerShell 的 tab 补全

> [!NOTE]
> ⭐ 如果您觉得 sesh 有用，请为仓库加星 —— 这有助于项目成长并让更多开发者看到它！

> [!TIP]
> 想看到更多功能并帮助 sesh 走向成熟？请考虑 [赞助本项目](https://github.com/sponsors/joshmedeski) 以支持持续开发。

## 视频

<table>
  <tr>
    <td width="50%">
      <a href="https://youtu.be/-yX3GjZfb5Y?si=iFG8qNro1hmZjJFY" target="_blank">
        <img src="./smart-tmux-sessions-with-sesh.jpeg" alt="使用 sesh 进行智能 tmux 会话">
      <p><strong>Josh Medeski（sesh 作者）的介绍</strong></p>
      </a>
    </td>
    <td width="50%">
      <a href="https://www.youtube.com/watch?v=ejdzk_L6nIk" target="_blank">
        <img src="./devops-toolbox-video-thumb.jpeg" alt="DevOps Toolbox - sesh">
      <p><strong>DevOps Toolbox 的评测</strong></p>
      </a>
    </td>
  </tr>
</table>

## 演示

<p align="center">
  <img src="sesh-demo.gif" alt="sesh 演示：打开会话选择器，模糊查找项目，并使用键盘快捷键在会话之间跳转" />
</p>

## 如何安装

使用 [Homebrew](https://brew.sh/)：

```sh
brew install sesh
```

使用 Go：

```sh
go install github.com/joshmedeski/sesh/v2@latest
```

Arch、Fedora、RHEL、openSUSE、Debian、Ubuntu、Conda 和 Nix 的安装方法请参阅[安装](docs/guide/zh-cn/installation.md)。

## 快速开始

列出您的会话和最常用的目录，然后连接到其中一个。如果会话尚不存在，sesh 会自动创建：

```sh
sesh list
sesh connect ~/projects/my-app
```

或者使用内置选择器进行选择：

```sh
sesh picker
```

将 sesh 绑定到快捷键时体验最佳。对于 tmux，请将以下内容添加到您的 `tmux.conf` 中，即可用 `<prefix>+K` 在弹出窗口中打开选择器：

```sh
bind-key "K" display-popup -h 90% -w 50% -E "sesh picker"
```

如果您更喜欢 fzf、television、gum 或 zsh 键位绑定，请参阅 [Shell 与 tmux 集成](docs/guide/zh-cn/shell-and-tmux.md)。

### 推荐的 tmux 设置

```sh
bind-key x kill-pane # 跳过 "kill-pane 1? (y/n)" 提示
set -g detach-on-destroy off  # 关闭会话时不要退出 tmux
bind -N "last-session (via sesh) " L run-shell "sesh last" # 返回上一个会话
```

## 配置

Sesh 无需任何配置即可使用。如需自定义，请创建 `~/.config/sesh/sesh.toml`：

```toml
#:schema https://github.com/joshmedeski/sesh/raw/main/sesh.schema.json

[default_session]
preview_command = "eza --all --git --icons --color=always {}"

[[session]]
name = "tmux config"
path = "~/c/dotfiles/.config/tmux"
startup_command = "nvim tmux.conf"

[[wildcard]]
pattern = "~/projects/*"
startup_command = "nvim"
```

自动补全、命名、排序和缓存请参阅[配置](docs/guide/zh-cn/configuration.md)。

## 指南

### Shell 补全

为 Bash、Zsh、Fish 和 PowerShell [设置 tab 补全](docs/guide/zh-cn/installation.md#shell-补全)。

### 基本用法

使用 fzf、television、gum 或 zsh [将 sesh 绑定到快捷键](docs/guide/zh-cn/shell-and-tmux.md)，并自定义列表格式。

### 窗口管理

[管理窗口](docs/guide/zh-cn/commands.md#窗口管理)、[创建目录](docs/guide/zh-cn/commands.md#创建目录并连接)、[运行项目脚本](docs/guide/zh-cn/commands.md#运行项目脚本)、[打开 URL](docs/guide/zh-cn/commands.md#打开窗格中的-url) 以及[跳转到根会话](docs/guide/zh-cn/commands.md#连接到根目录)。

### 选择器 TUI

[配置内置选择器](docs/guide/zh-cn/picker.md)：按键、图标和预览窗格。

### 会话配置

使用启动命令、别名、窗口、窗格和通配符[定义会话](docs/guide/zh-cn/sessions.md)。

### Worktree

从终端、浏览器或剪贴板[连接到 GitHub issue 或 pull request 对应的 worktree](docs/guide/zh-cn/worktrees.md)。

### 自定义来源

[通过任意 shell 命令列出会话](docs/guide/zh-cn/custom-sources.md)，附有 tmuxinator、SSH、Tailscale、Kubernetes 等配方。

### 多路复用器

[选择并设置多路复用器](docs/guide/zh-cn/multiplexers.md)：tmux、psmux、herdr、Herdr 桌面应用或 Rex。

### 目录的 frecency 排名

[sesh 如何对目录排名](docs/guide/zh-cn/frecency.md)，以及如何改用 zoxide、fasd 或 autojump。

### 扩展

通过[浏览器](docs/guide/zh-cn/browser-extension.md)、Raycast、Ulauncher 或 Walker [在终端之外使用 sesh](docs/guide/zh-cn/integrations.md)。

### Agent skill

[教会编码 agent 使用 sesh](docs/guide/zh-cn/integrations.md#agent-skill) 管理会话和窗口。

## 贡献

想要贡献？查看我们的 [贡献指南](CONTRIBUTING.md) 开始吧。

## 背景（“t”脚本）

Sesh 是我广受欢迎的 [t-smart-tmux-session-manager](https://github.com/joshmedeski/t-smart-tmux-session-manager) tmux 插件的继任者。经过一年的开发和超过 250 个星标，很明显人们喜欢智能会话管理器的想法。然而，我一直觉得 tmux 插件有点像一个 hack。它是一个在后台运行并解析 tmux 命令输出的 bash 脚本。它能用，但并不理想，也不够灵活，无法支持其他终端多路复用器。

我决定从头开始，重新构建一个会话管理器。这一次，我使用的是一种更适合这项任务的语言：Go。Go 是一种编译型语言，速度快，静态类型，并拥有一个很棒的标准库。它非常适合这样的项目。我还决定让这个会话管理器与多路复用器无关。它将能够与任何终端多路复用器一起工作，包括 tmux、zellij、Wezterm 等。

第一步是构建一个可以与 tmux 交互的 CLI，并作为我以前的 tmux 插件的直接替代品。一旦完成，我将扩展它以支持其他终端多路复用器。

## 替代方案

这些社区项目可以将 sesh 的工作流带到其他终端和多路复用器中。

### Herdr

- [herdr-plugin-sesh](https://github.com/fullerzz/herdr-plugin-sesh)：适用于 [Herdr](https://herdr.dev/) 的 sesh 风格工作区选择器，集成了 zoxide

### Rex

- [resh](https://github.com/CruelAddict/resh)：受 sesh 启发的 [Rex](https://www.superlogical.com/rex) 原生 macOS 会话管理器
- [sex](https://github.com/rtuszik/sex)：基于 sesh 构建的 Rex 会话管理器

### WezTerm

- [smart_workspace_switcher.wezterm](https://github.com/MLFlexer/smart_workspace_switcher.wezterm)：适用于 [WezTerm](https://wezterm.org/) 的智能工作区切换器，灵感来自 sesh 的前身“t”脚本

### Zellij

- [noren](https://github.com/MaySeikatsu/noren)：适用于 [Zellij](https://zellij.dev) 的 sesh 风格会话管理器，集成了 zoxide 和 fzf

## StarMapper

<a href="https://starmapper.bruniaux.com/joshmedeski/sesh?utm_source=map-embed&utm_medium=readme&utm_campaign=stargazer-map">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://starmapper.bruniaux.com/api/map-image/joshmedeski/sesh?theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://starmapper.bruniaux.com/api/map-image/joshmedeski/sesh?theme=light" />
    <img alt="StarMapper" src="https://starmapper.bruniaux.com/api/map-image/joshmedeski/sesh" />
  </picture>
</a>

## 贡献者

<a href="https://github.com/joshmedeski/sesh/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=joshmedeski/sesh" />
</a>

由 [contrib.rocks](https://contrib.rocks) 制作。

## Star 历史

[![Star History Chart](https://star-history.dera.page/svg?repos=joshmedeski/sesh&type=Date)](https://star-history.dera.page/#joshmedeski/sesh&Date)
