# Daily notes

Shares one Markdown note per day between you and the model: it can read, search, add a line, and work through the comments you leave.

![Daily notes](./diagram.svg)

- **Plain files**: one `daily/YYYY-MM-DD.md` per day that any editor opens; comments are stored beside it, never in the text
- **Your cursor is yours**: `daily_edit` appends by default, and it cannot change the paragraph you are typing in
- **Nothing newer is overwritten**: replacing text or ticking a todo needs the version that was read; if the note changed, it has to read again
- **Read-only sessions only look**: they get `daily_read` and `daily_list`; writable sessions and the dispatcher can also edit and resolve comments

Turning this extension off removes only the model's tools; your daily notes keep working.
