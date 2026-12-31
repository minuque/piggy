# 本轮产物

每轮回复结束后，自动汇总 AI 在本轮显式编辑或生成的文件、图片与画板，以一张紧凑卡片呈现。纯聊天或只读工具回合保持静默。

![本轮产物](./diagram.svg)

## 日常怎么用

- **只收显式产物**：仅采集本轮 `edit`、`write`、`generate_images` 与画板写入工具（`board_add`、`board_update`）的结果，不扫描 bash，也不做全仓 Git 快照。
- **自动去重**：同一文件、图片或会话画板在单轮内被多次更新时，卡片里只保留一条记录。
- **纯聊天静默**：本轮没有修改文件或生成图片/画板时，不会发送任何汇总卡片。
- **随时可关**：默认开启，可在扩展设置里关闭；关闭并重载会话后零残留。

<details>
<summary>实现与降级策略</summary>

| 产物来源                         | 归类                  | 行数与标识                                                                                            |
| -------------------------------- | --------------------- | ----------------------------------------------------------------------------------------------------- |
| `edit` / `write`                 | `files`               | 工作区内相对路径；Git 仓库尝试 `git diff --numstat` / 未跟踪行统计，失败或非 Git 目录静默降级为 `0/0` |
| `generate_images`                | `artifacts` (`image`) | 读取 `details.subject.images[].path`，按规范化路径去重                                                |
| MCP 生图（含 `codemode` 内调用） | `artifacts` (`image`) | 读取结果里报告的保存路径；自查截图不算产物                                                            |
| MCP 生成语音、视频               | `artifacts` (`file`)  | 同样读取结果里报告的保存路径；音乐与音效不收集                                                        |
| `board_add` / `board_update`     | `artifacts` (`board`) | 以当前会话 ID 去重，合并为一颗「会话画板」入口                                                        |

- 只使用 Pi 公开 Extension API：监听 `agent_start`、`tool_result`、`agent_end`、`session_shutdown`，通过 `pi.sendMessage(..., { triggerTurn: false })` 发送 `diff_summary` 受控卡片。
- 失败工具调用（`isError: true`）不会记入产物；单类产物上限 30 项。

</details>
