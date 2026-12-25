# Piggy

Hands big jobs off to separate task sessions running in parallel, and comes back only with a crisp summary or when your decision is needed.

![Piggy](./diagram.svg)

## How it helps

Think of Piggy as a calm **project front desk**. Instead of dumping noisy logs into your main chat, it opens a dedicated room (task session) for each piece of work:

- **When done**: returns a single compact receipt.
- **When blocked on you**: sends the question straight to your inbox so you answer in place—no middleman.
- **When editing code**: isolates changes in a separate folder (Git worktree) until you click Merge.

### Try saying this

- "Investigate why exports occasionally freeze—read-only for now, don't edit files."
- "Fix the table pagination flicker on an isolated branch and summarize what changed."
- "Check the status of my two running tasks and clean up any that are safely finished."

<details>
<summary>Tool and parameter reference (Advanced)</summary>

| Tool                        | Purpose                                                                              | Key parameters / limits                                                                                                                                                                                                    |
| --------------------------- | ------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `dispatch_task`             | Start a task in its own session and return immediately                               | Required: `title` (1–80 chars), `prompt` (1–100,000 chars). Optional: `cwd`, `access` (`readonly`/`write`, default `write`), `isolate`, `branch` (implies `isolate`), `setup` (`none`/`install`), `model`, `thinkingLevel` |
| `dispatch_list`             | List task status, session ID, workspace, unmerged changes, and summary               | Optional: `all` (default `false`, excludes settled tasks)                                                                                                                                                                  |
| `dispatch_handoff_worktree` | Move an idle session into a new Git worktree with write access while keeping history | Required: `session`. Optional: `branch`, `setup`. Returns a new `sessionId` and flags `dirtySource` if the old folder has uncommitted changes                                                                              |
| `dispatch_cleanup`          | Delete a finished task's worktree or scratch folder                                  | Required: `task`. Optional: `force` (default refuses to delete unsaved/unmerged work; `force: true` discards it)                                                                                                           |
| `dispatch_ack`              | Mark finished tasks as settled so they leave the open list and inbox                 | Required: `tasks` (non-empty array of task IDs)                                                                                                                                                                            |

Automatic workspace selection:

1. No `cwd`: creates a scratch folder.
2. Free folder or `access: "readonly"`: shares the folder directly.
3. Busy Git folder or `isolate` / `branch` set: creates a new Git worktree and instructs the task to commit its work without merging or pushing.
4. Busy non-Git folder being written by another session: returns `status: "blocked"` with `blockedBy` session IDs—nothing starts.

</details>

<details>
<summary>Permissions, safety guardrails, and disabling</summary>

- **Scoped access**: These 5 tools are registered **only** in the Piggy top-level session—never in ordinary sessions or subagents.
- **Context refresh**: When context usage reaches `60%`, or when a conversation carries over from an earlier day with at least `8` messages since the last compaction (and `context_handoff` is active), Piggy is prompted to finish the current reply and hand off a short summary alone.
- **Human-in-the-loop boundaries**:
  - When a task is `waiting_ask`, it asks you directly; Piggy never relays or answers for you.
  - Only you trigger merges via the button in Piggy, and only committed changes merge. `dispatch_cleanup` protects unsaved work by default.
- **Zero polling**: Finished tasks report back once as `<sender kind="dispatch">`.
- **When disabled**: Removes only the model's dispatcher tools. Existing task sessions and your inbox remain untouched.

</details>

<details>
<summary>Dispatch architecture (Mermaid)</summary>

```mermaid
flowchart LR
    U["User"] -->|"Request"| P["Piggy Session"]
    P -->|"dispatch_task"| T["Task Session"]
    T -->|"No cwd"| S["Scratch Folder"]
    T -->|"Read-only or free"| F["Shared Folder"]
    T -->|"Busy or isolated"| W["Git Worktree"]
    T -.->|"One receipt"| P
    T -->|"Questions & Merge"| U
```

</details>
