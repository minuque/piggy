# Terminal tools

Let the model run dev servers, REPLs and interactive programs in the desktop's native terminals, where you can watch and take over at any time.

![Terminal tools](./diagram.svg)

- **Open and type**: `terminal_open` opens a tab in the background without switching your view, and `terminal_send` types text or keys such as `Enter`, `C-c` and `Up`
- **Read only what is new**: `terminal_read` returns the output since the last read, up to 16,000 characters at a time, and `terminal_capture` shows the whole current screen
- **Wait instead of polling**: a call can wait for output to settle, for the program to exit, or for a regular expression to match, up to 120 seconds
- **Failures wake the session**: when a program the model opened exits with a non-zero code, the session picks it up; at most 8 terminals opened by the model run at once per session

Short commands still go through `bash`. Turning this extension off removes only the model's terminal tools; the terminal panel keeps working.
