package transcript

import (
	"cmp"
	"slices"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type launchedTaskRef struct {
	kind         session.WorkItemKind
	dedupKey     string
	subagent     session.SubagentSubject
	dispatch     session.DispatchSubject
	terminal     session.TerminalSubject
	title        string
	prompt       string
	command      string
	answerOutput string
	startedAt    int64
}

type launchedTasks struct {
	subagents  []launchedTaskRef
	dispatches []launchedTaskRef
	terminals  []launchedTaskRef
}

type taskKeyTable struct {
	subByID     map[string]string
	subByName   map[string]string
	dispByTask  map[string]string
	dispBySes   map[string]string
	dispByTitle map[string]string
	termByID    map[string]string
	termByTitle map[string]string
}

func newTaskKeyTable() *taskKeyTable {
	return &taskKeyTable{
		subByID:     make(map[string]string),
		subByName:   make(map[string]string),
		dispByTask:  make(map[string]string),
		dispBySes:   make(map[string]string),
		dispByTitle: make(map[string]string),
		termByID:    make(map[string]string),
		termByTitle: make(map[string]string),
	}
}

func sameSubagentSubject(a, b session.SubagentSubject) bool {
	if a.Name != b.Name || a.SessionID != b.SessionID || a.State != b.State || a.Kind != b.Kind {
		return false
	}
	if (a.Count == nil) != (b.Count == nil) {
		return false
	}
	return a.Count == nil || *a.Count == *b.Count
}

func sameDispatchSubject(a, b session.DispatchSubject) bool {
	if a.TaskID != b.TaskID || a.SessionID != b.SessionID || a.Title != b.Title || a.Status != b.Status || a.Strategy != b.Strategy || a.Cwd != b.Cwd || a.Project != b.Project {
		return false
	}
	if (a.Count == nil) != (b.Count == nil) {
		return false
	}
	return a.Count == nil || *a.Count == *b.Count
}

func sameTerminalSubject(a, b session.TerminalSubject) bool {
	if a.TerminalID != b.TerminalID || a.Title != b.Title || a.Command != b.Command || a.Status != b.Status || a.Missing != b.Missing {
		return false
	}
	if (a.ExitCode == nil) != (b.ExitCode == nil) {
		return false
	}
	if a.ExitCode != nil && *a.ExitCode != *b.ExitCode {
		return false
	}
	return slices.Equal(a.Ports, b.Ports)
}

func sameTaskRef(x, y launchedTaskRef) bool {
	return x.kind == y.kind &&
		x.dedupKey == y.dedupKey &&
		x.title == y.title &&
		x.prompt == y.prompt &&
		x.command == y.command &&
		x.answerOutput == y.answerOutput &&
		x.startedAt == y.startedAt &&
		sameSubagentSubject(x.subagent, y.subagent) &&
		sameDispatchSubject(x.dispatch, y.dispatch) &&
		sameTerminalSubject(x.terminal, y.terminal)
}

func sameTaskRefs(a, b []launchedTaskRef) bool {
	return slices.EqualFunc(a, b, sameTaskRef)
}

func sameLaunchedTasks(a, b launchedTasks) bool {
	return sameTaskRefs(a.subagents, b.subagents) &&
		sameTaskRefs(a.dispatches, b.dispatches) &&
		sameTaskRefs(a.terminals, b.terminals)
}

func (ref launchedTaskRef) resolveWith(hub *session.Hub, readTerm func(string) (session.TerminalSnapshot, bool)) session.WorkItem {
	switch ref.kind {
	case session.WorkSubagent:
		return session.SubagentWorkItem(hub, ref.subagent, ref.title, ref.prompt, ref.answerOutput, ref.startedAt)
	case session.WorkDispatch:
		return session.DispatchWorkItem(hub, ref.dispatch, ref.title, ref.prompt, ref.startedAt)
	default:
		return session.TerminalWorkItem(ref.terminal, readTerm, ref.startedAt)
	}
}

func hasAnyTaskTool(row session.TimelineRow) bool {
	for _, step := range row.Steps {
		if step.Tool == nil {
			continue
		}
		switch step.Tool.ToolName {
		case "subagent_spawn", "subagent_send", "subagent_answer", "subagent_stop",
			"dispatch_task", "dispatch_handoff_worktree", "dispatch_cleanup", "dispatch_ack",
			"terminal_open", "terminal_send", "terminal_read", "terminal_capture", "terminal_close":
			return true
		}
	}
	return false
}

func collectLaunchedTasks(hub *session.Hub, row session.TimelineRow, keys ...*taskKeyTable) (subagents, dispatches, terminals []launchedTaskRef) {
	if !hasAnyTaskTool(row) {
		return nil, nil, nil
	}
	var kt *taskKeyTable
	if len(keys) > 0 && keys[0] != nil {
		kt = keys[0]
	} else {
		kt = newTaskKeyTable()
	}
	seenSub := make(map[string]int)
	seenDisp := make(map[string]int)
	seenTerm := make(map[string]int)

	for _, step := range row.Steps {
		entry := step.Tool
		if entry == nil {
			continue
		}
		if sub, ok := session.SubagentOf(entry); ok {
			if entry.ToolName == "subagent_list" {
				continue
			}
			resolvedID := sub.SessionID
			if resolvedID == "" && hub != nil {
				resolvedID = hub.SubagentFor(hub.ActiveSessionID, sub)
			}
			key := ""
			if resolvedID != "" {
				key = kt.subByID[resolvedID]
			}
			if key == "" && sub.Name != "" {
				key = kt.subByName[sub.Name]
			}
			if key == "" {
				key = cmp.Or(sub.Name, resolvedID)
			}
			if key == "" {
				continue
			}
			if resolvedID != "" {
				kt.subByID[resolvedID] = key
			}
			if sub.Name != "" {
				kt.subByName[sub.Name] = key
			}
			prompt := ""
			if entry.ToolName == "subagent_spawn" {
				prompt = session.SubagentInputText(entry)
			}
			answer := session.SubagentResultFromToolOutput(entry)
			if idx, exists := seenSub[key]; exists {
				dst := &subagents[idx]
				if prompt != "" {
					dst.prompt = prompt
				}
				if sub.SessionID != "" {
					dst.subagent.SessionID = sub.SessionID
				}
				if sub.Name != "" {
					dst.subagent.Name = sub.Name
					dst.title = sub.Name
				}
				if sub.State != "" {
					dst.subagent.State = sub.State
				}
				if answer != "" {
					dst.answerOutput = answer
				}
				continue
			}
			seenSub[key] = len(subagents)
			subagents = append(subagents, launchedTaskRef{
				kind:         session.WorkSubagent,
				dedupKey:     key,
				subagent:     sub,
				title:        cmp.Or(sub.Name, locales.Subagents()),
				prompt:       prompt,
				answerOutput: answer,
				startedAt:    entry.StartedAt,
			})
			continue
		}
		if disp, ok := session.DispatchOf(entry); ok {
			if entry.ToolName == "dispatch_list" || disp.Status == "blocked" {
				continue
			}
			key := ""
			if disp.TaskID != "" {
				key = kt.dispByTask[disp.TaskID]
			}
			if key == "" && disp.SessionID != "" {
				key = kt.dispBySes[disp.SessionID]
			}
			if key == "" && disp.Title != "" {
				key = kt.dispByTitle[disp.Title]
			}
			if key == "" {
				key = cmp.Or(disp.TaskID, disp.SessionID, disp.Title)
			}
			if key == "" {
				continue
			}
			if disp.TaskID != "" {
				kt.dispByTask[disp.TaskID] = key
			}
			if disp.SessionID != "" {
				kt.dispBySes[disp.SessionID] = key
			}
			if disp.Title != "" {
				kt.dispByTitle[disp.Title] = key
			}
			prompt := ""
			if entry.ToolName == "dispatch_task" {
				prompt = session.DispatchInputText(entry)
			}
			if idx, exists := seenDisp[key]; exists {
				dst := &dispatches[idx]
				if prompt != "" {
					dst.prompt = prompt
				}
				if disp.TaskID != "" {
					dst.dispatch.TaskID = disp.TaskID
				}
				if disp.SessionID != "" {
					dst.dispatch.SessionID = disp.SessionID
				}
				if disp.Title != "" {
					dst.dispatch.Title = disp.Title
					dst.title = disp.Title
				}
				if disp.Status != "" {
					dst.dispatch.Status = disp.Status
				}
				if disp.Strategy != "" {
					dst.dispatch.Strategy = disp.Strategy
				}
				continue
			}
			seenDisp[key] = len(dispatches)
			dispatches = append(dispatches, launchedTaskRef{
				kind:      session.WorkDispatch,
				dedupKey:  key,
				dispatch:  disp,
				title:     cmp.Or(disp.Title, locales.TaskKindDispatch()),
				prompt:    prompt,
				startedAt: entry.StartedAt,
			})
			continue
		}
		if term, ok := session.TerminalOf(entry); ok {
			if entry.ToolName == "terminal_list" {
				continue
			}
			key := ""
			if term.TerminalID != "" {
				key = kt.termByID[term.TerminalID]
			}
			if key == "" && term.Title != "" {
				key = kt.termByTitle[term.Title]
			}
			if key == "" {
				key = cmp.Or(term.TerminalID, term.Title)
			}
			if key == "" {
				continue
			}
			if term.TerminalID != "" {
				kt.termByID[term.TerminalID] = key
			}
			if term.Title != "" {
				kt.termByTitle[term.Title] = key
			}
			cmd, isCmd := session.TerminalInputText(entry)
			if !isCmd {
				cmd = term.Command
			}
			if idx, exists := seenTerm[key]; exists {
				dst := &terminals[idx]
				if term.TerminalID != "" {
					dst.terminal.TerminalID = term.TerminalID
				}
				if cmd != "" && (entry.ToolName == "terminal_open" || dst.command == "") {
					dst.command = cmd
					dst.terminal.Command = cmd
				}
				if len(term.Ports) > 0 {
					dst.terminal.Ports = slices.Clone(term.Ports)
				}
				if term.Title != "" {
					dst.title = term.Title
					dst.terminal.Title = term.Title
				}
				if term.Status != "" {
					dst.terminal.Status = term.Status
				}
				if term.ExitCode != nil {
					v := *term.ExitCode
					dst.terminal.ExitCode = &v
				}
				continue
			}
			if term.Command == "" {
				term.Command = cmd
			}
			if len(term.Ports) > 0 {
				term.Ports = slices.Clone(term.Ports)
			}
			seenTerm[key] = len(terminals)
			terminals = append(terminals, launchedTaskRef{
				kind:      session.WorkTerminal,
				dedupKey:  key,
				terminal:  term,
				title:     cmp.Or(term.Title, term.TerminalID, locales.TaskKindTerminal()),
				command:   cmd,
				startedAt: entry.StartedAt,
			})
		}
	}
	return subagents, dispatches, terminals
}

func collectLaunchedBundle(hub *session.Hub, row session.TimelineRow, kt *taskKeyTable) launchedTasks {
	subs, disps, terms := collectLaunchedTasks(hub, row, kt)
	return launchedTasks{subagents: subs, dispatches: disps, terminals: terms}
}

func findTaskRef(hub *session.Hub, row session.TimelineRow, kt *taskKeyTable, kind session.WorkItemKind, key string) (launchedTaskRef, bool) {
	bundle := collectLaunchedBundle(hub, row, kt)
	var list []launchedTaskRef
	switch kind {
	case session.WorkSubagent:
		list = bundle.subagents
	case session.WorkDispatch:
		list = bundle.dispatches
	default:
		list = bundle.terminals
	}
	for _, r := range list {
		if r.dedupKey == key {
			return r, true
		}
	}
	return launchedTaskRef{}, false
}
