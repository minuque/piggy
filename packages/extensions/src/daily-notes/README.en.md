# Daily notes

Shares one plain Markdown notebook per day between you and the AI: it can read, search, append lines, and resolve your sidecar comments—without hijacking your cursor or overwriting newer edits.

![Daily notes](./diagram.svg)

## How it helps

Think of a shared loose-leaf journal where each day is a plain file any editor can open. While you type, the AI stays out of the paragraph your cursor is in; before replacing text or ticking a todo, it checks the latest version so nothing newer is ever wiped out.

### Try saying this

- "Read today's note and append the 3 decisions we just made."
- "Search my recent notes for 'release' and list any open todos."
- "Address the comment I left in today's note and mark it resolved."

Your comments live in a separate sidecar file so the note body always stays spotless Markdown.

<details>
<summary>Tool and parameter reference (Advanced)</summary>

| Tool                    | Purpose                                                                | Key parameters / limits                                                                                                                                                     |
| ----------------------- | ---------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `daily_read`            | Read a day's Markdown, current `rev`, and open comments                | Optional `date` (`YYYY-MM-DD`, defaults to local today)                                                                                                                     |
| `daily_list`            | List recent note summaries (todo & comment counts) or search all notes | Optional `query` (all words must match), `limit` (1–200, default 30)                                                                                                        |
| `daily_edit`            | Append Markdown, replace unique text, or toggle a todo                 | Required `mode` (`append` / `replace` / `toggle_todo`). Optional `date`, `text`, `oldText`, `newText`, `done`, `expectedRev` (**required** for `replace` and `toggle_todo`) |
| `daily_comment_resolve` | Mark a daily-note comment as resolved                                  | Required `comment` (ID from `daily_read`). Optional `date`                                                                                                                  |

Limits and behavior:

- Max note content: `DAILY_CONTENT_MAX = 400,000` chars; max comment length: `DAILY_COMMENT_MAX = 10,000` chars.
- `rev` is the first 16 hex chars of the content SHA-256 (empty string when the note does not exist yet; `append` creates it).
- `replace` requires `oldText` to match uniquely; an empty `newText` deletes the match.
- `toggle_todo` flips the todo unless `done` is explicitly provided.

</details>

<details>
<summary>Permissions, safety guardrails, and disabling</summary>

- **Two-layer conflict protection**:
  - `rev_mismatch`: if the note changed after `daily_read`, the edit is refused and returns the current `rev`.
  - `human_editing_paragraph`: blocks the AI from editing any paragraph where your cursor is currently active.
- **Storage layout**:
  - Note body: `daily/YYYY-MM-DD.md` (plain Markdown, openable in any editor).
  - Sidecar comments: `daily/.meta/YYYY-MM-DD.comments.json` (never mixed into the text).
- **Read-only boundary**: Read-only sessions receive only `DAILY_READ_TOOLS` (`daily_read`, `daily_list`). Writable sessions and the Piggy dispatcher session receive all 4 `DAILY_TOOLS`.
- **When disabled**: Removes only the model's tools. Your notes and comments keep working normally.

</details>

<details>
<summary>Safe editing flow (Mermaid)</summary>

```mermaid
flowchart LR
    U["You writing"] --> N["daily/YYYY-MM-DD.md"]
    C["Comments"] -.->|"Sidecar"| M["daily/.meta/*.comments.json"]
    A["AI Agent"] -->|"1. daily_read"| N
    A -->|"2. daily_edit (with rev)"| G{"Conflict guard"}
    G -->|"Cursor lock / stale rev"| X["Refuse & return current rev"]
    G -->|"Safe"| N
    A -->|"3. daily_comment_resolve"| M
```

</details>
