package session

import (
	"cmp"
	"encoding/json"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const (
	SubagentCustomType = "piggy.subagent"
	subagentMain       = "main"
)

type SubagentSubject struct {
	Name      string `json:"name"`
	SessionID string `json:"sessionId"`
	State     string `json:"state"`
	Kind      string `json:"kind"`
	Count     *int   `json:"count"`
}

type subagentInput struct {
	Name    string `json:"name"`
	To      string `json:"to"`
	Task    string `json:"task"`
	Message string `json:"message"`
}

var subagentVerbs = map[string][2]func() string{
	"subagent_spawn":  {locales.ToolSubagentStarted, locales.ToolSubagentStarting},
	"subagent_send":   {locales.ToolSubagentMessaged, locales.ToolSubagentMessaging},
	"subagent_answer": {locales.ToolSubagentAnswerRead, locales.ToolSubagentAnswerReading},
	"subagent_stop":   {locales.ToolSubagentStopped, locales.ToolSubagentStopping},
	"subagent_list":   {locales.ToolSubagentListed, locales.ToolSubagentListing},
}

func SubagentOf(entry *ToolCallEntry) (SubagentSubject, bool) {
	if _, ok := subagentVerbs[entry.ToolName]; !ok {
		return SubagentSubject{}, false
	}
	var details struct {
		Subject SubagentSubject `json:"subject"`
	}
	_ = json.Unmarshal(entry.Details, &details)
	subject := details.Subject
	if subject.Name == "" {
		var in subagentInput
		_ = json.Unmarshal(entry.Input, &in)
		subject.Name = cmp.Or(in.Name, in.To)
	}
	return subject, true
}

func (s SubagentSubject) sameAgent(other SubagentSubject) bool {
	if s.SessionID != "" && other.SessionID != "" {
		return s.SessionID == other.SessionID
	}
	return s.Name != "" && s.Name == other.Name
}

func SubagentPrompt(items []gateway.TranscriptItem, subject SubagentSubject) string {
	details := map[string]json.RawMessage{}
	for i := len(items) - 1; i >= 0; i-- {
		it := &items[i]
		if it.ToolName == "subagent_spawn" && it.ToolCallID != "" {
			details[it.ToolCallID] = it.Details
		}
		for k := len(it.Content) - 1; k >= 0; k-- {
			part := &it.Content[k]
			if part.Type != "toolCall" || part.ToolName != "subagent_spawn" {
				continue
			}
			entry := &ToolCallEntry{ToolName: part.ToolName, Input: part.Input, Details: details[part.ToolCallID]}
			if spawned, ok := SubagentOf(entry); ok && subject.sameAgent(spawned) {
				return SubagentInputText(entry)
			}
		}
	}
	return ""
}

func SubagentInputText(entry *ToolCallEntry) string {
	var in subagentInput
	_ = json.Unmarshal(entry.Input, &in)
	return strings.TrimSpace(cmp.Or(in.Task, in.Message))
}

func describeTool(entry *ToolCallEntry) *ToolCallEntry {
	return describeToolError(describeGeneratedImages(describeGenuiTool(describeBoardTool(describeModelTool(describeDailyTool(describeDispatchTool(describePeerTool(describeSubagent(describeTerminal(entry))))))))))
}

func describeSubagent(entry *ToolCallEntry) *ToolCallEntry {
	subject, ok := SubagentOf(entry)
	if !ok {
		return entry
	}
	verbs := subagentVerbs[entry.ToolName]
	entry.Verb, entry.LiveVerb = verbs[0](), verbs[1]()
	entry.Target = subagentTarget(entry, subject)
	return entry
}

func subagentTarget(entry *ToolCallEntry, subject SubagentSubject) string {
	var parts []string
	switch {
	case subject.Name == subagentMain:
		parts = append(parts, locales.SubagentMain())
	case subject.Name != "":
		parts = append(parts, subject.Name)
	case subject.Count != nil:
		return locales.SubagentCount(*subject.Count)
	}
	if text := FirstLine(SubagentInputText(entry)); text != "" {
		parts = append(parts, text)
	}
	if entry.ToolName != "subagent_stop" {
		switch subject.State {
		case "failed":
			parts = append(parts, locales.SubagentGroupFailed())
		case "stopped":
			parts = append(parts, locales.SubagentStopped())
		}
	}
	return strings.Join(parts, " · ")
}

func senderBody(text string) string {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "<sender ") {
		return text
	}
	if _, rest, ok := strings.Cut(text, ">\n"); ok {
		text = strings.TrimSuffix(rest, "</sender>")
	}
	return strings.TrimSpace(strings.ReplaceAll(text, `<\/sender`, "</sender"))
}

func describeSubagentMessage(row *TimelineRow, ev *gateway.SystemEvent) {
	var subject SubagentSubject
	_ = json.Unmarshal(ev.Subject, &subject)
	name := cmp.Or(subject.Name, locales.Subagents())
	title := locales.SubagentMessage
	if subject.Kind == "report" {
		switch subject.State {
		case "failed":
			title, row.EventLevel = locales.SubagentReportFailed, "error"
		case "stopped":
			title = locales.SubagentReportStopped
		default:
			title = locales.SubagentReported
		}
	}
	row.Role = "extension"
	row.EventTitle = title(name)
	row.EventBody = senderBody(JoinTextParts(ev.Content))
	row.EventDetail = PlainLine(row.EventBody)
	row.Subagent = &subject
}
