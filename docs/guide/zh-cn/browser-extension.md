---
title: 浏览器扩展
description: 在终端中打开您正在查看的 GitHub 仓库、issue 或 pull request
order: 12
---

sesh 扩展会打开您正在查看的仓库、issue 或 pull request。点击工具栏按钮，或按 `⌘I`（Linux 上为 `Ctrl+I`），sesh 就会切换到相应的会话：

- **issue 和 pull request** 会打开对应的 worktree；如果不存在，会先创建它。这需要为仓库配置 `[[worktree]]` 块；如果没有配置，sesh 会改为打开仓库。
- **仓库的其他页面** 会打开主检出目录的会话。

## 安装

该扩展尚未上架 Chrome 应用商店，因此需要自行构建。您需要 sesh、[just](https://just.systems) 和 [pnpm](https://pnpm.io)。

**1. 构建扩展**，在 sesh 仓库的检出目录中运行：

```sh
git clone https://github.com/joshmedeski/sesh.git
cd sesh
just ext-build
```

**2. 允许浏览器启动 sesh：**

```sh
sesh browser install
```

**3. 在浏览器中加载扩展。** 打开 `chrome://extensions`，启用 **Developer mode**，选择 **Load unpacked**，并选中 `extension` 文件夹。在 Ardia 中，请改用 **Settings › Profiles › Extensions** 下的 **Load Unpacked Extension**。

该扩展支持 macOS 和 Linux 上的 Chrome、Chromium、Brave、Edge、Vivaldi 和 Helium，以及 macOS 上的 Arc 和 Ardia。

浏览器会为每个配置文件单独保存扩展，因此请在每个要使用它的配置文件中分别加载。`sesh browser install` 一次即可覆盖浏览器的所有配置文件。

## 状态卡片

每个 GitHub 仓库页面的左下角都会显示 sesh 图标。图标上的徽标表示您电脑上已有的内容：

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 0;">
<span style="position: relative; flex: none; width: 32px; height: 32px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="32" height="32" alt="" style="display: block; width: 32px; height: 32px; margin: 0; border-radius: 8px; box-shadow: 0 0 0 1px #3d444d;">
<svg viewBox="0 0 16 16" width="17" height="17" aria-hidden="true" style="position: absolute; right: -6px; bottom: -6px; display: block; width: 17px; height: 17px; margin: 0; border-radius: 50%; background: #3fb950; box-shadow: 0 0 0 2px #151b23; fill: none; stroke: #0d1117; stroke-linecap: round; stroke-linejoin: round;"><path d="M4.7 5.2 7.4 8l-2.7 2.8M8.8 11h2.6" stroke-width="1.7"></path></svg>
</span>
</div>

将鼠标悬停在图标上，或按 `⌥I`（Linux 上为 `Alt+I`），即可查看详细信息。点击卡片的任意位置即可打开会话。卡片会跟随系统的浅色或深色设置。

您会看到以下状态：

**绿色提示符：** 会话正在运行。

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<svg viewBox="0 0 16 16" width="17" height="17" aria-hidden="true" style="position: absolute; right: -6px; bottom: -6px; display: block; width: 17px; height: 17px; margin: 0; border-radius: 50%; background: #3fb950; box-shadow: 0 0 0 2px #151b23; fill: none; stroke: #0d1117; stroke-linecap: round; stroke-linejoin: round;"><path d="M4.7 5.2 7.4 8l-2.7 2.8M8.8 11h2.6" stroke-width="1.7"></path></svg>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">~/c/sesh/w/456</strong><br><span style="color: #9198a1;">Session sesh/w/456 is running</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Open worktree <span style="margin-left: 4px; color: #9198a1; font: 12px/1 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;">⌘+i</span></kbd>
</div>

**蓝色分支：** worktree 已在您的电脑上，但还没有会话。

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<svg viewBox="0 0 16 16" width="17" height="17" aria-hidden="true" style="position: absolute; right: -6px; bottom: -6px; display: block; width: 17px; height: 17px; margin: 0; border-radius: 50%; background: #4493f8; box-shadow: 0 0 0 2px #151b23; fill: none; stroke: #0d1117; stroke-linecap: round; stroke-linejoin: round;"><path d="M5.6 4.7h.01M5.6 11.3h.01M10.8 5.6h.01" stroke-width="3"></path><path d="M5.6 5v6M10.8 6c0 2.8-5.2 1.6-5.2 4.6" stroke-width="1.3"></path></svg>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">~/c/sesh/w/456</strong><br><span style="color: #9198a1;">Ready to open</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Open worktree <span style="margin-left: 4px; color: #9198a1; font: 12px/1 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;">⌘+i</span></kbd>
</div>

**蓝色文件夹：** 仓库已在您的电脑上，但还没有会话。

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<svg viewBox="0 0 16 16" width="17" height="17" aria-hidden="true" style="position: absolute; right: -6px; bottom: -6px; display: block; width: 17px; height: 17px; margin: 0; border-radius: 50%; background: #4493f8; box-shadow: 0 0 0 2px #151b23; fill: none; stroke: #0d1117; stroke-linecap: round; stroke-linejoin: round;"><path d="M4 5.2h3l1 1.2h4v4.8H4z" stroke-width="1" fill="#0d1117"></path></svg>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">~/c/sesh</strong><br><span style="color: #9198a1;">Ready to open</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Open repo <span style="margin-left: 4px; color: #9198a1; font: 12px/1 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;">⌘+i</span></kbd>
</div>

**黄色加号：** 该 issue 或 pull request 还没有 worktree。点击按钮即可创建。

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<svg viewBox="0 0 16 16" width="17" height="17" aria-hidden="true" style="position: absolute; right: -6px; bottom: -6px; display: block; width: 17px; height: 17px; margin: 0; border-radius: 50%; background: #d29922; box-shadow: 0 0 0 2px #151b23; fill: none; stroke: #0d1117; stroke-linecap: round; stroke-linejoin: round;"><path d="M8 4.6v6.8M4.6 8h6.8" stroke-width="1.7"></path></svg>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">joshmedeski/sesh</strong><br><span style="color: #9198a1;">No worktree yet</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Create worktree <span style="margin-left: 4px; color: #9198a1; font: 12px/1 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;">⌘+i</span></kbd>
</div>

**黄色箭头：** sesh 没有找到该仓库的检出目录。请先克隆它。

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<svg viewBox="0 0 16 16" width="17" height="17" aria-hidden="true" style="position: absolute; right: -6px; bottom: -6px; display: block; width: 17px; height: 17px; margin: 0; border-radius: 50%; background: #d29922; box-shadow: 0 0 0 2px #151b23; fill: none; stroke: #0d1117; stroke-linecap: round; stroke-linejoin: round;"><path d="M8 4.4v6.8M5 8.4l3 3 3-3" stroke-width="1.7"></path></svg>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">someone/other</strong><br><span style="color: #9198a1;">No checkout found on this machine</span></span>
</div>

**红色感叹号：** 浏览器已连接到 sesh，但出现了错误。

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<svg viewBox="0 0 16 16" width="17" height="17" aria-hidden="true" style="position: absolute; right: -6px; bottom: -6px; display: block; width: 17px; height: 17px; margin: 0; border-radius: 50%; background: #f85149; box-shadow: 0 0 0 2px #151b23; fill: none; stroke: #0d1117; stroke-linecap: round; stroke-linejoin: round;"><path d="M8 4.3v4.2" stroke-width="1.7"></path><path d="M8 11.4h.01" stroke-width="2.2"></path></svg>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">Something went wrong</strong><br><span style="color: #9198a1;">gh: could not resolve to a PullRequest with the number of 456</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Retry</kbd>
</div>

**紫色问号：** sesh 版本过旧，不支持此功能。点击按钮可查看更新方法。如果是扩展的版本较旧，卡片会提示您更新扩展。

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<svg viewBox="0 0 16 16" width="17" height="17" aria-hidden="true" style="position: absolute; right: -6px; bottom: -6px; display: block; width: 17px; height: 17px; margin: 0; border-radius: 50%; background: #ab7df8; box-shadow: 0 0 0 2px #151b23; fill: none; stroke: #0d1117; stroke-linecap: round; stroke-linejoin: round;"><path d="M6.1 6.1a1.95 1.95 0 1 1 2.9 1.7c-.7.4-1 .8-1 1.4" stroke-width="1.6"></path><path d="M8 11.7h.01" stroke-width="2.1"></path></svg>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">Update sesh to use this</strong><br><span style="color: #9198a1;">The extension needs the latest version of sesh</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">How to update</kbd>
</div>

**红色叉号：** 浏览器无法连接到 sesh。

<div style="box-sizing: border-box; display: flex; align-items: center; gap: 14px; width: fit-content; max-width: 100%; margin: 8px 0 24px; border: 1px solid #3d444d; border-radius: 12px; background: #151b23; color: #f0f6fc; font: 13px/1.45 -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif; padding: 10px;">
<span style="position: relative; flex: none; width: 34px; height: 34px;">
<img src="https://raw.githubusercontent.com/joshmedeski/sesh/main/extension/icons/48.png" width="34" height="34" alt="" style="display: block; width: 34px; height: 34px; margin: 0; border-radius: 7px; box-shadow: 0 0 0 1px #3d444d;">
<svg viewBox="0 0 16 16" width="17" height="17" aria-hidden="true" style="position: absolute; right: -6px; bottom: -6px; display: block; width: 17px; height: 17px; margin: 0; border-radius: 50%; background: #f85149; box-shadow: 0 0 0 2px #151b23; fill: none; stroke: #0d1117; stroke-linecap: round; stroke-linejoin: round;"><path d="M5.5 5.5l5 5M10.5 5.5l-5 5" stroke-width="1.7"></path></svg>
</span>
<span style="min-width: 0;"><strong style="color: inherit;">sesh not connected</strong><br><span style="color: #9198a1;">Native host has exited.</span></span>
<kbd style="flex: none; padding: 4px 10px; border: 1px solid #3d444d; border-radius: 6px; background: #212830; box-shadow: none; color: inherit; font: inherit; font-weight: 500; white-space: nowrap;">Retry</kbd>
</div>

如果设置了快捷键，按钮上会显示当前的快捷键。sesh 查询仓库时，徽标为灰色并显示旋转的圆弧；打开会话时，徽标为绿色并显示环绕的圆点。sesh 会在页面加载时以及您返回该标签页或浏览器窗口时查询仓库。查询不会更改您电脑上的任何内容。

工具栏按钮上的徽标会显示结果：`✓` 表示会话已打开，`!` 表示出错。将鼠标悬停在按钮上可查看错误信息。

## 工作原理

sesh 通过 git 远程仓库查找检出目录，查找范围包括 `[[worktree]]` 配置块、您访问过的目录以及正在运行的会话。如果配置中有该检出目录的 `[[session]]`，则会打开它。issue 和 pull request 支持的 GitHub 和 GitLab URL 与 [`sesh worktree connect`](worktrees.md) 相同。

`sesh browser install` 会在找到的每个浏览器中注册 sesh，使浏览器能够启动它。浏览器只在查询页面或打开会话时运行 sesh，不会有常驻进程，也不会打开端口。移动 sesh 或更改 `PATH` 后，请重新运行该命令。

## 设置和快捷键

需要在 `sesh.toml` 中设置的选项：

- `terminal`，让 sesh 能将您的终端置于最前面（macOS）
- `multiplexer`，如果您使用的不是 tmux。浏览器在终端之外启动 sesh，因此 `auto` 总是选择 tmux

要更改任一快捷键，请打开 `chrome://extensions/shortcuts`。在 Ardia 中，也可以通过 **Settings › Shortcuts** 下的 **Extension commands** 进入该页面。扩展启用时，它的快捷键会取代网页自身的快捷键，例如 GitHub 评论框中用于斜体的 `⌘I`。

## 隐私

该扩展不收集任何数据。它没有分析统计、没有账户，也没有自己的服务器。

在 GitHub 页面上，以及在您使用工具栏按钮或其快捷键的任何页面上，扩展会将该页面的 URL 传给您电脑上安装的 sesh。sesh 用它查找您的检出目录，并返回要在卡片上显示的仓库名称、路径和会话。扩展不会存储该 URL 或返回的内容，也不会将它们发送到其他任何地方。

打开 issue 或 pull request 时，sesh 可能会通过 `gh` CLI 向 GitHub 查询其详细信息，并使用您已在其中设置的登录信息。
