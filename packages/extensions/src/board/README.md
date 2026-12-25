# 会话画板

给每个会话配一块可共同编辑的 Excalidraw 白板：AI 画的每个框和箭头都是真图形，你随时能拖、能改字、能换色，它也能「看」着图帮你调排版。

![会话画板](./diagram.svg)

## 它能帮你干嘛？

就像和搭档围着同一块玻璃白板讨论：以前 AI 只能发一张死板的图片，现在它直接把**能拖动的框、能连线的箭头、能改字的标签**摆在白板上。哪里不顺眼，你随手挪一挪，再让它「看一眼我改的布局」，它会带着坐标网格截图自查。

### 试试这样对 AI 说

- 「在画板上画出登录鉴权的流程图，客户端、网关和数据库用箭头连起来。」
- 「把下面这段 Mermaid 时序图铺到画板上，我要自己拖位置改字。」
- 「看一眼现在画板上的排版，把挤在一起的两个框拉开一点。」

每个会话拥有独立画板，第一次落笔时自动创建，删会话时一起清理。

<details>
<summary>工具与参数速查表（进阶）</summary>

| 工具名          | 作用                                                     | 关键参数 / 限制                                                                                                                                                                                                    |
| --------------- | -------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `board_read`    | 读取画板所有精简元素、`rev` 与用户当前选中项             | 无必填参数；桌面窗口未连接时仍返回元素清单（选中项为空）                                                                                                                                                           |
| `board_add`     | 批量绘制可编辑图元（默认画在现有内容旁）                 | 必填 `elements`（1–500 个，每项须含 `type`）；可选 `expectedRev`、`id`、`x`/`y`、`width`（默认适配文字且 ≥160）、`height`（默认 80）、`label`/`text`、`fromId`/`toId`、`points`、`groupId`、`children`（仅 frame） |
| `board_update`  | 按 `id` 局部修改元素属性（移动时标签与绑定箭头自动跟随） | 必填 `patches`（1–500 个，每项须含 `id`）；可选 `expectedRev`、`text`（空串删标签）、样式字段                                                                                                                      |
| `board_remove`  | 按 `id` 删除元素，或清空整块画板                         | 可选 `ids`（最多 500 个）、`clear`（会连你画的内容一起清空）、`expectedRev`                                                                                                                                        |
| `board_mermaid` | 把 Mermaid 代码转为可编辑图元（默认追加在现有内容旁）    | 必填 `code`（1–50,000 字符）；可选 `replace`（默认 `false`）                                                                                                                                                       |
| `board_view`    | 获取带坐标网格的画板截图，方便 AI 校验排版               | 可选 `gridStep`（20–1000 像素，默认 `100`）                                                                                                                                                                        |

支持的图形与样式上限：

- 图形类型（`BOARD_SHAPES`）：`rectangle`、`ellipse`、`diamond`、`text`、`arrow`、`line`、`frame`。
- 填充风格（`BOARD_FILL_STYLES`）：`hachure`、`cross-hatch`、`solid`、`zigzag`；描边风格（`BOARD_STROKE_STYLES`）：`solid`、`dashed`、`dotted`。
- 线条粗糙度 `roughness`：0（平直）、1（手绘）、2（潦草）；默认字号 `fontSize: 20`。
- 画板硬上限：`BOARD_ELEMENTS_MAX = 5,000`、`BOARD_BATCH_MAX = 500`、`BOARD_TEXT_MAX = 20,000`、`BOARD_MERMAID_MAX = 50,000`。
- Mermaid 的流程图、时序图、类图、ER 图、状态图可转为可编辑图元；其余类型可能作为图片放入。

</details>

<details>
<summary>权限边界、安全护栏与关闭影响</summary>

- **文件落盘位置**：每会话一个 `boards/<sessionId>.excalidraw` 文件，首次写入才创建，删除会话时同步删除。
- **版本防覆盖**：`board_add` / `board_update` / `board_remove` 支持传入 `expectedRev`（内容 sha256 前 16 位），画板期间被改过则拒绝写入；若 `board_add` 的 `id` 已被占用，会自动重命名并在 `idMap` 中回报。
- **删除语义**：删掉图形会连带删掉它的文字标签，指向它的箭头保留但自动断开绑定；`clear: true` 仅在用户明确要求时使用。
- **只读会话与窗口依赖**：
  - 只读会话仅拥有 `BOARD_READ_TOOLS`（`board_read`、`board_view`）；可写会话拥有全部 6 个工具。
  - `board_view` 与 `board_mermaid` 需要桌面窗口保持连接；未连接时 `board_read` 与 `board_add` 仍可正常工作。
- **关闭扩展的影响**：仅移除 AI 的画板工具，你自己的画板内容与交互编辑照常可用。

</details>

<details>
<summary>人机共画闭环（Mermaid）</summary>

```mermaid
flowchart LR
    U["用户"] -->|"拖动 / 改字 / 选中"| B["boards/会话.excalidraw"]
    A["AI 代理"] -->|"board_add / board_mermaid"| B
    B -->|"board_read (清单 + 选中项)"| A
    B -->|"board_view (坐标网格截图)"| A
    A -->|"board_update (微调排版)"| B
```

</details>
