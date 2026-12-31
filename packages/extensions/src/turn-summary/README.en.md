# Turn Summary

After each turn, summarizes the files, images, and board updates explicitly produced by AI tools in a single compact card. Plain chat and read-only turns stay silent.

![Turn Summary](./diagram.svg)

## How you use it

- **Explicit outputs only**: collects results from `edit`, `write`, `generate_images`, and board write tools (`board_add`, `board_update`). Never scans bash output or snapshots the whole repo.
- **Deduplicated**: repeated edits to the same file, image path, or session board within one turn collapse into a single entry.
- **Silent on read-only turns**: no card is sent when a turn produces no edits or generated artifacts.
- **Toggleable anytime**: enabled by default and can be turned off in extension settings with no leftover state after reload.

<details>
<summary>Implementation and fallback behavior</summary>

| Source                                        | Bucket                | Details                                                                                                                                         |
| --------------------------------------------- | --------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `edit` / `write`                              | `files`               | Normalized relative path inside cwd; tries `git diff --numstat` or untracked line count in Git repos and falls back silently to `0/0` otherwise |
| `generate_images`                             | `artifacts` (`image`) | Reads `details.subject.images[].path`, deduplicated by normalized path                                                                          |
| MCP image generation (also inside `codemode`) | `artifacts` (`image`) | Reads the saved paths reported in the result; screenshots are not artifacts                                                                     |
| MCP speech and video generation               | `artifacts` (`file`)  | Reads the saved paths the same way; music and sound effects are not collected                                                                   |
| `board_add` / `board_update`                  | `artifacts` (`board`) | Deduplicated per session ID as a single board entry                                                                                             |

- Built strictly on the public Pi Extension API: listens to `agent_start`, `tool_result`, `agent_end`, and `session_shutdown`, and emits a `diff_summary` card via `pi.sendMessage(..., { triggerTurn: false })`.
- Errored tool results (`isError: true`) are skipped; each bucket is capped at 30 items.

</details>
