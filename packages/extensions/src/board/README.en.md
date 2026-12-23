# Session board

Gives every session an Excalidraw board that you and the model draw on together.

![Session board](./diagram.svg)

- **Both can edit**: boxes, arrows and text from the model are real Excalidraw elements to drag, reword and recolor
- **The model can see it**: `board_view` gives it a picture with a coordinate grid; `board_read` lists the elements and what you selected
- **Mermaid becomes shapes**: `board_mermaid` lays Mermaid out as editable shapes, beside what is already there by default
- **One file per session**: `boards/<session>.excalidraw`, created on the first stroke and deleted with the session
- **Read-only sessions only look**: they get `board_read` and `board_view`

Viewing and Mermaid need the desktop window open. Turning this extension off removes only the model's tools; the board keeps working.
