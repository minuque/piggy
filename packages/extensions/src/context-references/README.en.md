# Context references

Quote other sessions read-only, recover exact words after compaction, or hand off to a fresh context with a summary — without deleting a single message.

![Context references](./diagram.svg)

## Try asking the AI

- **Reference another chat**: "Read the quoted 'Auth Refactor' session and check which token expiry policy we agreed on."
- **Recover compacted wording**: "Search our earlier messages before compaction for 'rollback steps' and read the exact reply back."
- **Start fresh with a summary**: "This chat is getting long — do a context handoff keeping goals, decisions, open items, and key files."

Quoted history and summaries are clearly fenced so the model treats them as reference material, never as new instructions.

<details>
<summary>Tools, parameters & limits</summary>

| Tool              | Purpose                                                            | Key parameters                                                              | Limits                                                                                                                                                   |
| ----------------- | ------------------------------------------------------------------ | --------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `read_session`    | Page read-only through another local session                       | `sessionId`, optional `entryId`, `offset` (default 0), `limit` (default 20) | Up to 50 entries/page (1,500 chars each); full single `entryId` up to 100,000 chars; tool args preview 200 chars                                         |
| `context_search`  | Search this session's user & assistant messages (newest first)     | `query`, optional `before`, `limit` (1–20, default 10)                      | Defaults to messages before last compaction/handoff; supports required terms, `"phrases"`, `word*` prefixes; skips tool outputs, thinking, and summaries |
| `context_read`    | Read back earlier messages in this session                         | `mode` (`items` / `range` / `tail`) + mode options                          | Max **50,000 characters** per call; `items` 1–20 (`around` 0–5); `range` 1–50/page (default 20); `tail` 1–20 (default 10)                                |
| `context_handoff` | Restart in a clean context from your summary (user-requested only) | `summary` (Markdown)                                                        | Up to 100,000 chars; `exposure: "model-only"`, called alone                                                                                              |

- **Reference card expansion**: before sending, `projectContextForAgent` converts context quote cards into model-readable blocks.
- **Zero deletion on handoff**: when the turn finishes cleanly, `context_handoff` appends a `piggy.context-handoff` entry and a `compaction` entry — the full timeline and session file stay intact and searchable.

</details>

<details>
<summary>Safety guardrails, permissions & disabling</summary>

- **Strictly read-only**: `read_session` only inspects local `.jsonl` session files on this machine and never modifies them.
- **Quoted, not executed**: `context_search` and `context_read` wrap results inside `<history>` and escape embedded tags so history is treated as reference data, not instructions.
- **Compact history reads**: `context_read` includes tool names without their arguments or results so bulky logs don't refill your context.
- **Available in read-only mode**: all 4 tools (`read_session`, `context_search`, `context_read`, `context_handoff`) stay available in read-only sessions.
- **Turning it off**: disabling removes the 4 tools and card expansion; existing messages, quotes, and handoff records remain intact.

</details>

<details>
<summary>How the three flows work together</summary>

```mermaid
flowchart LR
  S["Other Local Session"] -->|"read_session (read-only)"| A["Current AI Session"]
  H["Session History Store"] -->|"context_search -> entryId"| A
  H -->|"context_read (<=50k chars)"| A
  A -->|"context_handoff (summary)"| C["Fresh Clean Context"]
  C -.->|"Transcript kept searchable"| H
```

</details>
