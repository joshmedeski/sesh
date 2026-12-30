---
title: Frecency 排名
description: sesh 如何对目录排名，以及如何使用 zoxide 或其他后端
order: 9
---

Sesh 按 frecency（您使用目录的频率和最近程度）对目录排名，并将它们列在会话之后。排名保存在纯文本文件 `$XDG_DATA_HOME/sesh/frecency.txt`（默认为 `~/.local/share/sesh/frecency.txt`）中，格式和评分方式与 [zoxide](https://github.com/ajeetdsouza/zoxide) 的 `db.txt` 相同。无需任何其他工具，列出或连接时也不会启动额外的进程。

Sesh 从您连接的目录中学习。每次 `sesh connect` 都会记录一次访问，因此请通过 sesh 打开目录，而不是 `cd` 进入：您工作的目录会拥有自己的会话，回到它只需一次连接。新目录在您第一次连接到它之后就会出现在列表中，例如 `sesh connect ~/c/new-project`。

如果还想对您 `cd` 进入的目录排名，请[继续使用 zoxide 作为后端](#从-zoxide-迁移)。它的 shell 钩子会继续学习，sesh 会列出它的排名。

这些行仍保留来源标签 `zoxide`（用于 `-z`、`--json`、`sort_order`、图标等），因此现有的配置和脚本可以继续工作。

## 从 zoxide 迁移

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

## 自定义 frecency 后端（fasd、autojump 等）

Sesh 使用其[内置 frecency 存储](frecency.md)对目录排名，但您可以通过在 `[frecency]` 表中覆盖命令，将其指向 [zoxide](https://github.com/ajeetdsouza/zoxide)、[fasd](https://github.com/clvv/fasd)、[fasder](https://github.com/khwang0/fasder)、[autojump](https://github.com/wting/autojump) 或 [memy](https://github.com/xvello/memy) 等外部工具。这对于同时跟踪文件 _和_ 目录的工具很有用，而 zoxide 只跟踪目录。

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
