# 提问

遇到拿不准的决定时，AI 会先弹一张简洁的选择卡问你，等你拍板再继续，绝不擅自替你猜。

![提问](./diagram.svg)

## 它能帮你干嘛？

就像一位靠谱的同事，动工前不会闷头瞎做，而是递给你一张小纸条：「方案 A 还是方案 B？或者你有别的想法？」——一次最多问 4 个问题，就出现在输入框上方，点一下就能继续。

### 试试这样对 AI 说

- 「帮我给这个项目加用户登录，不确定怎么选方案的地方先问我。」
- 「准备重构数据层，动手前把需要我拍板的取舍列成选择题。」
- 「帮我搭一套文档站，部署方式、配色和评论功能先让我挑。」

你随时可以点选推荐项、多选，或直接用自己的话回答；如果直接关掉卡片，AI 会知道你暂时不想回答，**不会**自己编一个答案往下跑。

<details>
<summary>工具与参数速查表（进阶）</summary>

| 工具名              | 作用                                                                | 关键限制                                                                      |
| ------------------- | ------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `ask_user_question` | 向用户提出 1–4 个结构化问题并等待回答，回答作为本工具返回值交回模型 | 一次 1–4 个问题；`header` 最长 16 字符；每题 2–4 个选项；`label` 最长 60 字符 |

常用参数说明：

- `questions[].question`：完整、具体的问题文本（必填）。
- `questions[].header`：显示在问题旁边的短标签，如 `Auth method`（必填，最长 16 字符）。
- `questions[].options`：2–4 个清晰选项，每项包含 `label` 与 `description`（必填）；**不要**手写「其他」选项，默认已自带自由输入。
- `questions[].multiSelect`：设为 `true` 时支持多选。
- `questions[].allowCustom`：是否允许用户自己写答案，默认 `true`。
- 协议要求模型**单独调用** `ask_user_question`，不要在同一轮消息里并发调用其他工具。

</details>

<details>
<summary>权限边界、安全护栏与关闭影响</summary>

- **适用会话**：普通可写会话、只读会话、Piggy 顶层会话均可用（`ask_user_question` 位于 `READONLY_TOOLS` 白名单中）。
- **子代理限制**：子代理**不能**直接向用户弹窗提问；遇到需要用户决定的问题时，会发给主代理（`main`），由主代理调用本工具向你确认后再转回。
- **拒答与中止保护**：
  - 关闭卡片不回答时，返回固定提示语（`The user closed these questions without answering. Do not assume an answer.`）与 `details: { cancelled: true }`，防止模型臆测。
  - 任务被中止时立刻结束等待、抛出 `Aborted` 并清理事件监听，避免内存泄漏。
- **数据与事件通道**：工具仅监听内部 `piggy:ask:reply` 事件通道，支持携带文本与图片回答；回答记录按会话条目规范持久化（`piggy.ask-answers`）。
- **关闭扩展的影响**：仅移除模型的 `ask_user_question` 工具，已有的历史问答记录不受影响，AI 后续只会用普通聊天文字追问。

</details>

<details>
<summary>交互时序（Mermaid）</summary>

```mermaid
sequenceDiagram
    participant U as 用户
    participant UI as 输入框上方提问卡
    participant A as AI 代理
    A->>UI: 调用 ask_user_question（1-4 题）
    Note over A: 暂停当前轮次等待结果
    UI->>U: 展示选项与自由输入
    U->>UI: 点选、多选或自填（也可关闭）
    UI-->>A: 通过 piggy:ask:reply 回传答案
    A->>U: 按你的真实决定继续执行
```

</details>
