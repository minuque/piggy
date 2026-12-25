# 每日笔记

你和 AI 共用同一本按天整理的普通 Markdown 笔记本：它能翻阅、搜索、往文末补一笔，也能帮你处理页边批注，但永远不会抢你的光标或覆盖新写的内容。

![每日笔记](./diagram.svg)

## 它能帮你干嘛？

就像和搭档共用一本活页手账：每天一页，用任何编辑器都能打开。你在上面打字时，AI 会礼貌地避开你正在写的段落；想改哪一行或勾掉待办，必须先看清最新版本号，绝不悄悄盖掉你的文字。

### 试试这样对 AI 说

- 「看看今天的笔记，把刚才讨论的 3 条决定补到末尾。」
- 「搜一下我最近哪些笔记提过『发版』，列出还没勾完的待办。」
- 「按我在今天笔记里留的批注把那句话改清楚，改完把批注标为已解决。」

你的批注单独放在旁路文件里，**不会**把正文弄脏。

<details>
<summary>工具与参数速查表（进阶）</summary>

| 工具名                  | 作用                                                    | 关键参数 / 限制                                                                                                                                              |
| ----------------------- | ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `daily_read`            | 读取某天的 Markdown 正文、当前 `rev` 版本号及未解决批注 | 可选 `date`（`YYYY-MM-DD`，默认本机今天）                                                                                                                    |
| `daily_list`            | 列出最近笔记摘要（含待办与批注计数），或全文关键词搜索  | 可选 `query`（所有词须同时出现）、`limit`（1–200，默认 30）                                                                                                  |
| `daily_edit`            | 编辑笔记：追加、唯一替换或勾选待办                      | 必填 `mode`（`append` / `replace` / `toggle_todo`）；可选 `date`、`text`、`oldText`、`newText`、`done`、`expectedRev`（`replace` 和 `toggle_todo` **必填**） |
| `daily_comment_resolve` | 把已处理完成的批注标记为已解决                          | 必填 `comment`（来自 `daily_read` 的批注 ID）；可选 `date`                                                                                                   |

数据上限与说明：

- 正文上限 `DAILY_CONTENT_MAX = 400,000` 字符；单条批注上限 `DAILY_COMMENT_MAX = 10,000` 字符。
- `rev` 为正文内容 sha256 的前 16 位；笔记不存在时为空串，`append` 会自动创建。
- `replace` 要求 `oldText` 在全文中唯一匹配，`newText` 传空串即删除该段。
- `toggle_todo` 省略 `done` 时自动翻转勾选状态，传入布尔值则设为指定状态。

</details>

<details>
<summary>权限边界、安全护栏与关闭影响</summary>

- **双层防覆盖保护**：
  - `rev_mismatch`：笔记在 AI 读取后又被改动过，编辑会被拒绝并附带最新 `rev`，强制先重读。
  - `human_editing_paragraph`：你光标正停留在某一段落时，AI 无法修改该段。
- **文件落盘位置**：
  - 正文：`daily/YYYY-MM-DD.md`（纯文本 Markdown，任何编辑器均可直接打开）。
  - 批注旁路文件：`daily/.meta/YYYY-MM-DD.comments.json`（与正文完全分离）。
- **只读会话边界**：只读会话仅拥有 `DAILY_READ_TOOLS`（`daily_read`、`daily_list`）；普通可写会话与 Piggy 顶层会话才拥有全部 4 个 `DAILY_TOOLS`（含编辑与解决批注）。
- **关闭扩展的影响**：仅移除 AI 的每日笔记工具，你自己的所有笔记与批注文件照常可读可写。

</details>

<details>
<summary>协作与冲突拦截流程（Mermaid）</summary>

```mermaid
flowchart LR
    U["你正在写笔记"] --> N["daily/YYYY-MM-DD.md"]
    C["页边批注"] -.->|"旁路存储"| M["daily/.meta/*.comments.json"]
    A["AI 代理"] -->|"1. daily_read"| N
    A -->|"2. daily_edit (附带 rev)"| G{"冲突检查"}
    G -->|"光标锁定 / 版本过期"| X["拒绝覆盖并返回新 rev"]
    G -->|"安全通过"| N
    A -->|"3. daily_comment_resolve"| M
```

</details>
