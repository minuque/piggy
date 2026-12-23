# Agent to agent

Let a session's main agent message, read or stop another session, and get a reply back.

![Agent to agent](./diagram.svg)

- **Send and move on**: `a2a_send` wakes an idle session; a busy one gets the message when its run ends, or within the run with `steer`
- **One message, one reply**: each message an agent starts with gives the other side a single reply, so two agents cannot keep writing back and forth
- **An inbox you can close**: with `a2a_inbox` set to `replies`, a session takes only answers to its own messages, and others cannot start with it, read it or stop it
- **Main agents only**: subagents never get these tools, and archived sessions are out of reach

Messages show which session they came from and open it in one click. Turning this extension off removes only the model's tools; messages already received stay.
