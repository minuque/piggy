package session

import (
	"cmp"
	"encoding/json"
	"path"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const DispatchCustomType = "piggy.dispatch"

type DispatchSubject struct {
	TaskID    string `json:"taskId"`
	SessionID string `json:"sessionId"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	Strategy  string `json:"strategy"`
	Cwd       string `json:"cwd"`
	Project   string `json:"projectCwd"`
	Count     *int   `json:"count"`
}

type dispatchInput struct {
	Title   string `json:"title"`
	Prompt  string `json:"prompt"`
	Task    string `json:"task"`
	Session string `json:"session"`
	Branch  string `json:"branch"`
	Cwd     string `json:"cwd"`
}

var dispatchVerbs = map[string][2]func() string{
	"dispatch_task":             {locales.ToolDispatchTask, locales.ToolDispatchTasking},
	"dispatch_list":             {locales.ToolDispatchListed, locales.ToolDispatchListing},
	"dispatch_handoff_worktree": {locales.ToolDispatchMoved, locales.ToolDispatchMoving},
	"dispatch_cleanup":          {locales.ToolDispatchCleaned, locales.ToolDispatchCleaning},
	"dispatch_ack":              {locales.ToolDispatchAcked, locales.ToolDispatchAcking},
}

func dispatchInputOf(entry *ToolCallEntry) dispatchInput {
	var in dispatchInput
	_ = json.Unmarshal(entry.Input, &in)
	return in
}

func DispatchOf(entry *ToolCallEntry) (DispatchSubject, bool) {
	if _, ok := dispatchVerbs[entry.ToolName]; !ok {
		return DispatchSubject{}, false
	}
	var details struct {
		Subject DispatchSubject `json:"subject"`
	}
	_ = json.Unmarshal(entry.Details, &details)
	subject, in := details.Subject, dispatchInputOf(entry)
	subject.Title = cmp.Or(subject.Title, in.Title)
	subject.TaskID = cmp.Or(subject.TaskID, in.Task)
	subject.SessionID = cmp.Or(subject.SessionID, in.Session)
	return subject, true
}

func WorkspaceLabel(strategy, project string) string {
	mode := ""
	switch strategy {
	case gateway.StrategyScratch:
		return locales.WorkspaceScratch()
	case gateway.StrategyReadonly:
		mode = locales.WorkspaceReadonly()
	case gateway.StrategyShared:
		mode = locales.WorkspaceShared()
	case gateway.StrategySerialized:
		mode = locales.WorkspaceSerialized()
	case gateway.StrategyWorktree:
		mode = locales.WorkspaceWorktree()
	default:
		return ""
	}
	if name := path.Base(strings.ReplaceAll(strings.TrimSpace(project), `\`, "/")); name != "." && name != "/" {
		mode += " · " + name
	}
	return mode
}

func (s DispatchSubject) workspace(in dispatchInput) string {
	project := cmp.Or(s.Project, s.Cwd)
	if CanonicalProjectKey(in.Cwd) == CanonicalProjectKey(project) {
		project = in.Cwd
	}
	return WorkspaceLabel(s.Strategy, project)
}

func DispatchStarted(entry *ToolCallEntry) bool {
	subject, ok := DispatchOf(entry)
	return ok && entry.ToolName == "dispatch_task" && subject.Strategy != "" && !entry.IsError
}

func DispatchInputText(entry *ToolCallEntry) string {
	return strings.TrimSpace(dispatchInputOf(entry).Prompt)
}

func describeDispatchTool(entry *ToolCallEntry) *ToolCallEntry {
	subject, ok := DispatchOf(entry)
	if !ok {
		return entry
	}
	verbs := dispatchVerbs[entry.ToolName]
	entry.Verb, entry.LiveVerb = verbs[0](), verbs[1]()
	entry.Target = subject.Title
	switch {
	case subject.Status == "blocked":
		entry.Verb = locales.ToolDispatchBlocked()
		entry.Target += " · " + locales.DispatchFolderBusy()
	case subject.Count != nil:
		entry.Target = locales.DispatchCount(*subject.Count)
	case entry.ToolName == "dispatch_handoff_worktree":
		entry.Target = dispatchInputOf(entry).Branch
	default:
		if label := subject.workspace(dispatchInputOf(entry)); label != "" {
			entry.Target += " · " + label
		}
	}
	return entry
}

func describeDispatchReport(row *TimelineRow, ev *gateway.SystemEvent) {
	var subject DispatchSubject
	_ = json.Unmarshal(ev.Subject, &subject)
	title := locales.DispatchReportDone
	switch subject.Status {
	case gateway.DispatchFailed:
		title, row.EventLevel = locales.DispatchReportFailed, "error"
	case gateway.DispatchStopped:
		title = locales.DispatchReportStopped
	}
	row.Role = "extension"
	row.EventTitle = title(subject.Title)
	row.EventBody = senderBody(JoinTextParts(ev.Content))
	row.Dispatch = &subject
}
