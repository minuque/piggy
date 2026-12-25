# Auto-rename Sessions

Automatically gives untitled chats a crisp, readable title on the first turn so your sidebar stays scannable — and **never overwrites a title you set manually**.

![Auto-rename Sessions](./diagram.svg)

## How you use it

- **Hands-free default**: start a new chat and ask anything. Once the first reply finishes, the extension quietly names the session from both the question and answer.
- **Faster titles**: switch **Trigger timing** in extension settings to **Immediately on first message** to name asynchronously the moment you hit send.
- **Rename anytime**: run `/auto-rename` to regenerate the title from the first turn, or `/auto-rename Login Fix` to set an explicit title right away.

<details>
<summary>Command & settings reference</summary>

| Command / Setting | Default            | Options & behavior                                                                                                                                      |
| ----------------- | ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/auto-rename`    | Command            | With no args, regenerates from the first turn (**overwrites** current title and notifies). With args, cleans and sets the explicit title (max 48 chars) |
| `timing`          | `after_first_turn` | `after_first_turn` (question + answer after turn settles) / `on_first_message` (async on send, question only)                                           |
| `model`           | `""` (empty)       | Empty falls back to default model, then active session model. Accepts `provider/modelId` with configured auth                                           |
| `thinking`        | `low`              | `off` / `minimal` / `low` / `medium` / `high` / `xhigh` (applied only when the model supports reasoning and level is not `off`)                         |
| `language`        | `auto`             | `auto` (match chat) / `zh` (Simplified Chinese, 6–18 chars) / `en` (English, 3–7 words)                                                                 |

- **Config precedence**: global settings live under `auto-rename` in `<agentDir>/extension-settings.json`; project overrides live in `<cwd>/.pi/extension-settings.json`.
- **Snippet & output caps**: first user message clipped to **1,200 chars**, first assistant reply to **600 chars**; non-reasoning or `thinking: "off"` calls cap `maxTokens: 64`; cleaned first line strips `#`, quotes, `title:`/`标题:` prefixes, and trailing punctuation, capped at **48 chars**.

</details>

<details>
<summary>Safety guardrails, billing & disabling</summary>

- **Manual names are sacred**: auto runs check `pi.getSessionName()` both before calling the model and before writing — if a title already exists, it backs off. Only manual `/auto-rename` overwrites.
- **Abort & resume safety**: aborted first turns skip naming; reopening an untitled session with 1 user message + assistant reply retries once on `session_start`; overlapping or shutdown events abort inflight requests.
- **Token note**: naming makes one tiny extra call to the configured naming model (billed by your provider). Picking a fast, low-cost model in settings keeps overhead negligible.
- **Turning it off**: disabling stops automatic naming and removes `/auto-rename`; all existing session titles remain untouched.

</details>

<details>
<summary>Naming triggers & guard flow</summary>

```mermaid
flowchart LR
  S["Untitled session"] --> T{"timing setting"}
  T -->|"after_first_turn"| A1["First turn settled (Q+A)"]
  T -->|"on_first_message"| A2["First message sent (Q)"]
  A1 --> G{"Still untitled?"}
  A2 --> G
  G -->|"Already named"| K["Skip, keep name"]
  G -->|"Untitled"| W["Call model & clean <=48 chars"]
  W --> N["Save session title"]
```

</details>
