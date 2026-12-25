# Session board

Gives every session a shared Excalidraw whiteboard: every shape and arrow the AI draws is real and editable—drag it, reword it, recolor it—and the AI can inspect the layout through a coordinate-grid snapshot.

![Session board](./diagram.svg)

## How it helps

Like standing at the same glass whiteboard with a teammate: instead of handing you a flat image, the AI places **draggable boxes, connected arrows, and editable labels**. Move anything you like, then ask the AI to take another look and polish the spacing.

### Try saying this

- "Sketch the login flow on the board with arrows connecting client, gateway, and database."
- "Turn this Mermaid sequence diagram into editable shapes so I can rearrange it."
- "Take a look at the board layout and space out the overlapping boxes."

Each session gets its own board file, created on the first stroke and deleted with the session.

<details>
<summary>Tool and parameter reference (Advanced)</summary>

| Tool            | Purpose                                                               | Key parameters / limits                                                                                                                                                                                                         |
| --------------- | --------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `board_read`    | Read slim element list, `rev`, and what the user selected             | No required fields; still returns elements if desktop window is disconnected                                                                                                                                                    |
| `board_add`     | Add editable shapes, text, arrows, lines, or frames                   | Required `elements` (1–500 items, each with `type`). Optional `expectedRev`, `id`, `x`/`y`, `width` (fits label, min 160), `height` (default 80), `label`/`text`, `fromId`/`toId`, `points`, `groupId`, `children` (frame only) |
| `board_update`  | Patch existing elements by `id` (labels & arrows follow moved shapes) | Required `patches` (1–500 items, each with `id`). Optional `expectedRev`, `text` (empty removes label), style fields                                                                                                            |
| `board_remove`  | Delete elements by `id` or clear the entire board                     | Optional `ids` (max 500), `clear` (removes user drawings too), `expectedRev`                                                                                                                                                    |
| `board_mermaid` | Convert Mermaid code into editable shapes beside existing content     | Required `code` (1–50,000 chars). Optional `replace` (default `false`)                                                                                                                                                          |
| `board_view`    | Render the board with a coordinate grid matching `x`/`y`              | Optional `gridStep` (20–1000 px, default `100`)                                                                                                                                                                                 |

Supported shapes and limits:

- Shapes (`BOARD_SHAPES`): `rectangle`, `ellipse`, `diamond`, `text`, `arrow`, `line`, `frame`.
- Fills (`BOARD_FILL_STYLES`): `hachure`, `cross-hatch`, `solid`, `zigzag`. Strokes (`BOARD_STROKE_STYLES`): `solid`, `dashed`, `dotted`.
- `roughness`: 0 (clean), 1 (hand-drawn), 2 (rough). Default `fontSize: 20`.
- Limits: `BOARD_ELEMENTS_MAX = 5,000`, `BOARD_BATCH_MAX = 500`, `BOARD_TEXT_MAX = 20,000`, `BOARD_MERMAID_MAX = 50,000`.
- Flowcharts, sequence, class, ER, and state Mermaid diagrams become editable shapes; other types may be placed as an image.

</details>

<details>
<summary>Permissions, safety guardrails, and disabling</summary>

- **Storage path**: `boards/<sessionId>.excalidraw`, created on the first write and deleted when the session is removed.
- **Conflict safety**: `board_add`, `board_update`, and `board_remove` accept `expectedRev` (first 16 hex chars of SHA-256). Duplicate IDs passed to `board_add` are automatically renamed and reported via `idMap`.
- **Removal semantics**: deleting a shape removes its label while arrows stay detached. `clear: true` is reserved for explicit user requests.
- **Permissions & host dependency**:
  - Read-only sessions receive only `BOARD_READ_TOOLS` (`board_read`, `board_view`). Writable sessions get all 6 tools.
  - `board_view` and `board_mermaid` require the desktop window to be connected; `board_read` and `board_add` keep working even offline.
- **When disabled**: Removes only the model's board tools. Your board stays intact and editable.

</details>

<details>
<summary>Co-drawing feedback loop (Mermaid)</summary>

```mermaid
flowchart LR
    U["User"] -->|"Drag / reword / select"| B["boards/session.excalidraw"]
    A["AI Agent"] -->|"board_add / board_mermaid"| B
    B -->|"board_read (list + selection)"| A
    B -->|"board_view (grid snapshot)"| A
    A -->|"board_update (polish layout)"| B
```

</details>
