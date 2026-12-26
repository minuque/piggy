package session

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type TerminalSnapshot struct {
	ID        string
	SessionID string
	Title     string
	Command   string
	Status    string
	ExitCode  *int
	Ports     []int
	Output    string
	Closed    bool
}

type WorkItemKind int

const (
	WorkSubagent WorkItemKind = iota
	WorkDispatch
	WorkTerminal
	WorkBashTask
)

type WorkItemStatus int

const (
	WorkRunning WorkItemStatus = iota
	WorkWaiting
	WorkDone
	WorkFailed
	WorkStopped
)

type WorkItem struct {
	Kind          WorkItemKind
	Key           string
	ID            string
	SessionID     string
	TerminalID    string
	TaskID        string
	Title         string
	Status        WorkItemStatus
	Model         *gateway.ModelRef
	ModelName     string
	ThinkingLevel string
	Detail        string
	Error         string
	Summary       string
	Prompt        string
	Command       string
	Output        string
	Steps         []string
	Ports         []int
	StartedAt     int64
	UpdatedAt     int64
	EndedAt       int64
	CanStop       bool
	Closed        bool
}

func FormatProgressStep(step gateway.RunProgressStep, live bool) string {
	tool := strings.ToLower(strings.TrimSpace(step.Tool))
	target := FirstLine(strings.TrimSpace(step.Target))
	var verb string
	switch tool {
	case "read":
		verb = verbFor(live, locales.ToolReading, locales.ToolRead)
	case "edit", "write":
		verb = verbFor(live, locales.ToolEditing, locales.ToolEdited)
	case "bash", "shell":
		verb = verbFor(live, locales.ToolRunning, locales.ToolRan)
	case "":
		return target
	default:
		verb = step.Tool
		if live {
			verb = locales.ToolRunningNamed(step.Tool)
		}
	}
	if target == "" {
		return verb
	}
	return verb + " " + target
}

func verbFor(live bool, doing, done func() string) string {
	if live {
		return doing()
	}
	return done()
}

func ProgressSteps(p *gateway.RunProgress, running bool) []string {
	if p == nil || len(p.Steps) == 0 {
		return nil
	}
	out := make([]string, 0, len(p.Steps))
	for i, step := range p.Steps {
		if line := FormatProgressStep(step, running && i == len(p.Steps)-1); line != "" {
			out = append(out, line)
		}
	}
	return out
}

func LatestProgressText(p *gateway.RunProgress) string {
	if p == nil || len(p.Steps) == 0 {
		return ""
	}
	for i := len(p.Steps) - 1; i >= 0; i-- {
		if line := FormatProgressStep(p.Steps[i], true); line != "" {
			return line
		}
	}
	return ""
}

func SubagentResultFromToolOutput(entry *ToolCallEntry) string {
	if entry == nil || entry.IsError || entry.Running {
		return ""
	}
	switch entry.ToolName {
	case "subagent_answer", "subagent_spawn", "subagent_send":
	default:
		return ""
	}
	if len(entry.Details) > 0 {
		var details struct {
			Result json.RawMessage `json:"result"`
		}
		if json.Unmarshal(entry.Details, &details) == nil && len(bytes.TrimSpace(details.Result)) > 0 && string(bytes.TrimSpace(details.Result)) != "null" {
			var buf bytes.Buffer
			if json.Indent(&buf, bytes.TrimSpace(details.Result), "", "  ") == nil {
				return buf.String()
			}
			return strings.TrimSpace(string(details.Result))
		}
	}
	if entry.ToolName != "subagent_answer" {
		var in struct {
			Wait bool `json:"wait"`
		}
		if json.Unmarshal(entry.Input, &in) != nil || !in.Wait {
			return ""
		}
	}
	out := strings.TrimSpace(entry.Output)
	if out == "" {
		return ""
	}
	if first, rest, ok := strings.Cut(out, "\n"); ok && strings.Contains(first, " · ") {
		out = strings.TrimSpace(rest)
	}
	if strings.HasPrefix(out, "Error: ") {
		return ""
	}
	return out
}

func SubagentReportBody(items []gateway.TranscriptItem, subject SubagentSubject) string {
	for i := len(items) - 1; i >= 0; i-- {
		it := items[i]
		if it.Role != "system" || it.Event == nil || it.Event.CustomType != SubagentCustomType {
			continue
		}
		var evSub SubagentSubject
		if json.Unmarshal(it.Event.Subject, &evSub) != nil || evSub.Kind != "report" {
			continue
		}
		match := false
		switch {
		case subject.SessionID != "" && evSub.SessionID != "":
			match = subject.SessionID == evSub.SessionID
		case subject.Name != "" && evSub.Name != "":
			match = subject.Name == evSub.Name
		}
		if !match {
			continue
		}
		if evSub.State == "failed" || evSub.State == "stopped" {
			continue
		}
		if body := senderBody(JoinTextParts(it.Event.Content)); body != "" {
			return body
		}
	}
	return ""
}

func SubagentWorkItem(hub *Hub, subject SubagentSubject, fallbackTitle, fallbackPrompt, fallbackResult string, fallbackAt int64) WorkItem {
	item := WorkItem{
		Kind:      WorkSubagent,
		ID:        subject.SessionID,
		SessionID: subject.SessionID,
		Title:     cmp.Or(subject.Name, fallbackTitle, locales.Subagents()),
		Status:    WorkDone,
		Prompt:    fallbackPrompt,
		StartedAt: fallbackAt,
		UpdatedAt: fallbackAt,
	}
	if hub != nil {
		if id := hub.SubagentFor(hub.ActiveSessionID, subject); id != "" {
			item.ID = id
			item.SessionID = id
			if meta, ok := hub.subagent(id); ok {
				item.Title = cmp.Or(hub.SubagentName(meta), item.Title)
				item.StartedAt = cmp.Or(meta.CreatedAt, fallbackAt)
				item.UpdatedAt = cmp.Or(sessionSortTime(meta), fallbackAt)
				info := meta.SubagentInfo
				if info != nil {
					item.Model = info.Model
					item.ModelName = hub.modelName(info.Model)
					item.ThinkingLevel = info.ThinkingLevel
					item.Steps = ProgressSteps(info.Progress, hub.IsSessionRunning(id))
					if info.Error != "" {
						item.Error = info.Error
					}
				}
				switch {
				case hub.IsSessionRunning(id):
					item.Status = WorkRunning
					item.CanStop = true
					item.Detail = LatestProgressText(infoProgress(info))
				case info != nil && info.Outcome == "failed":
					item.Status = WorkFailed
					item.Detail = FirstLine(info.Error)
					item.EndedAt = item.UpdatedAt
				case info != nil && info.Outcome == "stopped":
					item.Status = WorkStopped
					item.Detail = locales.SubagentStopped()
					item.EndedAt = item.UpdatedAt
				default:
					item.Status = WorkDone
					item.EndedAt = item.UpdatedAt
				}
			}
		}
	}
	if item.Status == WorkDone && subject.State != "" {
		switch subject.State {
		case "failed":
			item.Status = WorkFailed
		case "stopped":
			item.Status = WorkStopped
			item.Detail = cmp.Or(item.Detail, locales.SubagentStopped())
		case "running":
			item.Status = WorkRunning
			item.CanStop = item.SessionID != ""
		}
	}
	if item.Status == WorkDone {
		res := strings.TrimSpace(fallbackResult)
		if res == "" && hub != nil {
			res = SubagentReportBody(hub.TranscriptItems, SubagentSubject{SessionID: item.SessionID, Name: cmp.Or(subject.Name, item.Title)})
		}
		if res != "" {
			item.Summary = res
			item.Detail = PlainLine(res)
		}
	}
	item.Key = "sub:" + cmp.Or(item.SessionID, item.Title)
	return item
}

func infoProgress(info *gateway.SubagentInfo) *gateway.RunProgress {
	if info == nil {
		return nil
	}
	return info.Progress
}

func DispatchWorkItem(hub *Hub, subject DispatchSubject, fallbackTitle, fallbackPrompt string, fallbackAt int64) WorkItem {
	item := WorkItem{
		Kind:      WorkDispatch,
		ID:        cmp.Or(subject.TaskID, subject.SessionID),
		TaskID:    subject.TaskID,
		SessionID: subject.SessionID,
		Title:     cmp.Or(subject.Title, fallbackTitle, locales.TaskKindDispatch()),
		Status:    WorkDone,
		Prompt:    fallbackPrompt,
		StartedAt: fallbackAt,
		UpdatedAt: fallbackAt,
	}
	var rec *gateway.DispatchRecord
	if hub != nil {
		for i := range hub.Dispatches {
			r := &hub.Dispatches[i]
			if (subject.TaskID != "" && r.ID == subject.TaskID) ||
				(subject.SessionID != "" && r.ChildSessionID == subject.SessionID) ||
				(subject.TaskID == "" && subject.SessionID == "" && subject.Title != "" && r.Title == subject.Title) {
				rec = r
				break
			}
		}
	}
	if rec != nil {
		item.ID = rec.ID
		item.TaskID = rec.ID
		item.SessionID = cmp.Or(rec.ChildSessionID, item.SessionID)
		item.Title = cmp.Or(rec.Title, item.Title)
		item.Model = rec.Model
		item.ModelName = hub.modelName(rec.Model)
		item.Prompt = cmp.Or(item.Prompt, rec.Prompt)
		item.ThinkingLevel = rec.ThinkingLevel
		item.Steps = ProgressSteps(rec.Progress, rec.Status == gateway.DispatchRunning)
		item.Summary = rec.Summary
		item.Error = rec.Error
		item.UpdatedAt = cmp.Or(rec.UpdatedAt, fallbackAt)
		switch rec.Status {
		case gateway.DispatchRunning:
			item.Status = WorkRunning
			item.Detail = LatestProgressText(rec.Progress)
		case gateway.DispatchWaiting:
			item.Status = WorkWaiting
			item.Detail = cmp.Or(strings.TrimSpace(rec.Question), locales.DispatchWaiting())
		case gateway.DispatchFailed:
			item.Status = WorkFailed
			item.Detail = FirstLine(cmp.Or(rec.Error, rec.Summary))
			item.EndedAt = item.UpdatedAt
		case gateway.DispatchStopped:
			item.Status = WorkStopped
			switch rec.Interrupted {
			case gateway.InterruptedQuestion:
				item.Detail = locales.DispatchQuestionCut()
			case gateway.InterruptedTurn:
				item.Detail = locales.DispatchTurnCut()
			default:
				item.Detail = locales.DispatchStopped()
			}
			item.EndedAt = item.UpdatedAt
		default:
			item.Status = WorkDone
			item.Detail = PlainLine(rec.Summary)
			item.EndedAt = item.UpdatedAt
		}
	} else {
		switch subject.Status {
		case gateway.DispatchRunning, "dispatched":
			item.Status = WorkRunning
		case gateway.DispatchWaiting:
			item.Status = WorkWaiting
			item.Detail = locales.DispatchWaiting()
		case gateway.DispatchFailed:
			item.Status = WorkFailed
		case gateway.DispatchStopped:
			item.Status = WorkStopped
			item.Detail = locales.DispatchStopped()
		}
	}
	item.CanStop = item.Status == WorkRunning && hub != nil && hub.IsSessionRunning(item.SessionID)
	item.Key = "disp:" + cmp.Or(item.TaskID, item.SessionID, item.Title)
	return item
}

func TerminalWorkItem(subject TerminalSubject, read func(string) (TerminalSnapshot, bool), fallbackAt int64) WorkItem {
	item := WorkItem{
		Kind:       WorkTerminal,
		ID:         subject.TerminalID,
		TerminalID: subject.TerminalID,
		Title:      cmp.Or(subject.Title, subject.TerminalID, locales.TaskKindTerminal()),
		Command:    subject.Command,
		Ports:      slices.Clone(subject.Ports),
		Status:     WorkStopped,
		StartedAt:  fallbackAt,
		UpdatedAt:  fallbackAt,
	}
	if read != nil && subject.TerminalID != "" {
		if snap, ok := read(subject.TerminalID); ok {
			item.Title = cmp.Or(snap.Title, item.Title)
			item.Command = cmp.Or(snap.Command, item.Command)
			item.Output = snap.Output
			item.Closed = snap.Closed
			if len(snap.Ports) > 0 {
				item.Ports = slices.Clone(snap.Ports)
			}
			switch snap.Status {
			case "running":
				item.Status = WorkRunning
				item.CanStop = true
			case "exited":
				if snap.ExitCode != nil && *snap.ExitCode != 0 {
					item.Status = WorkFailed
					item.Error = locales.TerminalExitCode(*snap.ExitCode)
					item.Detail = item.Error
				} else if snap.Closed {
					item.Status = WorkStopped
				} else {
					item.Status = WorkDone
				}
			default:
				item.Status = WorkStopped
			}
		} else if subject.Status == "running" {
			item.Status = WorkStopped
			item.Closed = true
		}
	} else {
		switch subject.Status {
		case "running":
			item.Status = WorkRunning
			item.CanStop = true
		case "exited":
			if subject.ExitCode != nil && *subject.ExitCode != 0 {
				item.Status = WorkFailed
				item.Error = locales.TerminalExitCode(*subject.ExitCode)
			} else {
				item.Status = WorkDone
			}
		}
	}
	if item.Detail == "" {
		item.Detail = FirstLine(item.Command)
	}
	item.Key = "term:" + cmp.Or(item.TerminalID, item.Title)
	return item
}

func BashTaskWorkItem(task *gateway.TaskInfo) WorkItem {
	if task == nil {
		return WorkItem{}
	}
	item := WorkItem{
		Kind:      WorkBashTask,
		Key:       "bash:" + task.ID,
		ID:        task.ID,
		TaskID:    task.ID,
		SessionID: task.SessionID,
		Title:     cmp.Or(task.Description, FirstLine(task.Command), task.ID),
		Command:   task.Command,
		Output:    task.Output,
		Error:     task.Error,
		Summary:   task.Summary,
		Prompt:    task.Prompt,
		Steps:     slices.Clone(task.Steps),
		StartedAt: task.StartedAt,
		EndedAt:   task.CompletedAt,
		UpdatedAt: cmp.Or(task.CompletedAt, task.StartedAt),
	}
	if task.Kind == "agent" {
		item.Kind = WorkSubagent
	}
	switch task.Status {
	case "running", "queued":
		item.Status = WorkRunning
		item.CanStop = true
	case "failed":
		item.Status = WorkFailed
	case "stopped":
		item.Status = WorkStopped
	default:
		item.Status = WorkDone
	}
	if item.Error != "" {
		item.Detail = FirstLine(item.Error)
	} else if item.Summary != "" {
		item.Detail = FirstLine(item.Summary)
	} else if len(item.Steps) > 0 {
		item.Detail = FirstLine(item.Steps[len(item.Steps)-1])
	} else if item.Output != "" {
		item.Detail = FirstLine(item.Output)
	} else {
		item.Detail = FirstLine(item.Command)
	}
	return item
}

func (h *Hub) ActiveBackgroundWork() (waiting []WorkItem, running []WorkItem) {
	if h == nil {
		return nil, nil
	}
	for _, s := range h.SubagentsOf(h.ActiveSessionID) {
		if !h.IsSessionRunning(s.ID) {
			continue
		}
		item := SubagentWorkItem(h, SubagentSubject{SessionID: s.ID, Name: h.SubagentName(s)}, "", "", "", s.CreatedAt)
		running = append(running, item)
	}
	isDisp := h.IsDispatcher(h.ActiveSessionID)
	activeKey := CanonicalProjectKey(h.ActiveCwd())
	for _, r := range h.Dispatches {
		if !r.Active() || r.ChildSessionID == h.ActiveSessionID {
			continue
		}
		recKey := CanonicalProjectKey(cmp.Or(r.ProjectCwd, r.Cwd))
		if !isDisp && (activeKey == "" || recKey != activeKey) {
			continue
		}
		item := DispatchWorkItem(h, DispatchSubject{TaskID: r.ID, SessionID: r.ChildSessionID, Title: r.Title, Status: r.Status}, r.Title, "", r.UpdatedAt)
		if r.Status == gateway.DispatchWaiting {
			waiting = append(waiting, item)
		} else {
			running = append(running, item)
		}
	}
	if h.Hooks.ListTerminals != nil && h.ActiveSessionID != "" {
		for _, snap := range h.Hooks.ListTerminals(h.ActiveSessionID) {
			if snap.Status != "running" {
				continue
			}
			item := TerminalWorkItem(TerminalSubject{
				TerminalID: snap.ID,
				Title:      snap.Title,
				Command:    snap.Command,
				Status:     snap.Status,
				Ports:      snap.Ports,
			}, func(string) (TerminalSnapshot, bool) { return snap, true }, 0)
			running = append(running, item)
		}
	}
	return waiting, running
}
