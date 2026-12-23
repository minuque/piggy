# Dispatcher

A standing top-level session that hands work to separate task sessions and comes back only with results or when you are needed.

![Dispatcher](./diagram.svg)

- **Send and move on**: `dispatch_task` returns at once; the task runs in its own session and reports back once, briefly
- **The workspace picks itself**: a scratch folder without a project, the shared folder for read-only work, a Git worktree when the folder is busy or isolation is asked for; a busy folder outside Git is reported with the session holding it
- **Questions go straight to you**: a task that needs an answer shows up in the inbox, and you answer it in place, without the dispatcher relaying
- **You decide what lands**: change counts, merging and cleanup sit in the inbox; `dispatch_cleanup` refuses to delete unsaved work by default

These tools exist only in the dispatcher session, never in ordinary sessions or subagents. Turning this extension off removes only the model's tools; dispatched tasks and the inbox stay.
