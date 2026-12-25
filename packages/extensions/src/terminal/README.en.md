# Terminal tools

Run long-lived servers, watchers, and interactive REPLs in native desktop terminal tabs — always visible, and ready for you to take over anytime.

![Terminal tools](./diagram.svg)

## Try asking the AI

- **Start a server in the background**: "Open a background terminal running `pnpm dev` and wait until the logs match `ready` before replying."
- **Send control keys**: "Send `C-c` to that terminal to stop it, then rerun the test command."
- **Peek without losing unread logs**: "Capture the terminal's current screen plus the last 80 lines without moving the read cursor."

One-shot commands still use `bash`; terminal tools are built for processes that stay open or wait for input.

<details>
<summary>Tools, parameters & limits</summary>

| Tool               | Purpose                                                                  | Default wait & timeout | Limits                                                                       |
| ------------------ | ------------------------------------------------------------------------ | ---------------------- | ---------------------------------------------------------------------------- |
| `terminal_open`    | Open a native desktop terminal tab in the background (`reveal: false`)   | `wait: "quiet"`, 10s   | Max 8 running agent-opened terminals per session                             |
| `terminal_send`    | Type `text`, press named `keys`, or send `enter`                         | `wait: "quiet"`, 5s    | Needs at least one of `text`/`keys`/`enter`; unknown key names error out     |
| `terminal_read`    | Read only new output since the last read (`open`/`send` also advance it) | `wait: "none"`, 10s    | Up to the last 16,000 characters; full-screen apps return the current screen |
| `terminal_capture` | Snapshot current screen + scrollback without advancing `read`            | Immediate              | `scrollback` default 80 lines, range 0–400                                   |
| `terminal_list`    | List all terminals in the session (yours and the model's)                | Immediate              | Shows id, title, status, exit code, ports, cwd, and command                  |
| `terminal_close`   | Close a terminal tab and terminate its running process                   | Immediate              | Reports safely if already closed                                             |

- **Wait modes**: `quiet` (output settles), `exit` (process ends), `none` (return right away), or `match` (RE2 multiline regex with optional `ignoreCase`). Max wait is **120 seconds**; timing out is **not an error** and returns output collected so far.
- **Allowed named keys**: `Enter`, `Escape`, `Tab`, `Space`, `Backspace`, `Delete`, `Up`, `Down`, `Left`, `Right`, `Home`, `End`, `PageUp`, `PageDown`, and `C-<letter>` (such as `C-c`, `C-d`, `C-z`, `C-l`).

</details>

<details>
<summary>Safety guardrails, permissions & disabling</summary>

- **Background by default**: `terminal_open` keeps `reveal: false` unless you must interact with the tab directly.
- **Failure auto-wake**: only **agent-opened** terminals that exit with a **non-zero code** trigger a `piggy.terminal` follow-up turn with the output tail. Exits already observed by a tool call are deduplicated.
- **Desktop window required**: when disconnected from the desktop window, calls fail clearly and suggest `bash` for one-shot commands.
- **Read-only sessions**: `terminal_*` tools are excluded from read-only sessions.
- **Echo caveat**: typed input is echoed back by the shell and can match your `match` regex.
- **Turning it off**: disabling this extension removes only the 6 `terminal_*` tools; the terminal panel and open tabs keep running normally.

</details>

<details>
<summary>Wait & non-zero exit wake flow</summary>

```mermaid
flowchart LR
  M["Model Tool Call"] --> T["Native Desktop Terminal Tab"]
  T -->|"wait / match (≤120s)"| R["Return New Output (≤16k chars)"]
  T -->|"Agent terminal exits != 0"| W{"Tool call active?"}
  W -->|"Yes"| H["Hold until call settles"]
  W -->|"No"| N["Post piggy.terminal follow-up"]
```

</details>
