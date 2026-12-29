---
title: 安装
description: 使用包管理器安装 sesh 并设置 shell 补全
order: 1
---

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

## 更新 sesh

请使用安装 sesh 时所用的工具进行更新，方法与更新其他软件相同。以 Homebrew 为例：

```sh
brew upgrade sesh
```

如果您是通过 Go 安装或下载软件包安装的，请重复上面的安装步骤以获取最新版本。运行 `sesh --version` 可查看当前版本。

## 升级通知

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
