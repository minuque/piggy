# Next Message Suggestions

After each reply, the empty composer shows the message you are most likely to send next. **Press Tab to fill it in, edit it, then send.** On by default; it makes one extra model call per turn and can be turned off in the extension settings.

![Next Message Suggestions](./diagram.svg)

## How you use it

- **Accept**: press `Tab` or click the `Tab` key in the composer. This only fills the draft; `Enter` sends it.
- **Ignore**: start typing and it disappears; clear the draft and it returns. Press `Esc` to dismiss it.
- **No suggestion**: when there is no obvious next step, the usual placeholder stays.

<details>
<summary>Settings and context</summary>

| Setting | Default      | Behavior                                                                                                    |
| ------- | ------------ | ----------------------------------------------------------------------------------------------------------- |
| `model` | `""` (empty) | Empty uses the session model. Accepts `provider/modelId`; falls back to the session model if it has no auth |

| Case                                       | Sent to the model                                                  |
| ------------------------------------------ | ------------------------------------------------------------------ |
| Session model, last turn hit the cache     | Full context plus one instruction, mostly billed at the cache rate |
| Another model is configured                | Latest turn plus 3 earlier requests                                |
| The last turn did not hit the prompt cache | Same as above, so the full history is not resent at full price     |

- If resending the full context misses the cache once, the session only sends the latest turn from then on.
- Full context makes suggestions more accurate but is not always cheaper in long sessions. Pick a small model to save money.
- Global settings live under `prompt-suggestion` in `<agentDir>/extension-settings.json`; `<cwd>/.pi/extension-settings.json` overrides them.

</details>

<details>
<summary>When it stays quiet, and what it costs</summary>

- **Skipped**: stopped or failed turns, queued messages, subagent sessions, the first turn of dispatched tasks, and turns started by other sessions or background work.
- **Cancelled**: a new turn, stop, compaction, branch switch or extension reload cancels pending work and clears the current suggestion. Switching sessions does not.
- **Out of context**: the text stays in memory, is never written to the transcript, and is gone after a gateway restart.
- **Usage**: each call adds a `prompt_suggestion` usage record to the session file and counts in usage stats. On Pi versions where extensions cannot record usage, suggestions still work but are not counted. Cancelled requests are not counted either.
- **Toggling**: sessions that are already open need a reload before the change takes effect.

</details>
