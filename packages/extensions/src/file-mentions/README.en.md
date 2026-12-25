# File mentions

Type `@path` in your message to clip a file's content right onto it before sending — like attaching a printout so the AI doesn't waste a turn reading it first.

![File mentions](./diagram.svg)

## How you use it

- **Attach a source file inline**: "Check `@src/app.ts` and see if startup error handling is missing."
- **Quote paths with spaces**: "Review `@"docs/my doc.md"` and flag anything outdated."
- **Compare multiple files at once**: "Compare `@src/old.ts` and `@src/new.ts` and list the behavior changes."

Mentions must start at the beginning or after whitespace and end at whitespace or the end of the line (so email addresses like `a@b.com` are untouched). Oversized, binary, or out-of-workspace paths are never jammed in.

<details>
<summary>Syntax rules, quotas & handling</summary>

| Rule / Quota              | Value or behavior | Notes                                                                                       |
| ------------------------- | ----------------- | ------------------------------------------------------------------------------------------- |
| Basic syntax              | `@src/app.ts`     | Relative to the workspace only; bounded by whitespace or start/end                          |
| Paths with spaces         | `@"my doc.md"`    | Supports `\"` and `\\` unescaping inside quotes; also retries unescaped Markdown characters |
| Max files per message     | **16**            | Additional tokens beyond 16 are ignored                                                     |
| Max single file size      | **512 KB**        | Larger files add a short hint tag suggesting the `read` tool instead                        |
| Max total inline size     | **2 MB**          | Once reached, remaining files add a quota-exceeded hint tag                                 |
| Duplicates / empty / dirs | Skipped           | Deduplicated by `realpath` so the same file is never attached twice                         |
| Binary files              | Not inlined       | Control bytes (`\u0000–\u0008`, `\u000e–\u001f`) emit a binary-file notice tag              |

- **Zero extra tools or commands**: runs purely inside the `input` hook before dispatch, keeping the model's tool list clean.
- **Inline format**: accepted files are appended inside `<file name="...">...</file>` blocks at the end of your message.

</details>

<details>
<summary>Safety guardrails, edge cases & disabling</summary>

- **Workspace jail**: absolute paths are ignored; relative paths are resolved via `realpath` and checked with `insideRoot`, blocking symlinks that escape the workspace root.
- **Tag escaping**: `&`, `"`, and `<` are escaped in the `name` attribute, and `</file` inside content is rewritten as `<\/file` to prevent closing-tag injection.
- **Graceful fallback**: missing or unreadable files are silently skipped so sending your message never fails.
- **Turning it off**: disabling stops automatic `@path` expansion on future messages; files on disk and already-sent history remain untouched.

</details>

<details>
<summary>Pre-send expansion flow</summary>

```mermaid
flowchart LR
  U["User types @path"] --> P["Parse tokens (<=16)"]
  P --> C{"realpath inside workspace?"}
  C -->|"No / absolute"| S["Skip safely"]
  C -->|"Yes"| Q{"<=512KB/2MB & text?"}
  Q -->|"Yes"| I["Escape & inline file block"]
  Q -->|"No"| N["Insert notice tag instead"]
```

</details>
