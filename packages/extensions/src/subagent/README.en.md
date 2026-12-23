# Subagents

Let the model hand tasks to subagents that work in parallel, each a conversation of its own that you can open and join.

![Subagents](./diagram.svg)

- **Start and move on**: `subagent_spawn` returns at once, and the report comes back to the main session when the subagent finishes, fails or is stopped by you, with no polling
- **One-shot fan-out**: `once` waits for the answer and then archives the subagent, `schema` returns a structured result, and `tools` grants only what the task needs
- **Fresh or forked**: `fresh` starts with the task alone and `fork` continues from the current conversation; the model is the main session's unless another is named, and an unavailable model is an error, never a silent swap
- **Separate stops**: stopping the main session leaves running subagents alone, and a subagent cannot start subagents

Watch, stop, archive or restore them from the subagents bar above the composer. Turning this extension off removes only the model's subagent tools; existing subagent sessions still open and accept messages.
