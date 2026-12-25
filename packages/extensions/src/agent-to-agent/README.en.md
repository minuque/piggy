# Agent to agent

Let two chat sessions message each other like teammates — ask for an update, get one reply back, or pause a busy run without endless ping-pong.

![Agent to agent](./diagram.svg)

## Try asking the AI

- **Check in on another session**: "See which sessions are open and ask the 'Frontend Refactor' session if login API integration is done, plus what changed."
- **Nudge a running session**: "That session is still busy — steer it to leave the legacy endpoint alone and only update the new one."
- **Protect a focused session**: "Set this session's inbox to replies only so other sessions don't interrupt me unasked."

Incoming messages show which session sent them, so you can jump back to the sender in one click.

<details>
<summary>Tools, parameters & limits</summary>

| Tool         | Purpose                                                               | Key parameters                                  | Limits                                                                                        |
| ------------ | --------------------------------------------------------------------- | ----------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `a2a_list`   | List reachable non-archived main sessions (most recent first)         | None                                            | Up to 50 sessions with `running/idle`, `inbox`, `may` (`message`/`reply`), and workspace path |
| `a2a_send`   | Send a message or spend a reply grant to another session              | `session`, `message`, `steer` (default `false`) | 1–100,000 characters; each initiated message grants 1 reply; 1-hour idempotency ledger        |
| `a2a_answer` | Read another session's state and latest answers right now (no wait)   | `session`, `entries` (1–20, default 1)          | Up to 50,000 characters total; requires target inbox `open`                                   |
| `a2a_stop`   | Stop another session's current run and withdraw queued agent messages | `session`                                       | Keeps messages queued by the user; requires target inbox `open`                               |
| `a2a_inbox`  | Read or set this session's inbox policy                               | `inbox` (`open` or `replies`, omit to read)     | `replies` allows only answers to messages this session sent                                   |

- **Wake & steer**: idle sessions wake immediately; busy sessions receive the message after the current run, or at the next step with `steer: true`.
- **Anti-loop quota**: every initiated message issues a single reply token — once spent, the other session must wait for a new message before writing again.
- **Clear attribution**: delivered text is wrapped in `<sender kind="agent">` so the model knows it came from another agent, not from you.

</details>

<details>
<summary>Safety guardrails, permissions & disabling</summary>

| Session type             | Can call `a2a_*`                      | Can be reached by others  |
| ------------------------ | ------------------------------------- | ------------------------- |
| Main session (write)     | Yes                                   | Yes (governed by `inbox`) |
| Main session (read-only) | Yes (all 5 tools allowed)             | Yes (governed by `inbox`) |
| Subagent session         | No (withheld and rejected by gateway) | No                        |
| Archived session         | N/A                                   | No                        |
| Self                     | Cannot message itself                 | No                        |

- **Closed inbox protection**: when set to `replies`, other sessions cannot start new threads, read answers with `a2a_answer`, or interrupt with `a2a_stop`.
- **User-driven policy changes**: models are instructed to change `a2a_inbox` only when you ask.
- **Rollback on failure or stop**: withdrawing queued initiated messages via `a2a_stop` revokes their reply grants, and failed sends roll back quota changes.
- **Turning it off**: disabling this extension removes only the 5 `a2a_*` tools; existing messages and clickable sender links stay intact.

</details>

<details>
<summary>Message flow under the hood</summary>

```mermaid
sequenceDiagram
  participant A as Session A (Main)
  participant G as Gateway Inbox & Quota
  participant B as Session B (Main)
  A->>G: a2a_send (initiated message)
  G->>G: Verify main & unarchived, grant 1 reply
  G->>B: Deliver (wake idle, queue or steer busy)
  B->>G: a2a_send (uses reply grant)
  G->>G: Spend reply grant to prevent loops
  G->>A: Deliver single reply
```

</details>
