# 会话画板

给每个会话一块 Excalidraw 画板：你和模型在同一张图上画，互相看得见。

![会话画板](./diagram.svg)

- **都能直接改**：模型画的框、箭头、文字都是真的 Excalidraw 元素，拖动、改字、换色都行
- **模型看得见**：`board_view` 给它一张带坐标网格的截图，`board_read` 给它元素清单和你选中的部分
- **Mermaid 变成图形**：`board_mermaid` 把 Mermaid 摆成可编辑的图形，默认放在已有内容旁边
- **一个会话一个文件**：存成 `boards/<会话>.excalidraw`，第一次画才创建，删会话时一起删
- **只读会话只能看**：只读会话只有 `board_read` 和 `board_view`

看图和转 Mermaid 需要桌面窗口开着。关闭此扩展只移除模型的工具，画板照常可用。
