# Auto-rename Sessions

Automatically generates concise titles for untitled sessions on the first turn without overwriting manual names.

![Auto-rename Sessions](./diagram.svg)

- Defaults to naming after the first turn settles; can also be configured to run asynchronously as soon as the first message is sent
- Uses the default model unless extension settings pick a dedicated fast model; reasoning models name sessions at the configured thinking level (low by default)
- Run `/auto-rename` anytime to regenerate the title, or `/auto-rename New Title` to set one directly
