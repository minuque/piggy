# Context tools

Quote other sessions, recover the exact words this session has compacted away, or continue from a summary in a clean context.

![Context tools](./diagram.svg)

- **Quote sessions**: quote cards expand into content the model can read, and `read_session` pages through the quoted session without changing it
- **Search history**: `context_search` searches this session's user and assistant messages, and `context_read` reads them back by entry, range or tail, up to 50,000 characters at a time
- **Hand off context**: when you ask for a handoff, the model writes a summary with `context_handoff` and later requests start from it
- A handoff deletes nothing: messages stay in the timeline and the session file, and stay searchable
