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

## 目录

<table>
  <tr>
    <td>

- [视频](#视频)
- [演示](#演示)
- [如何安装](#如何安装)
- [Shell 补全](#shell-补全)
- [扩展](#扩展)
- [Agent skill](#agent-skill)
- [如何使用](#如何使用)
- [推荐的 tmux 设置](#推荐的-tmux-设置)

</td>
    <td>

- [额外功能](#额外功能)
- [配置](#配置)
- [贡献](#贡献)
- [背景（“t”脚本）](#背景t脚本)
- [贡献者](#贡献者)
- [Star 历史](#star-历史)

</td>
  </tr>
</table>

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

<details>
  <summary>Homebrew</summary>

要安装 sesh，请运行以下 [homebrew](https://brew.sh/) 命令：

```sh
brew install sesh
```

</details>

<details>
  <summary>Arch Linux AUR</summary>

要安装 sesh，请运行以下 [yay](https://aur.archlinux.org/packages/yay) 命令：

```sh
yay -S sesh-bin
```

</details>

<details>
  <summary>Fedora（Copr）</summary>

可以从 [buckaroogeek/Tmux_sesh](https://copr.fedorainfracloud.org/coprs/buckaroogeek/Tmux_sesh/) Copr 仓库安装 sesh（支持 Fedora 和 EPEL 10）：

```sh
sudo dnf copr enable buckaroogeek/Tmux_sesh
sudo dnf install tmux-sesh
```

</details>

<details>
  <summary>openSUSE（zypper）</summary>

添加 sesh RPM 仓库，之后 `zypper up` 即可保持 sesh 为最新版本：

```sh
sudo zypper addrepo --refresh https://joshmedeski.github.io/sesh/rpm/sesh.repo
sudo zypper install sesh
```

该仓库仅提供最新版本。如需回退，请从 [发布页面](https://github.com/joshmedeski/sesh/releases) 下载旧版本的 `.rpm` 进行安装，并将其锁定，以免 `zypper up` 再次升级：

```sh
sudo zypper install --oldpackage ./sesh_*_linux_amd64.rpm
sudo zypper addlock sesh
```

运行 `sudo zypper removelock sesh` 即可恢复更新。

</details>

<details>
  <summary>Fedora / RHEL（dnf）</summary>

添加 sesh RPM 仓库，之后 `dnf upgrade` 即可保持 sesh 为最新版本：

```sh
# Fedora 41+（dnf5）
sudo dnf config-manager addrepo --from-repofile=https://joshmedeski.github.io/sesh/rpm/sesh.repo
sudo dnf install sesh

# RHEL / Rocky / Alma 9+（dnf4）
sudo dnf install dnf-plugins-core
sudo dnf config-manager --add-repo https://joshmedeski.github.io/sesh/rpm/sesh.repo
sudo dnf install sesh
```

如果您之前从 Copr 安装了 `tmux-sesh`，请先运行 `sudo dnf remove tmux-sesh`。

该仓库仅提供最新版本。如需回退，请从 [发布页面](https://github.com/joshmedeski/sesh/releases) 下载旧版本的 `.rpm` 并降级安装，然后将其锁定，以免 `dnf upgrade` 再次升级：

```sh
sudo dnf downgrade ./sesh_*_linux_amd64.rpm
sudo dnf versionlock add sesh
```

在 dnf4 上，`versionlock` 需要先运行 `sudo dnf install python3-dnf-plugin-versionlock`。运行 `sudo dnf versionlock delete sesh` 即可恢复更新。

</details>

<details>
  <summary>RPM / DEB 软件包</summary>

从 [最新版本](https://github.com/joshmedeski/sesh/releases/latest) 下载适合您架构的 `.rpm` 或 `.deb` 文件，然后使用您的包管理器安装：

```sh
# openSUSE
sudo zypper install ./sesh_*_linux_amd64.rpm

# Fedora / RHEL
sudo dnf install ./sesh_*_linux_amd64.rpm

# Debian / Ubuntu
sudo apt install ./sesh_*_linux_amd64.deb
```

根据需要将 `amd64` 替换为 `arm64` 或 `386`。

</details>

<details>
  <summary>Go</summary>

或者，您可以使用 Go 的 `go install` 命令安装 Sesh：

```sh
go install github.com/joshmedeski/sesh/v2@latest
```

这将下载并安装最新版本的 Sesh。请确保您的 Go 环境已正确设置。

</details>

<details>
  <summary>Conda</summary>

要安装 sesh，请根据您的设置运行以下 **其中一个** 命令：

- Conda/(micro)mamba 用户

```sh
# 如果需要，请替换为 mamba/micromamba
conda -c conda-forge install sesh
```

- Pixi 用户

```sh
pixi global install sesh
```

</details>

<details>
  <summary>Nix</summary>

有关如何通过 nix 平台安装 sesh 的说明，请参阅 [nix 软件包目录](https://search.nixos.org/packages?channel=unstable&show=sesh&from=0&size=50&sort=relevance&type=packages&query=sesh)。

Home Manager 用户可以启用 [`programs.sesh`](https://nix-community.github.io/home-manager/options.xhtml#opt-programs.sesh.enable) 模块，它会安装 sesh 并根据 `programs.sesh.settings` 生成 `sesh.toml`：

```nix
programs.sesh = {
  enable = true;
  settings = {
    session = [
      { name = "Downloads 📥"; path = "~/Downloads"; }
    ];
  };
};
```

</details>

**注意：** 您希望在其他包管理器上使用它吗？[创建一个 issue](https://github.com/joshmedeski/sesh/issues/new) 让我知道！

### 升级通知

当有新版本发布时，`sesh picker` 会在过滤输入框下方显示提示，`sesh --version` 会将其输出到 stderr，并附上升级方式（`brew upgrade sesh`、`go install` 或发布页面链接）。sesh 每天最多向 GitHub 查询一次，并将结果缓存在 `$XDG_CACHE_HOME/sesh/latest-release.v1.json`。通过 Nix 安装时不会显示该提示，因为升级由 Nix 管理。设置 `SESH_NO_UPDATE_NOTIFIER=1` 可将其关闭。

## Shell 补全

Sesh 支持 Bash、Zsh、Fish 和 PowerShell 的 shell 补全（tab 补全）。这可以帮助您通过按 Tab 键发现命令、标志和参数。

<details>
  <summary>Bash</summary>

```sh
# 生成补全脚本
sesh completion bash > sesh-completion.bash

# 系统范围安装（推荐）
sudo cp sesh-completion.bash /etc/bash_completion.d/

# 或仅为当前用户安装
mkdir -p ~/.local/share/bash-completion/completions
cp sesh-completion.bash ~/.local/share/bash-completion/completions/sesh

# 重新加载您的 shell
source ~/.bashrc
```

</details>

<details>
  <summary>Zsh</summary>

```sh
# 生成补全脚本
sesh completion zsh > _sesh

# 系统范围安装（推荐）
sudo mkdir -p /usr/local/share/zsh/site-functions
sudo cp _sesh /usr/local/share/zsh/site-functions/

# 或仅为当前用户安装
mkdir -p ~/.zsh/completions
cp _sesh ~/.zsh/completions/
echo 'fpath=(~/.zsh/completions $fpath)' >> ~/.zshrc
echo 'autoload -U compinit && compinit' >> ~/.zshrc

# 重新加载您的 shell
source ~/.zshrc
```

</details>

<details>
  <summary>Fish</summary>

```sh
# 生成并安装补全
sesh completion fish > ~/.config/fish/completions/sesh.fish

# 重新加载 fish 配置
source ~/.config/fish/config.fish
```

</details>

<details>
  <summary>PowerShell</summary>

```powershell
# 生成补全脚本
sesh completion powershell > sesh.ps1

# 如果 PowerShell 配置文件目录不存在，则创建它
mkdir -p (Split-Path $PROFILE)

# 添加到 PowerShell 配置文件
Add-Content $PROFILE ". /path/to/sesh.ps1"

# 重新加载 PowerShell
& $PROFILE
```

</details>

设置补全后，您可以在键入 `sesh` 时按 Tab 键以查看可用的命令、标志和参数。

## 扩展

## Raycast 扩展

适用于 [Raycast](https://www.raycast.com/) 的 [sesh 配套扩展](https://www.raycast.com/joshmedeski/sesh) 使在终端外使用 sesh 变得容易。

请记住以下限制：

- 在使用扩展之前，tmux 必须正在运行
- 扩展会缓存几秒钟的结果，因此可能不总是最新的

<a title="Install sesh Raycast Extension" href="https://www.raycast.com/joshmedeski/sesh"><img src="https://www.raycast.com/joshmedeski/sesh/install_button@2x.png?v=1.1" height="64" alt="" style="height: 64px;"></a>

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

该 skill 位于 [`skills/sesh/SKILL.md`](skills/sesh/SKILL.md)，并与 CLI 一起进行版本管理，因此 `npx skills update sesh` 会获取更新。如果想手动安装，请将该文件复制或符号链接到 `~/.claude/skills/sesh/SKILL.md`（或您的 agent 对应的 skills 目录）。

### 如何使用

### 用于会话的多路复用器

终端多路复用器可让您创建和管理多个终端会话。无论您使用哪种多路复用器，Sesh 都旨在使管理这些会话更容易：

| 多路复用器 | 状态 |
| --- | --- |
| [tmux](https://github.com/tmux/tmux) | 已支持（默认） |
| [herdr](https://herdr.dev)（终端界面） | 已支持 |
| [Herdr 桌面应用](https://herdr.dev) | 已支持 |
| [Rex](https://www.superlogical.com/rex) | 已支持 |

请参阅 [多路复用器](#多路复用器) 了解如何选择。

### 目录的 frecency 排名

Sesh 按 frecency（您使用目录的频率和最近程度）对目录排名，并将它们列在会话之后。排名保存在纯文本文件 `$XDG_DATA_HOME/sesh/frecency.txt`（默认为 `~/.local/share/sesh/frecency.txt`）中，格式和评分方式与 [zoxide](https://github.com/ajeetdsouza/zoxide) 的 `db.txt` 相同。无需任何其他工具，列出或连接时也不会启动额外的进程。

Sesh 从您连接的目录中学习。每次 `sesh connect` 都会记录一次访问，因此请通过 sesh 打开目录，而不是 `cd` 进入：您工作的目录会拥有自己的会话，回到它只需一次连接。新目录在您第一次连接到它之后就会出现在列表中，例如 `sesh connect ~/c/new-project`。

如果还想对您 `cd` 进入的目录排名，请[继续使用 zoxide 作为后端](#从-zoxide-迁移)。它的 shell 钩子会继续学习，sesh 会列出它的排名。

这些行仍保留来源标签 `zoxide`（用于 `-z`、`--json`、`sort_order`、图标等），因此现有的配置和脚本可以继续工作。

#### 从 zoxide 迁移

sesh 第一次需要存储而它尚不存在时，会导入 zoxide 的数据库并打印一行提示。它会从 `$_ZO_DATA_DIR` 或 zoxide 的默认数据目录读取 zoxide 的 `db.txt`（zoxide 0.11 及更高版本）或 `db.zo`（0.10 及更早版本），因此导入的目录会保留准确的排名和分数。当两个文件都无法读取时，它会改为导入 `zoxide query --list --score` 的输出，这样会保留顺序，但不保留准确的分数。

如需导入 zoxide 之后记录的内容，请再次运行导入：

```sh
sesh frecency import zoxide
```

重复运行是安全的：两边都有的目录会保留较大的排名和较新的时间戳，因此运行两次不会有任何变化，sesh 记录的访问也会保留。

如果您只是通过 sesh 使用 zoxide，可以从 shell 配置中删除 `zoxide init`。否则它的钩子会继续把访问记录到 zoxide，而不是 sesh。

如果想继续使用 zoxide 作为后端，请设置任意一个 `[frecency]` 命令，例如：

```toml
[frecency]
list_command = "zoxide query --list --score"
```

未设置的命令会回退到 zoxide 的命令。请参阅 [自定义 frecency 后端](#自定义-frecency-后端fasdautojump-等)。

### 基本用法

一旦您的多路复用器设置好，`sesh list` 将列出您所有的会话和 zoxide 结果，而 `sesh connect {session}` 将连接到一个会话（如果尚不存在，则自动创建）。最好通过将其集成到您的 shell 和多路复用器中来使用。以下示例使用 tmux。

#### fzf

将 sesh 集成到工作流中的最简单方法是使用 [fzf](https://github.com/junegunn/fzf)。您可以用它来选择要连接的会话：

```sh
sesh connect $(sesh list | fzf)
```

#### tmux + fzf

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

#### 自定义列表格式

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
  neovim-config
  sesh
 dotfiles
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

#### tmux + [television](https://github.com/alexpasmantier/television)

如果您更喜欢使用 television 而不是 fzf，您可以向 tmux 配置添加一个绑定，在 tmux 弹出窗口中打开 [sesh 通道](https://alexpasmantier.github.io/television/community/channels-unix/#sesh)。

```sh
bind-key "T" display-popup -E -w 80% -h 70% -d '#{pane_current_path}' -T 'Sesh' tv sesh
```

使用 `Ctrl-s` 循环浏览源，使用 `Ctrl-d` 终止高亮的会话。

### 窗口管理

`sesh window`（别名 `w`）让您可以在会话中列出、切换和创建 tmux 窗口 —— 类似于 `sesh list` 和 `sesh connect` 对会话的作用。它是一组子命令：

```sh
sesh window list      # 列出会话的窗口
sesh window connect   # 选择一个窗口，不存在时创建
```

#### 列出窗口

```sh
sesh window list           # 当前附加的会话
sesh window list -t work   # 另一个会话
sesh window list -j        # 以 json 格式
```

#### 按名称切换到现有窗口

```sh
sesh window connect editor
```

如果目标会话中存在名为 `editor` 的窗口，sesh 会选中它。如果不存在，sesh 会创建它。

#### 在目录中创建新窗口

```sh
sesh window connect ~/projects/my-app
```

目录参数会以其基本名称（`my-app`）命名窗口，并以该目录为根目录。再次运行会选中第一次创建的窗口，而不是打开重复的窗口。

#### 在窗口中运行命令

```sh
sesh window connect claude -t 'second brain' -c 'claude "summarize my notes"'
```

在 **新创建** 的窗口中，该命令会成为窗口的进程，因此命令退出时窗口也会关闭。在 **已存在** 的窗口中，命令会被输入到正在运行的程序中。如果希望每次调用都获得一个全新的窗口而不是复用名称，请传入 `--new`。

#### 指定目标会话

使用 `--target` / `-t` 管理当前附加会话以外的会话中的窗口：

```sh
sesh window list -t work
sesh window connect ~/projects/my-app -t work
```

目标的解析方式与 `sesh connect` 解析会话的方式相同 —— 跨 tmux、zoxide、配置和自定义来源 —— 如果尚未运行则会启动它，且不会让您离开当前所在的会话。使用 `-b` / `--background` 创建窗口但不跳转过去；从终端外触发 sesh 时使用 `-s` / `--switch`。

> [!NOTE]
> `sesh window <name>` 和 `sesh window -s <session>` 已被 `sesh window connect <name>` 和 `sesh window list -t <session>` 取代。`--session` 仍可作为 `--target` 的已弃用别名使用，而 `-s` 在 `sesh window connect` 上现在表示 `--switch`，与 `sesh connect` 保持一致。

#### fzf 集成

您可以将这两个子命令与 fzf 结合，交互式地切换窗口：

```sh
sesh window connect "$(sesh window list | fzf)"
```

或者作为 tmux 键位绑定：

```sh
bind-key "W" run-shell "sesh window connect \"$(sesh window list | fzf-tmux -p 60%,50% --prompt '🪟  ')\""
```

### 创建目录并连接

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

### 替换当前会话

向 `sesh connect`、`sesh mkdir`、`sesh clone`、`sesh picker`、`sesh worktree connect` 或 `sesh worktree picker` 传入 `-k` / `--kill-current`，即可在切换到新会话后结束当前所在的会话。适用于已经用完的会话，例如只是为了创建新项目而打开的 `~/Code` 会话：

```sh
sesh mkdir -k ~/Code/new-project
sesh worktree connect -k 134
```

只有在切换成功后才会结束当前会话，如果连接的就是当前所在的会话则不会结束。在会话之外没有可结束的会话，此时 `--kill-current` 只会正常连接。该选项适用于 tmux 和 Rex，且不能与 `--background` 一起使用。

如需一个替换当前会话的选择器，可以在常用的绑定旁再加一个：

```sh
bind-key "X" display-popup -E -w 40% -h 50% "sesh picker -i -k"
```

### 自定义来源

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
| `mux` | 否 | 仅在此[多路复用器](#多路复用器)下启用该来源：`tmux`、`herdr`、`herdr-app` 或 `rex`。为空表示全部启用。 |

`{}` 会以 shell 引号形式替换，因此包含空格或引号的名称仍然是一个参数。

**列出。** `list_command` 通过您的 `$SHELL` 运行。输出的每个非空行都是一个会话名称。如果输出是一个 JSON 对象数组，则每个对象是一行：`name` 必填，`path` 可选（会展开 `~`），其他键会被忽略。重复列出的名称保留第一个。命令失败、未安装或运行超过 5 秒时，该来源不列出任何内容并记录一条警告；它永远不会导致 `sesh list` 失败。

**连接。** 设置了 `connect_command` 时，sesh 会运行它，然后切换到该会话，使用 `-b` / `--background` 时则留在原处。该命令必须创建一个会话，并且不能附加到它。如果它输出的最后一行是一个正在运行的会话名称，sesh 会切换到该会话，因此命令可以自行决定会话名称（参见下方的 Rex 主机配方）。否则会话名称必须恰好为 `{}`；如果两者都不存在，`sesh connect` 会失败。没有 `connect_command` 时，sesh 会在该行的 `path`（没有时为您的主目录）中创建会话并在其中运行 `startup_command`，适用于任何多路复用器。如果同名会话已在运行，sesh 会切换过去。来源会话优先于同名的 `[[session]]` 块或目录；当两个来源列出同一名称时，配置顺序中靠前的来源优先。

**选择来源。** `sesh list` 和 `sesh picker` 上的 `--source <name>` 只显示该来源，可以重复使用，也可以与 `-t`、`-c` 和 `-z` 组合。不带来源参数时，列表显示 `running`、`config`、内置来源、按配置顺序排列的每个 `[[source]]`，然后是 `zoxide`。设置 `default_sources` 可以更改这个列表；未包含在其中的来源仍可通过 `--source` 列出，`sesh connect` 也仍能找到它：

```toml
default_sources = ["running", "config", "devbox", "zoxide"]
```

来源行按 `sort_order` 排序；当存在同名的运行中会话时，`-d` / `--hide-duplicates` 会隐藏它们；它们会与 zoxide 一起保存在[缓存](#缓存)中。没有 `[icons]` 条目时，它们使用一个共享的默认图标。

导入的文件中的 `[[source]]` 块也会被合并，因此一个配方可以放在单独的文件中：`import = ["~/.config/sesh/sources.toml"]`。

#### Tmuxinator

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

#### 配方

##### tmuxifier

tmuxifier 会自行切换到会话，且无法跳过附加，因此只能在 tmux 内部使用。每个布局中 `initialize_session` 的名称必须与布局文件名一致，因为 sesh 在加载后会按该名称查找会话。

```toml
[[source]]
name = "tmuxifier"
mux = "tmux"
list_command = "tmuxifier list-sessions"
connect_command = "tmuxifier load-session {}"
```

##### SSH 主机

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

##### Tailscale 机器

为您 tailnet 中每台在线的机器创建一个会话，打开时建立 SSH 连接：

```toml
[[source]]
name = "tailscale"
list_command = "tailscale status --json | jq -r '(.Peer // {})[] | select(.Online) | .DNSName | split(\".\")[0]'"
startup_command = "ssh {}"
```

##### Rex 主机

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

##### Kubernetes 上下文

为每个 kubeconfig 上下文创建一个会话，并在其中打开 [k9s](https://k9scli.io)：

```toml
[[source]]
name = "k8s"
list_command = "kubectl config get-contexts -o name"
startup_command = "k9s --context {}"
```

##### 另一种 tmuxinator 项目列表

用您自己的命令替换内置来源，例如直接读取项目文件：

```toml
[[source]]
name = "tmuxinator"
mux = "tmux"
list_command = "ls ~/.config/tmuxinator | sed 's/\\.yml$//'"
connect_command = "tmuxinator start --no-attach --name {} {}"
```

##### 项目文件夹

为 `~/code` 中的每个目录创建一个会话，无需等 zoxide 记住它们。输出 JSON 为每个会话指定其目录。会话会在该目录中启动，预览也会显示它：

```toml
[[source]]
name = "projects"
list_command = "find ~/code -mindepth 1 -maxdepth 1 -type d | jq -R '{name: (split(\"/\") | last), path: .}' | jq -s ."
startup_command = "nvim"
```

##### Neovim 会话

为每个用 `:mksession ~/.local/share/nvim/session/<name>.vim` 保存的文件创建一个会话，打开时恢复它：

```toml
[[source]]
name = "nvim"
list_command = "ls ~/.local/share/nvim/session | sed 's/\\.vim$//'"
startup_command = "nvim -S ~/.local/share/nvim/session/{}.vim"
```

##### 每个来源一个 fzf 绑定

只用一个来源重新加载列表：

```sh
--bind 'ctrl-s:change-prompt(󰒋  )+reload(sesh list --source devbox --icons)'
```

欢迎提交拉取请求，在这里分享您的配方。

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

#### sesh 选择器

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

## 额外功能

### 上一个

默认的 `<prefix>+L` 命令将“将附加的客户端切换回上一个会话”。但是，如果在设置了 `detach-on-destroy off` 的情况下关闭会话，则找不到上一个会话。为了解决这个问题，我有一个 `sesh last` 命令，它将始终将客户端切换到倒数第二个已附加的会话。

将以下内容添加到您的 `tmux.conf` 中以覆盖默认的 `last-session` 命令：

```sh
bind -N "last-session (via sesh) " L run-shell "sesh last"
```

### 运行项目脚本

`sesh scripts` 会查找当前会话目录中的项目脚本并在其中运行。它按以下顺序查找：

1. `sesh.toml` 中与会话同名（若没有，则以会话目录为 `path`）的 `[[session]]` 的 `scripts` 表，叠加在包含该会话的仓库或 worktree 目录所属 `[[worktree]]` 块的 `scripts` 之上，同名时以会话脚本为准
2. `justfile` 中的 recipe（用 `just` 运行，跳过私有 recipe）
3. `Makefile` 中的目标（用 `make` 运行）
4. `package.json` 中的脚本，用当前文件夹或上级文件夹中最近的锁文件对应的包管理器运行（因此 monorepo 中的包会使用工作区的包管理器）：`bun`、`pnpm`、`yarn` 或 `npm`，没有锁文件时使用 `npm`

当多个来源有同名脚本时，按上述顺序排在前面的来源优先，因此会话 `scripts` 表中的脚本会替换检测到的同名脚本。

`[[worktree]]` 块上的脚本会跟随仓库进入每个 worktree，因此无需为每个会话重复配置：

```toml
[[worktree]]
repo = "joshmedeski/sesh"
path = "~/c/sesh"
worktree_dir = "w"
scripts = { hud = "hud --no-pages --page sesh && exit" }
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

默认值在 `[scripts]` 中设置；`--split`（`-s`）和 `--window` 会覆盖 `target`，`--keep` 会开启保持打开：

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

这些按键可以在 [`[picker.keys]`](#选择器按键) 中修改，并且只有在终端上报时才能传到选择器。

额外的参数会传给脚本。以 `-` 开头的参数前要加 `--`，这样 sesh 不会把它们当作自己的标志：`sesh scripts run dev -- --port 3000` 会运行 `pnpm run dev -- --port 3000`。

在您的 `tmux.conf` 中绑定它：

```sh
bind -N "scripts (via sesh)" R display-popup -E -w 60% -h 60% "sesh scripts picker"
bind -N "build (via sesh)" b run-shell "sesh scripts run build"
bind -N "dev server (via sesh)" D run-shell "sesh scripts run dev --window --keep"
```

在 Rex 弹出层中，将 `SESH_REX_BLOCK` 设为打开弹出层的 block，这样 `--split` 会分割该 block，而不是弹出层本身。

### 用 GitHub issue 标题丰富会话名称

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

### 打开窗格中的 URL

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

### 连接到根目录

在嵌套会话中工作时，您可能希望连接到 git worktree 或 git 存储库的根会话。为此，您可以将 `--root` 标志与 `sesh connect` 命令一起使用。

我建议将此添加到您的 `tmux.conf` 中：

```sh
bind -N "switch to root session (via sesh) " 9 run-shell "sesh connect --root $(pwd)"
```

### 按根目录筛选

如果要按活动项目的根目录筛选搜索，可以使用 `sesh root` 命令修改您的选择器：

```sh
bind-key "R" display-popup -E -w 40% "sesh connect \"$(
  sesh list -i -H | gum filter --value \"$(sesh root)\" --limit 1 --fuzzy --no-sort --placeholder 'Pick a sesh' --prompt='⚡'readme
)\""
```

我已将其绑定到 `<prefix>+R`，因此我可以使用备用绑定。

**注意：** 这仅在您位于 git worktree 或 git 存储库中时才有效。目前，git worktree 需要一个 `.bare` 文件夹。

## 配置

您可以通过在 `$XDG_CONFIG_HOME/sesh` 或 `$HOME/.config/sesh` 目录中创建 `sesh.toml` 文件来配置 sesh。

```sh
mkdir -p ~/.config/sesh && touch ~/.config/sesh/sesh.toml
```

### 自定义配置路径

您可以使用 `--config`（或 `-C`）标志指定自定义配置文件路径。这对于 NixOS 包装器、维护独立的工作/私人配置或测试非常有用。

```sh
sesh -C /path/to/custom/sesh.toml list
sesh --config /path/to/custom/sesh.toml connect my-session
```

该标志适用于任何子命令。指定时，文件必须存在，否则 sesh 将返回错误。如果没有该标志，sesh 将使用默认配置路径。

### 多路复用器

Sesh 支持以下终端多路复用器：

- **tmux**（默认）
- **herdr**（终端界面）
- **herdr-app**（Herdr 桌面应用）
- **rex**（[Rex](https://www.superlogical.com/rex)）

默认情况下，sesh 根据运行环境选择多路复用器：在 herdr 终端界面的窗格内（设置了 `HERDR_ENV`）驱动 herdr，在 Herdr 桌面应用的终端内（设置了 `HC_TERMINAL_ID`）驱动 herdr-app，在未运行 tmux 的 Rex 终端内（设置了 `REX_BLOCK` 且未设置 `TMUX`）驱动 rex，在其他地方驱动 tmux，因此同一份配置可同时适用于所有这些环境。如需固定，请在 `sesh.toml` 中设置 `multiplexer`：

```toml
multiplexer = "herdr" # "auto"（默认）、"tmux"、"herdr"、"herdr-app" 或 "rex"
```

每个多路复用器都有各自的运行中会话图标；如需更改，请参阅[来源图标](#来源图标)。

#### 兼容 tmux 的多路复用器 (psmux)

使用 tmux 后端时，您可以在 `sesh.toml` 中设置 `tmux_command`，将 sesh 配置为使用任何兼容 tmux 的多路复用器，例如 [psmux](https://github.com/psmux/psmux)：

```toml
tmux_command = "psmux"
```

这会替换 sesh 运行的所有命令（创建会话、切换、附加等）中的 `tmux` 可执行文件。所配置的多路复用器必须支持 tmux 的 CLI 接口。

#### Herdr（终端界面）

Sesh 可以驱动 [herdr](https://herdr.dev) 终端界面。一个 sesh 会话对应一个 herdr 工作区（workspace），一个 sesh 窗口对应一个标签页（tab）；列出、连接、预览、启动命令、`sesh window` 和 `sesh rename` 的用法都完全相同。Sesh 通过 herdr 的 socket API 与其通信，因此需要一个正在运行的 herdr 服务（herdr 0.8.2 或更高版本）。

在 herdr 上运行时的注意事项：

- Herdr 工作区标签不要求唯一。Sesh 会连接到第一个标签匹配的工作区，并且在任何接受会话名称的地方都接受工作区 ID（例如 `wJ`）。
- `sesh list --panes` 和窗格目标（`window/pane`）仅适用于 tmux，tmuxinator 也是如此。
- 从 herdr 外部附加时，会先聚焦该工作区，然后启动 `herdr` 客户端（如果设置了 `HERDR_BIN_PATH` 则使用它，否则使用 `PATH` 中的 `herdr`）。
- 终止打开选择器的那个工作区时，选择器也会关闭，因为 herdr 会在弹出窗口所属的标签页关闭时一并关闭该弹出窗口。

#### Herdr 桌面应用

Sesh 也可以驱动 Herdr 桌面应用（`herdr-app`）。一个 sesh 会话对应一个空间（space），一个 sesh 窗口对应一个标签页（tab）；列出、连接、预览、启动命令、`sesh window` 和 `sesh rename` 的用法都完全相同。Sesh 不使用 socket，而是调用应用的命令行工具：用 `herdr-app ls` 和 `herdr-app do` 管理空间和标签页，用 herdr-core 的 `hc send` 和 `hc read` 向终端输入和预览终端。两者都需要在 `PATH` 中，并且应用窗口必须处于打开状态。

在桌面应用上运行时的注意事项：

- 空间名称不要求唯一。Sesh 会连接到第一个名称匹配的空间，并且在任何接受会话名称的地方都接受空间 ID。
- `sesh list --panes` 和窗格目标（`window/pane`）仅适用于 tmux，tmuxinator 也是如此。
- 从应用外部连接时，会选中该空间并将窗口置于前台；没有可附加的终端。
- 如需以弹窗形式打开 `sesh picker`，请在用 `hc run --bg` 启动的终端中运行它，并在 mod 中用覆盖层显示该终端（`openOverlay({ layout: { type: "block", content: { terminal } } })`）；选择器退出时覆盖层会自动关闭。

#### Rex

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
- `sesh last` 会回到 Rex 应用在当前会话之前显示的会话。

##### 其他机器上的会话

Sesh 可以列出并连接 `rex hosts` 中每台机器上的会话，而不仅限于本机。此功能默认关闭：

```toml
[rex]
all_hosts = true
```

远程会话显示为 `<会话>@<主机>`（例如 `api@Mini`）。它们与本地会话一起按 Rex 应用最近一次显示的时间排序，因此 `sesh last` 可以在机器之间跳转。连接时 sesh 会请求 Rex 应用显示该远程会话，所以应用也需要已连接到该主机。2 秒内无法连接的主机不会出现在列表中。

> [!NOTE]
> 每台远程机器也需要配置好 sesh，因为当前显示的是该机器上的会话时，[Rex 插件](#rex-插件)运行的是该主机自己的 sesh。在每台主机上安装最新版本的 sesh，并确保它在登录 shell 的 `PATH` 中。如需从该主机跳转到你的其他机器，还要在其 `sesh.toml` 中设置 `all_hosts = true`，并把这些机器加入它的 `rex hosts`。你正在使用的机器上需要 Rex Server 1.0.2 或更高版本。插件本身只需安装在这台机器上，但在主机上也运行 `sesh rex install` 可以保持该主机的缓存最新，并让这些操作在 Rex for iOS 中可用。

##### Rex 插件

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

未传 `--split`、`--window` 或 `--keep` 时，脚本在哪里运行、运行后是否保持打开，由 `sesh.toml` 中的 [`[scripts]`](#运行项目脚本) 决定。

`popup` 则改为在 Rex 弹窗中通过 `sesh scripts run --foreground` 运行脚本。它的值就是弹窗的 `bounds`，即以窗口比例表示的 `{ x, y, width, height }`，因此 `{ 0.1, 0.1, 0.8, 0.8 }` 会居中并占满窗口的 80%。脚本退出时弹窗随之关闭；当前会话没有该脚本时，会显示提示而不是打开弹窗。

每个选择器有两种模式。`"terminal"` 是默认值，在由 `bounds` 定位的弹窗中打开 sesh TUI（`sesh picker`、`sesh worktree picker`、`sesh url`、`sesh scripts picker`），带有预览和 TUI 的快捷键。`"ui"` 是实验性的，使用 Rex 的命令面板。顶层的 `mode` 设置所有选择器，选择器自己的 `mode` 会覆盖它：

```lua
require("sesh").setup({
  mode = "ui",
  worktree_picker = { mode = "terminal" },
  scripts = { mode = "terminal", bounds = { 0.2, 0.3, 0.6, 0.4 }, args = { "--window" } },
})
```

`"ui"` 模式缺少 TUI 的部分功能。命令面板的宽度是固定的且无法调整，因此较长的行（例如 worktree 标题）会被截断，`bounds` 也不起作用。输入别名不会像 [`alias_auto_connect`](#会话别名) 那样自动连接。没有预览，TUI 的快捷键中也只支持 <kbd>ctrl+x</kbd>。使用其他模式名会在加载配置时报错。

在 `"ui"` 会话选择器中按 <kbd>ctrl+x</kbd> 会切换到运行中的会话列表，此时按 <kbd>enter</kbd> 会直接终止高亮的会话，不再确认。再按一次 <kbd>ctrl+x</kbd> 返回，按 <kbd>esc</kbd> 关闭。Rex 不会告诉插件当前高亮的是哪一行，因此无法在第一个列表中直接终止会话。该快捷键只在命令面板打开时有效，需要 Rex for Mac 1.0.1 或更高版本。可以用 `picker = { kill_key = "ctrl+d" }` 更换快捷键，或设为 `false` 将其关闭。

`args` 为每种模式运行的命令添加参数，并替换该模式的默认参数：

| 选择器 | `"ui"` 运行 | `"terminal"` 运行 | `bounds` 默认值 |
| --- | --- | --- | --- |
| `picker` | `sesh list --json`（默认 `--hide-attached --hide-duplicates`） | `sesh picker`（默认 `--hide-attached --hide-duplicates --preview`） | `{ 0.05, 0.05, 0.9, 0.9 }` |
| `worktree_picker` | `sesh worktree list --json` | `sesh worktree picker` | `{ 0, 0, 1, 1 }` |
| `url` | `sesh url --list` | `sesh url` 及事先运行的 `--list` 检查 | `{ 0.25, 0.1, 0.5, 0.8 }` |
| `scripts` | `sesh scripts run` | `sesh scripts picker` | `{ 0.2, 0.3, 0.6, 0.4 }` |

`bounds` 以窗口比例 `{ x, y, 宽, 高 }` 指定弹窗位置。在 `url.args` 中设置 `{ "--history", "2000" }` 会在两种模式下都搜索回滚记录，在 `scripts.args` 中设置 `{ "--window" }` 会在两种模式下都在新窗口中运行脚本。

- `cache` 默认开启，会保持一个 `rex do` 脚本在后台运行，在会话被创建、关闭、重命名或切换时调用 `sesh cache refresh`（参见[缓存多路复用器会话](#缓存多路复用器会话)）。设为 `false` 可跳过。
- `bin` 是 sesh 的路径。默认情况下，加载器先使用 `$SESH_BIN`，然后依次查找 `/opt/homebrew/bin`、`/usr/local/bin`、`~/go/bin`、`~/.local/bin`、Nix profile 和 mise shims 中的第一个 `sesh`。Rex 运行命令时不会使用你 shell 的 `PATH`。

加载器也位于本仓库的 `rex/lua/sesh/init.lua`，因此可以用 Rex 插件管理器加载它，而不必运行 `sesh rex install`。对于 [Amber](https://github.com/rawnly/amber)，使用 `{ "joshmedeski/sesh", main = "sesh", opts = { ... } }`。仍然需要安装 sesh 二进制文件。

切换会话需要开启 **Remote Control**（见上文）。

### 自定义 frecency 后端（fasd、autojump 等）

Sesh 使用其[内置 frecency 存储](#目录的-frecency-排名)对目录排名，但您可以通过在 `[frecency]` 表中覆盖命令，将其指向 [zoxide](https://github.com/ajeetdsouza/zoxide)、[fasd](https://github.com/clvv/fasd)、[fasder](https://github.com/khwang0/fasder)、[autojump](https://github.com/wting/autojump) 或 [memy](https://github.com/xvello/memy) 等外部工具。这对于同时跟踪文件 _和_ 目录的工具很有用，而 zoxide 只跟踪目录。

```toml
[frecency]
list_command  = "fasd -d -l -R"  # 列出所有跟踪的条目
query_command = "fasd -d {}"     # 将一个输入解析为路径
add_command   = "fasd -A {}"     # 连接后记录路径
remove_command = "fasd -D {}"    # 删除路径（选择器中的 ctrl+x）
```

- `{}` 占位符会被替换为查询字符串（`query_command`）或路径（`add_command`、`remove_command`），与 `preview_command` 使用的替换方式相同。
- `list_command` 的输出按每行一个路径解析，frecency 最高的在前。如果行首有数字分数会被自动识别（如 zoxide 的 `--score`）；否则分数为 `0`。
- 每个命令都作为单个可执行文件运行（不经过 shell），因此不支持管道和重定向。
- 设置任意一个命令都会从内置存储切换到外部后端。省略的字段会回退到 zoxide 的默认值（`zoxide query --list --score`、`zoxide query {}`、`zoxide add {}`、`zoxide remove {}`）。不配置或为空的 `[frecency]` 表使用内置存储。
- `sesh list` 输出中的来源标签仍为 `zoxide`，因此读取 `--json` 输出的现有集成可以继续工作。

### Schema（编辑器自动补全）

Sesh 为 `sesh.toml` 提供了一个 [JSON Schema](https://json-schema.org/)，可以在编辑器中启用自动补全、校验和文档提示。它适用于任何支持 [taplo](https://taplo.tamasfe.dev/) TOML 语言服务器的编辑器。

#### 快速设置

将以下行添加到 `sesh.toml` 的顶部：

```toml
#:schema https://github.com/joshmedeski/sesh/raw/main/sesh.schema.json
```

就这样！Taplo 会读取该指令并自动应用 schema。

#### Neovim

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

### 黑名单

您可能希望将某些 tmux 会话列入黑名单，使其不显示在结果中。例如，您可能希望从结果中排除 `scratch` 目录。

```sh
blacklist = ["scratch"]
```

如需显示被列入黑名单的会话以便管理，请向 `sesh list` 传入 `-b`（或 `--blacklisted`）。它可以与来源标志组合使用，因此 `sesh list -b -t` 只列出被列入黑名单的运行中会话。

### 目录长度

控制会话名称使用的目录组件数量。默认为 1（仅目录的基本名称）。

```toml
dir_length = 2  # 使用最后两个目录："projects/sesh" 而不是 "sesh"
```

> [!NOTE]
> 与 [tmux-floax](https://github.com/omerxx/tmux-floax) 配合使用效果很好

### Jujutsu (jj) 仓库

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

### 会话名称替换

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

### 排序

如果您想更改显示的会话顺序，可以在 `sesh.toml` 文件中配置 `sort_order`

```toml
sort_order = [
    "tmuxinator", # 首先显示
    "config",
    "running",
    "zoxide", # 最后显示
]
```

默认顺序是 `running`、`config`、[自定义来源](#自定义来源)（tmuxinator 在前），然后是 `zoxide`。`sort_order` 只决定已列出来源的顺序；要更改列出哪些来源，请使用 [`default_sources`](#自定义来源)。

`running` 是 sesh 当前驱动的[多路复用器](#多路复用器)中此刻存在的所有会话，无论是 tmux、herdr、herdr-app 还是 rex。它取代了 `tmux` 来源名称；`tmux` 在 `sort_order`、`--icons-exclude` 中以及作为 `--tmux`（现为 `--running`、`-t`）仍然可用，但已弃用。同样，`--panes` 列出的窗格属于 `pane` 来源，`tmux-pane` 是它已弃用的别名。`sesh list --json` 和 `{source}` 格式占位符仍然报告旧名称（`tmux` 和 `tmux-pane`），因此现有集成可以继续工作。

如果您只关心特定会话类型的顺序，可以省略它们。

```toml
sort_order = [
  "config", # 结果顺序：config, running, tmuxinator, zoxide
]
```

#### 将多个来源合并为一个按分数排序的组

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

#### 组分隔线

一旦来源交错排列，仅凭位置就很难看出活动 tmux 会话与其他内容之间的边界。
`group_separator` 会在选择器中的各 `sort_order` 组之间绘制一条淡色分隔线：

```toml
[picker]
group_separator = true
```

分隔线永远不可选中，光标会直接跳过它。在筛选时它会被隐藏，因为此时结果按匹配质量重新排序，
各组不再对应连续的区间。

### 缓存

> [!WARNING]
> 此功能为实验性功能，可能无法按预期工作。

Sesh 可以缓存会话列表以加快重复调用。缓存是可选的，默认禁用。启用后，sesh 会将较慢的数据源（[自定义来源](#自定义来源)和外部 [frecency 后端](#自定义-frecency-后端fasdautojump-等)）的结果存储在 `$XDG_CACHE_HOME/sesh/sessions.v2.gob`（默认为 `~/.cache/sesh/sessions.v2.gob`），并使用 TTL 为 5 秒的 stale-while-revalidate 策略。内置 frecency 存储只需读取一个文件，与缓存一样快，因此始终实时列出：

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

fzf 选择器中的终止绑定（如上例中的 `ctrl-d`）无需 `sesh cache refresh`：下一次 `sesh list` 会实时读取 tmux 会话。

#### 缓存多路复用器会话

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

rex：[Rex 插件](#rex-插件)会自动执行这些刷新。

### 选择器 TUI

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

`alias_auto_connect_delay` 和 `alias_filter_prefix` 用于调整别名 —— 请参阅 [会话别名](#会话别名)。

#### 选择器按键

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

#### 自定义图标

当 `show_icons = true` 时，每一行都会显示一个表示会话来源的图标 —— tmux、config、zoxide、tmuxinator 或自定义来源。它表示会话是在哪里找到的，而不是它是什么，因此 `[[session]]` 和 `[[wildcard]]` 块可以指定自己的图标。它可以是任意字符串：nerd font 字形或 emoji。

```toml
[[session]]
name = "sesh"
path = "~/c/sesh"
icon = ""

[[session]]
name = "notes"
path = "~/second-brain"
icon = "📓"

[[wildcard]]
pattern = "~/c/work/*"
icon = "🏠"
```

```
>  sesh
  📓 notes
  🏠 work-api
   dotfiles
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

#### 来源图标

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
| `<name>` | 同名 [`[[source]]`](#自定义来源) 的行 | `` | `white` |

正在运行的会话使用 sesh 当前驱动的[多路复用器](#多路复用器)对应的图标，因此在 Rex 上应修改 `rex`，而不是 `tmux`。如果您在多个多路复用器之间切换，请分别设置：

```toml
[icons]
tmux = { icon = "", color = "magenta" }
herdr = { icon = "🐑" }
herdr-app = { icon = "🐑", color = "green" }
rex = { icon = "🦖", color = "bright-magenta" }
zoxide = { icon = "📁" }
config = { color = "bright-yellow" }
```

`color` 可以是 `black`、`red`、`green`、`yellow`、`blue`、`magenta`、`cyan`、`white` 或某个 `bright-*` 变体，具体色调由您的终端主题决定。未知的来源或颜色会在加载配置时报错。

与按会话设置的图标不同，来源图标同时适用于 `sesh list --icons` 和选择器，`sesh connect` 会将其去除。只要图标中不含空格，按第一个空格拆分的脚本（fzf 的 `{2..}`）就能继续工作。在选择器中，`[[session]]`、`[[wildcard]]` 或 `[[worktree]]` 的图标仍然优先于来源图标。

#### 以筛选条件启动

`--query`（`-q`）会在打开选择器时预先填好筛选内容，这对于将列表限定在部分会话的 tmux 键位绑定非常方便：

```sh
bind-key "P" display-popup -h 90% -w 50% -E "sesh picker -q work/"
```

查询内容的效果与您手动输入完全相同，因此会话加载后列表会立即被缩小，按退格键又会放宽。前缀符号同样有效 —— `-q '#'` 会直接进入 [按编号跳转](#按编号跳转)，`-q /` 会进入 [别名模式](#会话别名)。

只匹配到一个会话的查询不会自动连接；选择器会打开并高亮该行，等待您按 <kbd>enter</kbd>。在开启 `alias_auto_connect` 时完整拼出别名的查询也不会自动连接 —— 自动连接只奖励真正手动输入的情况，因此脚本化的 `--query` 永远不会连接到您没有看到的地方。

此选项仅对单次调用有效，没有对应的 `[picker]` 配置：默认查询会在每次启动时悄悄隐藏会话。

#### 按编号跳转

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

#### 移除一行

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

在 tmux 行上，它会运行 `tmux kill-session`，这相当于内置启动器版本的 [fzf 设置](#fzf) 中的 <kbd>ctrl+d</kbd> 绑定：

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

zoxide 移除会从内置 frecency 存储中删除该目录，或运行您设置的 `remove_command` —— 请参阅 [自定义 frecency 后端](#自定义-frecency-后端fasdautojump-等)。当 `cache = true` 时，移除 zoxide 条目之后还会重写缓存，因此下次启动时不会再列出刚刚移除的内容。终止 tmux 会话无需重写，因为 tmux 会话不会被缓存。

#### 预览窗格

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

### 默认会话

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

### 会话配置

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

会话还可以设置 `icon` 来替换它在选择器中的来源图标 —— 请参阅 [自定义图标](#自定义图标)。

会话还可以设置 `scripts` 来覆盖 `sesh scripts` 检测到的脚本 —— 请参阅 [运行项目脚本](#运行项目脚本)。

### 会话别名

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

#### 浏览别名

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

### 路径替换

如果要在启动或预览命令中使用所选会话的路径，可以使用 `{}` 占位符。  
在运行命令时，它将被替换为会话的路径。

一个使用示例是以下内容，其中 `tmuxinator` default_project 使用路径作为键/值对，使用 [ERB 语法](https://github.com/tmuxinator/tmuxinator?tab=readme-ov-file#erb)：

```toml
[default_session]
startup_command = "tmuxinator start default_project path={}"
preview_command = "eza --all --git --icons --color=always {}"
```

### 多个窗口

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

#### 窗格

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

### 通配符配置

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
| `icon` | 匹配的会话在选择器中显示的图标 —— 请参阅 [自定义图标](#自定义图标) |

**注意：** 模式使用 Go 的 `filepath.Match` 语法，支持 `*`（任意序列）、`?`（单个字符）和 `[...]`（字符类）。您也可以在模式末尾使用 `/**` 进行递归匹配 —— `~/projects/**` 匹配 `~/projects/foo`、`~/projects/foo/bar` 以及任何更深层的嵌套。单个 `*` 只匹配一层：`~/projects/*` 匹配 `~/projects/foo`，但不匹配 `~/projects/foo/bar`。显式的 `[[session]]` 配置始终优先于通配符匹配。如果有多个通配符匹配，配置中排在最前的优先。

### Worktree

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
在 tmux 外部使用 `--switch` 调用时，`sesh` 会将活动的 tmux 客户端切换到新会话，并（在 macOS 上）激活 `terminal` 应用。

##### Jujutsu (jj) 仓库

当 `path` 包含 `.jj` 目录（仅 jj 或共置仓库）时，`sesh worktree` 会创建 jj workspace 而不是 git worktree：

- 对于 issue，运行 `jj workspace add --name <number> -r <base_branch>`，然后在新的工作副本提交上创建一个按
  `branch_template` 命名的 bookmark。提交时请使用 `jj bookmark set` 移动它。
- git 形式的 `base_branch`（`origin/main`）会被转换为 `main@origin`；包含 `@` 或 `(` 的值
  （`main@origin`、`trunk()`）会作为 revset 原样使用。
- 对于他人的 PR，使用 `jj git fetch --branch` 获取 PR 分支并在其上添加 workspace。来自 fork 的 PR
  会先添加一个以 fork 所有者命名的远程仓库。重新连接时会再次获取并在更新后的 head 上运行 `jj new`。
- `sesh worktree browse --pr` 按 bookmark 名称查找 PR，找不到时回退到 workspace 的 PR 编号。

##### `create_command` 与 `startup_command`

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

#### 从浏览器连接到 worktree（macOS）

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

URL 中的 `org/repo`（或 GitLab 的 `group/project`）会按 `repo` 与您的 `[[worktree]]` 条目匹配。
支持 GitHub 的 `/issues/N` 和 `/pull/N` 以及 GitLab 的 `/-/issues/N` 和 `/-/merge_requests/N`
URL，包括自定义主机。仅限 macOS。

在其他平台上，您可以复制浏览器 URL，然后将其作为位置参数粘贴，或使用 `--clipboard` 标志。

#### 从剪贴板连接到 worktree

`--clipboard`（`-l`）改为从系统剪贴板读取 issue/PR 引用，并接受 URL 或纯编号：

```bash
sesh worktree connect --clipboard   # 或：sesh wt c -l
```

与 `--browser` 一样，URL 引用的 `org/repo` 会按 `repo` 与您的 `[[worktree]]` 条目匹配，
`--repo` 会覆盖它。

在 Linux 上，`--clipboard` 在 Wayland 下通过 `wl-paste`（来自 `wl-clipboard`）读取，
在 X11 下回退到 `xclip` 或 `xsel`；请安装其中之一。在没有剪贴板的会话中 —— 无头服务器，
或没有 `DISPLAY` 的 SSH tmux —— `--clipboard` 会报错。

#### 在浏览器中打开 worktree 的 issue 或 PR

`sesh worktree browse` 方向相反：从您当前聚焦的 tmux 会话出发，打开该 worktree 所属的 issue。
在 tmux 内部它使用调用所在的会话；从外部（Leader Key 或 Raycast 绑定）调用时，它使用 sesh 解析出的客户端上的会话。

```bash
sesh worktree browse           # 打开 https://github.com/<repo>/issues/<n>
sesh worktree browse --pr      # 打开该 worktree 分支对应的 PR（通过 gh）
sesh worktree browse --print   # 打印 URL 而不是打开它
```

设置了 `[browser].application` 时（macOS），URL 会在该应用中打开，否则在系统默认浏览器中打开。
当编号是 PR 时，GitHub 会将 `/issues/<n>` 重定向到 `/pull/<n>`，因此他人 PR 的检出无需 `--pr` 也能正常工作。

#### 列出 worktree 及其 issue 标题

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

#### 交互式选择 worktree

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

### 列出配置

如果未提供任何标志，会话配置将默认加载（在 tmux 会话之后和 zoxide 结果之前返回）。如果要显式列出它们，可以使用 `-c` 标志。

```sh
sesh list -c
```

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
