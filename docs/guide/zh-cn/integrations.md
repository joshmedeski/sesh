---
title: 集成
description: 在浏览器、Raycast、Ulauncher、Walker 和编码 agent 中使用 sesh
order: 11
---

## Raycast 扩展

适用于 [Raycast](https://www.raycast.com/) 的 [sesh 配套扩展](https://www.raycast.com/joshmedeski/sesh) 使在终端外使用 sesh 变得容易。

请记住以下限制：

- 在使用扩展之前，tmux 必须正在运行
- 扩展会缓存几秒钟的结果，因此可能不总是最新的

<a title="Install sesh Raycast Extension" href="https://www.raycast.com/joshmedeski/sesh"><img src="https://www.raycast.com/joshmedeski/sesh/install_button@2x.png?v=1.1" height="64" alt="" style="height: 64px;"></a>

## 浏览器扩展

在终端中打开您正在查看的 GitHub 仓库、issue 或 pull request。安装方法和工作原理请参阅[浏览器扩展](browser-extension.md)。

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

该 skill 位于 [`skills/sesh/SKILL.md`](https://github.com/joshmedeski/sesh/blob/main/skills/sesh/SKILL.md)，并与 CLI 一起进行版本管理，因此 `npx skills update sesh` 会获取更新。如果想手动安装，请将该文件复制或符号链接到 `~/.claude/skills/sesh/SKILL.md`（或您的 agent 对应的 skills 目录）。
