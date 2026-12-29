---
title: Installation
description: Install sesh with your package manager and set up shell completion
order: 1
---

<details>
  <summary>Homebrew</summary>

To install sesh, run the following [homebrew](https://brew.sh/) command:

```sh
brew install sesh
```

</details>

<details>
  <summary>Arch Linux AUR</summary>

To install sesh, run the following [yay](https://aur.archlinux.org/packages/yay) command:

```sh
yay -S sesh-bin
```

</details>

<details>
  <summary>Fedora (Copr)</summary>

Sesh is available from the [buckaroogeek/Tmux_sesh](https://copr.fedorainfracloud.org/coprs/buckaroogeek/Tmux_sesh/) Copr repository (Fedora and EPEL 10):

```sh
sudo dnf copr enable buckaroogeek/Tmux_sesh
sudo dnf install tmux-sesh
```

</details>

<details>
  <summary>openSUSE (zypper)</summary>

Add the sesh RPM repository so `zypper up` keeps sesh current:

```sh
sudo zypper addrepo --refresh https://joshmedeski.github.io/sesh/rpm/sesh.repo
sudo zypper install sesh
```

The repository only hosts the latest release. To roll back, install an older `.rpm` from the [releases page](https://github.com/joshmedeski/sesh/releases) and lock it so `zypper up` leaves it alone:

```sh
sudo zypper install --oldpackage ./sesh_*_linux_amd64.rpm
sudo zypper addlock sesh
```

Run `sudo zypper removelock sesh` to resume updates.

</details>

<details>
  <summary>Fedora / RHEL (dnf)</summary>

Add the sesh RPM repository so `dnf upgrade` keeps sesh current:

```sh
# Fedora 41+ (dnf5)
sudo dnf config-manager addrepo --from-repofile=https://joshmedeski.github.io/sesh/rpm/sesh.repo
sudo dnf install sesh

# RHEL / Rocky / Alma 9+ (dnf4)
sudo dnf install dnf-plugins-core
sudo dnf config-manager --add-repo https://joshmedeski.github.io/sesh/rpm/sesh.repo
sudo dnf install sesh
```

If you installed `tmux-sesh` from Copr, run `sudo dnf remove tmux-sesh` first.

The repository only hosts the latest release. To roll back, download an older `.rpm` from the [releases page](https://github.com/joshmedeski/sesh/releases), downgrade to it, and lock it so `dnf upgrade` leaves it alone:

```sh
sudo dnf downgrade ./sesh_*_linux_amd64.rpm
sudo dnf versionlock add sesh
```

On dnf4, `versionlock` needs `sudo dnf install python3-dnf-plugin-versionlock`. Run `sudo dnf versionlock delete sesh` to resume updates.

</details>

<details>
  <summary>RPM / DEB packages</summary>

Download the `.rpm` or `.deb` for your architecture from the [latest release](https://github.com/joshmedeski/sesh/releases/latest), then install it with your package manager:

```sh
# openSUSE
sudo zypper install ./sesh_*_linux_amd64.rpm

# Fedora / RHEL
sudo dnf install ./sesh_*_linux_amd64.rpm

# Debian / Ubuntu
sudo apt install ./sesh_*_linux_amd64.deb
```

Replace `amd64` with `arm64` or `386` as needed.

</details>

<details>
  <summary>Go</summary>

Alternatively, you can install Sesh using Go's go install command:

```sh
go install github.com/joshmedeski/sesh/v2@latest
```

This will download and install the latest version of Sesh. Make sure that your Go environment is properly set up.

</details>

<details>
  <summary>Conda</summary>

To install sesh, run **one** of the following commands, depending on your setup:

- Conda/(micro)mamba users

```sh
# Replace with mamba/micromamba if required
conda -c conda-forge install sesh
```

- Pixi users

```sh
pixi global install sesh
```

</details>

<details>
  <summary>Nix</summary>

See the [nix package directory](https://search.nixos.org/packages?channel=unstable&show=sesh&from=0&size=50&sort=relevance&type=packages&query=sesh) for instructions on how to install sesh through the nix platform.

Home Manager users can enable the [`programs.sesh`](https://nix-community.github.io/home-manager/options.xhtml#opt-programs.sesh.enable) module, which installs sesh and writes `sesh.toml` from `programs.sesh.settings`:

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

**Note:** Do you want this on another package manager? [Create an issue](https://github.com/joshmedeski/sesh/issues/new) and let me know!

## Update sesh

Update sesh with the same tool you installed it with, the way you update everything else. With Homebrew, for example:

```sh
brew upgrade sesh
```

If you installed with Go or downloaded a package, repeat the install steps above to get the latest version. Run `sesh --version` to check which version you have.

## Upgrade notifications

When a newer release is out, `sesh picker` shows it under the filter and `sesh --version` prints it to stderr, along with how to upgrade (`brew upgrade sesh`, `go install`, or a link to the release). Sesh asks GitHub at most once a day and caches the answer at `$XDG_CACHE_HOME/sesh/latest-release.v1.json`. Nix installs never show it, since Nix manages the upgrade. Set `SESH_NO_UPDATE_NOTIFIER=1` to turn it off.

## Shell Completion

Sesh supports shell completion (tab completion) for Bash, Zsh, Fish, and PowerShell. This helps you discover commands, flags, and arguments by pressing the Tab key.

<details>
  <summary>Bash</summary>

```sh
# Generate completion script
sesh completion bash > sesh-completion.bash

# Install system-wide (recommended)
sudo cp sesh-completion.bash /etc/bash_completion.d/

# Or install user-only
mkdir -p ~/.local/share/bash-completion/completions
cp sesh-completion.bash ~/.local/share/bash-completion/completions/sesh

# Reload your shell
source ~/.bashrc
```

</details>

<details>
  <summary>Zsh</summary>

```sh
# Generate completion script
sesh completion zsh > _sesh

# Install system-wide (recommended)
sudo mkdir -p /usr/local/share/zsh/site-functions
sudo cp _sesh /usr/local/share/zsh/site-functions/

# Or install user-only
mkdir -p ~/.zsh/completions
cp _sesh ~/.zsh/completions/
echo 'fpath=(~/.zsh/completions $fpath)' >> ~/.zshrc
echo 'autoload -U compinit && compinit' >> ~/.zshrc

# Reload your shell
source ~/.zshrc
```

</details>

<details>
  <summary>Fish</summary>

```sh
# Generate and install completion
sesh completion fish > ~/.config/fish/completions/sesh.fish

# Reload fish configuration
source ~/.config/fish/config.fish
```

</details>

<details>
  <summary>PowerShell</summary>

```powershell
# Generate completion script
sesh completion powershell > sesh.ps1

# Create PowerShell profile directory if it doesn't exist
mkdir -p (Split-Path $PROFILE)

# Add to PowerShell profile
Add-Content $PROFILE ". /path/to/sesh.ps1"

# Reload PowerShell
& $PROFILE
```

</details>

After setting up completion, you can press Tab while typing `sesh` to see available commands, flags, and arguments.
