# Interface

The AI draws numbers, comparisons, and images right in the conversation, and puts the picture next to the choices when a question needs more than words.

![Interface](./diagram.svg)

## How it helps

- **Easy to read**: Charts, tables, key numbers, and images appear in the conversation instead of long lists of data.
- **Clear questions**: Look at the chart, pick an option, fill in a field, and the AI carries on.
- **Easy to skip**: Skip the form, or ignore it and type a reply in the composer. No answer is never treated as approval.

### Try saying this

- "Chart the latency of these load tests and point out the slowest endpoint."
- "Put the cost and time of the three options in a table and let me choose."
- "Show the before and after screenshots side by side and ask which one I want."

<details>
<summary>Tool and component reference (Advanced)</summary>

| Tool          | Purpose                                                     | Waits for you          |
| ------------- | ----------------------------------------------------------- | ---------------------- |
| `render_ui`   | Show an interface; input components are not allowed         | No, returns at once    |
| `ask_with_ui` | Ask with an interface that has at least one choice or input | Yes, until you respond |

| Component            | Category | Use and limits                                                                                       |
| -------------------- | -------- | ---------------------------------------------------------------------------------------------------- |
| `text`               | display  | Markdown text                                                                                        |
| `stat`               | display  | One key number, with an optional change and tone                                                     |
| `table`              | display  | Up to 12 columns × 200 rows                                                                          |
| `chart`              | display  | Bar, line, or pie; up to 100 labels × 8 series, and a pie takes 1 series and at most 8 slices        |
| `svg`                | display  | Drawings such as flows and structures; the desktop checks the layout and sends it back at most twice |
| `image`              | media    | Local PNG, JPEG, GIF, or WebP up to 20 MB; `alt` is required                                         |
| `row` `group` `tabs` | layout   | Side by side, titled section, 2–6 tabs                                                               |
| `choice`             | input    | 2–8 options, single or multiple, required by default                                                 |
| `input`              | input    | One or more lines of text, optional by default                                                       |

One interface holds up to 40 elements, 4 levels of nesting, and 64 KB. Elements are a flat list; containers name their children by `id`. Invalid arguments fail with the element and field at fault. Nothing is guessed or cut off.

</details>

<details>
<summary>Adding a component</summary>

1. Create a file in `components/` that exports a definition: `type`, `category`, `description`, `properties`, `required`, `normalize(raw, ctx)`, and `summary(element)`.
2. Add what its category needs:
   - `media`: `media.types` (MIME type to a function that recognizes the file header) and `media.maxBytes`. The main flow handles `alt`, `source`, the path, and the file checks.
   - `layout`: `children(element)`, returning every child id it refers to.
   - `input`: `accept(element, value)` to clean a submitted value and `answer(value)` to turn it into text for the model.
3. Add it to `COMPONENTS` in `registry.ts`, and its type to `GenuiElement` in `packages/protocol/src/genui.ts`.
4. Register a renderer with the same name in the desktop app.

The tool schema, component list, validation, and summary all come from the registry.

</details>

<details>
<summary>Permissions and disabling</summary>

- **Where it works**: Writable and read-only sessions. Subagents do not get these tools.
- **No code runs**: The model supplies data only, never scripts or web pages. The desktop app draws it with native controls.
- **Stopping**: A waiting question ends at once and is recorded as interrupted; the interface stays in the history.
- **When disabled**: The AI answers and asks in plain text.

</details>

<details>
<summary>Interaction sequence (Mermaid)</summary>

```mermaid
sequenceDiagram
    participant U as User
    participant D as Desktop
    participant A as AI Agent
    A->>D: render_ui (charts, tables)
    D->>U: Show in the conversation
    A->>D: ask_with_ui (chart + options)
    Note over A: Turn pauses
    U->>D: Submit, skip, or type a reply
    D-->>A: Result via piggy:genui:reply
    A->>U: Continue from your decision
```

</details>
