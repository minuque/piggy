# Subagents

Split big jobs across parallel helper sessions—each subagent has its own chat you can open, chime in on, or stop anytime, and reports flow back to the main session automatically.

![Subagents](./diagram.svg)

## How it helps

Think of leading a small squad: your main chat is the **coordinator**. Instead of doing everything one by one, it spawns focused helpers side by side:

- **Visible controls**: the subagents bar above the composer lists every helper's state—click any one to peek inside or send guidance.
- **No waiting around**: by default, spawning returns immediately; finished, failed, or stopped reports wake the main session automatically.
- **Clean one-shots**: one-off analysis tasks can wait for a structured answer and archive themselves automatically.

### Try saying this

- "Spawn three read-only subagents in parallel to review auth, caching, and logging, then combine the findings."
- "Start a subagent to investigate the failing test suite while we keep designing the API."
- "Stop and archive that subagent so it stops making edits."

<details>
<summary>Tool and parameter reference (Advanced)</summary>

| Tool              | Purpose                                                             | Key parameters / limits                                                                                                                                                                                                                                                                                                      |
| ----------------- | ------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `subagent_spawn`  | Launch a subagent on a dedicated task                               | Required: `name` (1–64 chars, unique), `task` (1–100,000 chars). Optional: `context` (`fresh`/`fork`, default `fresh`), `model` (`provider/id`, default parent model), `cwd`, `tools` (allowlist; `[]` leaves messaging only), `wait`, `once` (wait + archive on success), `schema` (JSON Schema, requires `wait` or `once`) |
| `subagent_send`   | Message a subagent, or from a subagent to `main` / another subagent | Required: `to` (subagent name or `main`), `message` (1–100,000 chars). Optional: `wait`. Messaging an archived subagent from `main` restores it                                                                                                                                                                              |
| `subagent_answer` | Read a subagent's state and latest answer immediately (no wait)     | Required: `name`. Use to re-read an answer, never to poll progress                                                                                                                                                                                                                                                           |
| `subagent_stop`   | Stop a subagent's current run and clear its queued messages         | Required: `name`. Optional: `archive` (default `false`)                                                                                                                                                                                                                                                                      |
| `subagent_list`   | List this session's subagents with state and model                  | Optional: `archived` (default `false`)                                                                                                                                                                                                                                                                                       |

States (`SubagentState`): `working`, `idle`, `failed`, `stopped`.

</details>

<details>
<summary>Permissions, safety guardrails, and disabling</summary>

- **No recursive spawning**: subagents **cannot** call `subagent_spawn` or `subagent_stop` (rejected directly by the gateway).
- **No silent model swaps**: uses the main session's model by default; requesting an unavailable `model` returns an error instead of substituting another one.
- **Least-privilege fan-out**: pass `tools` to grant only what the task needs (e.g. `["read", "grep", "find", "ls"]` for read-only scans). Omitting `tools` inherits the parent's tools except spawning/stopping subagents.
- **Question boundary**: subagents **cannot** ask the user directly. They route decisions to `main`, which asks you and forwards your reply with `subagent_send`.
- **Independent stops**: stopping the main session leaves running subagents untouched.
- **Read-only boundary**: read-only sessions receive only `subagent_answer` and `subagent_list` (read-only subagents also keep `subagent_send` and `reply`).
- **When disabled**: removes only the model's subagent tools. Existing subagent sessions stay openable and accept messages.

</details>

<details>
<summary>Parallel collaboration graph (Mermaid)</summary>

```mermaid
flowchart LR
    U["User"] -->|"Open / guide / stop"| B["Subagents bar"]
    M["Main session"] -->|"subagent_spawn"| R["reviewer (read-only)"]
    M -->|"once + schema"| S["scout (auto-archive)"]
    M -->|"context: fork"| T["tests (forked chat)"]
    R -.->|"Auto report"| M
    S -.->|"Structured result"| M
    T -.->|"Wakes main"| M
    B --- R
    B --- T
```

</details>
