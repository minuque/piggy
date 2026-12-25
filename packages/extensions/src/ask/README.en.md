# Ask

When a decision is unclear, the AI pauses and pops up a neat choice card above the composer so you decide first—it never guesses on your behalf.

![Ask](./diagram.svg)

## How it helps

Think of a thoughtful teammate who checks in with a sticky note before starting work: "Option A or Option B, or something else?" Up to 4 crisp questions appear right above the message box—click your answer and keep going.

### Try saying this

- "Add user sign-in to this project, and ask me first about any design choices."
- "Before refactoring the data layer, give me a quick checklist of the trade-offs."
- "Help me set up a docs site—let me pick hosting, theme, and comments first."

You can pick a single choice, toggle multiple options, or write your own answer in plain words. If you close the card without answering, the AI is explicitly told not to assume an answer.

<details>
<summary>Tool and parameter reference (Advanced)</summary>

| Tool                | Purpose                                                                         | Key limits                                                                                    |
| ------------------- | ------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `ask_user_question` | Ask the user 1–4 structured questions and return the answers as the tool result | 1–4 questions per call; `header` max 16 chars; 2–4 options per question; `label` max 60 chars |

Notable fields:

- `questions[].question`: Clear, specific question text (required).
- `questions[].header`: Short chip/tag shown beside the question, e.g. `Auth method` (required, max 16 chars).
- `questions[].options`: 2–4 distinct options with `label` and `description` (required). No manual "Other" option needed—free-form answers are supported by default.
- `questions[].multiSelect`: Set to `true` when choices are not mutually exclusive.
- `questions[].allowCustom`: Whether the user can write their own answer. Defaults to `true`.
- Guideline: the model must call `ask_user_question` **alone**, without batching other tool calls in the same turn.

</details>

<details>
<summary>Permissions, safety guardrails, and disabling</summary>

- **Where it works**: Available in writable sessions, read-only sessions, and the Piggy dispatcher session (`ask_user_question` is included in `READONLY_TOOLS`).
- **Subagent boundary**: Subagents cannot ask you directly. When a decision belongs to you, they send it to the main agent (`main`), which asks you and forwards your reply.
- **Decline and abort handling**:
  - Closing the card returns `The user closed these questions without answering. Do not assume an answer.` with `details: { cancelled: true }`.
  - Aborting the turn immediately rejects with `Aborted` and unsubscribes the reply listener.
- **Event channel & storage**: Listens strictly on `piggy:ask:reply` for text, images, and structured answers; answers are tracked with session entry type `piggy.ask-answers`.
- **When disabled**: Removes only the `ask_user_question` tool from the model. Past Q&A records stay intact; the AI will simply ask in regular chat text instead.

</details>

<details>
<summary>Interaction sequence (Mermaid)</summary>

```mermaid
sequenceDiagram
    participant U as User
    participant UI as Choice card
    participant A as AI Agent
    A->>UI: Call ask_user_question (1-4 items)
    Note over A: Turn pauses until answered
    UI->>U: Show options and custom input
    U->>UI: Pick, multi-select, write, or close
    UI-->>A: Return result via piggy:ask:reply
    A->>U: Continue based on your choice
```

</details>
