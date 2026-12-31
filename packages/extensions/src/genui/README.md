# 生成式UI

数字、对比和图片，AI 直接在对话里画给你看；问题光靠文字说不清时，把图和选项放在一起问你。

![生成式UI](./diagram.svg)

## 它能帮你干嘛？

- **看得懂**：图表、表格、关键数字、图片直接出现在对话流里，不用再读一大段罗列的数据。
- **问得清**：看着图选方案、填几个字段，提交后 AI 接着干。
- **随时能跳过**：可以点跳过，也可以不填表、直接在输入框打字回复；没有回答时，AI 不会当成你同意了。

### 试试这样对 AI 说

- 「把这几次压测的延迟画成图，标出最慢的接口。」
- 「三个方案的成本和耗时列成表，让我看着表选。」
- 「把改版前后的截图并排放出来，问我要哪一版。」

<details>
<summary>工具与组件速查表（进阶）</summary>

| 工具名        | 作用                                 | 等不等你       |
| ------------- | ------------------------------------ | -------------- |
| `render_ui`   | 展示界面，不能放输入组件             | 不等，立即返回 |
| `ask_with_ui` | 带界面提问，至少放一个选择或输入组件 | 等到你回应     |

| 组件                 | 类别 | 用途与上限                                                             |
| -------------------- | ---- | ---------------------------------------------------------------------- |
| `text`               | 展示 | Markdown 文字                                                          |
| `stat`               | 展示 | 一个关键数字，可带变化量和色调                                         |
| `table`              | 展示 | 最多 12 列 × 200 行                                                    |
| `chart`              | 展示 | 柱状、折线、饼图；最多 100 个标签 × 8 个系列，饼图 1 个系列、最多 8 片 |
| `svg`                | 展示 | 流程、结构等示意图；桌面端先查排版，不合格最多退回重画 2 次            |
| `image`              | 媒体 | 本地 PNG、JPEG、GIF、WebP，最大 20 MB，必须写 `alt`                    |
| `row` `group` `tabs` | 布局 | 并排、分组、2–6 个标签页                                               |
| `choice`             | 输入 | 2–8 个选项，可多选，默认必填                                           |
| `input`              | 输入 | 单行或多行文字，默认选填                                               |

一次最多 40 个元素、嵌套 4 层、共 64 KB。元素是扁平列表，容器用 `children` 写子元素的 `id`。参数不对会直接报错并写明是哪个元素、哪个字段，不会猜着改，也不会截断。

</details>

<details>
<summary>如何新增一个组件</summary>

1. 在 `components/` 新建一个文件，导出一份定义：`type`、`category`、`description`、`properties`、`required`、`normalize(raw, ctx)`、`summary(element)`。
2. 按类别补上专有部分：
   - `media`：`media.types`（MIME 到文件头识别函数）和 `media.maxBytes`。`alt`、`source`、路径与文件校验由主流程统一处理。
   - `layout`：`children(element)`，返回引用的全部子元素 id。
   - `input`：`accept(element, value)` 清洗用户提交的值，`answer(value)` 转成给模型的文字。
3. 放进 `registry.ts` 的 `COMPONENTS`，在 `packages/protocol/src/genui.ts` 的 `GenuiElement` 里补类型。
4. 在桌面端注册同名渲染器。

工具 schema、组件清单、校验和摘要都从注册表生成，不用改别处。

</details>

<details>
<summary>权限边界与关闭影响</summary>

- **适用会话**：普通会话、只读会话可用；子代理拿不到这两个工具。
- **不执行代码**：模型只能给数据，不能给脚本或网页，界面由桌面端原生控件绘制。
- **停止任务**：等待中的提问会立刻结束并记为「已中断」，界面保留在历史里。
- **关闭后**：AI 改用普通文字回答和提问。

</details>

<details>
<summary>交互时序（Mermaid）</summary>

```mermaid
sequenceDiagram
    participant U as 用户
    participant D as 桌面端
    participant A as AI 代理
    A->>D: render_ui（图表、表格）
    D->>U: 在对话里展示
    A->>D: ask_with_ui（图 + 选项）
    Note over A: 当前轮次暂停
    U->>D: 提交、跳过或直接打字回复
    D-->>A: piggy:genui:reply 回传结果
    A->>U: 按你的决定继续
```

</details>
