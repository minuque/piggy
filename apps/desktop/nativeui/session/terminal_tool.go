package session

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

type TerminalSubject struct {
	TerminalID string `json:"terminalId"`
	Title      string `json:"title"`
	Command    string `json:"command"`
	Status     string `json:"status"`
	ExitCode   *int   `json:"exitCode"`
	Ports      []int  `json:"ports"`
	Missing    bool   `json:"missing"`
}

type terminalInput struct {
	TerminalID string   `json:"terminalId"`
	Title      string   `json:"title"`
	Command    string   `json:"command"`
	Text       string   `json:"text"`
	Data       string   `json:"data"`
	Keys       []string `json:"keys"`
}

var terminalVerbs = map[string][2]func() string{
	"terminal_open":    {locales.ToolTerminalOpened, locales.ToolTerminalOpening},
	"terminal_send":    {locales.ToolTerminalSent, locales.ToolTerminalSending},
	"terminal_read":    {locales.ToolTerminalRead, locales.ToolTerminalReading},
	"terminal_capture": {locales.ToolTerminalCaptured, locales.ToolTerminalCapturing},
	"terminal_list":    {locales.ToolTerminalListed, locales.ToolTerminalListing},
	"terminal_close":   {locales.ToolTerminalClosed, locales.ToolTerminalClosing},
}

func TerminalOf(entry *ToolCallEntry) (TerminalSubject, bool) {
	if _, ok := terminalVerbs[entry.ToolName]; !ok {
		return TerminalSubject{}, false
	}
	var details struct {
		Subject TerminalSubject `json:"subject"`
	}
	_ = json.Unmarshal(entry.Details, &details)
	subject := details.Subject
	if subject.TerminalID == "" {
		var in terminalInput
		_ = json.Unmarshal(entry.Input, &in)
		subject.TerminalID, subject.Title, subject.Command = in.TerminalID, in.Title, in.Command
	}
	return subject, true
}

func TerminalInputText(entry *ToolCallEntry) (text string, command bool) {
	var in terminalInput
	_ = json.Unmarshal(entry.Input, &in)
	switch entry.ToolName {
	case "terminal_open":
		return strings.TrimSpace(in.Command), true
	case "terminal_send":
		return strings.TrimSpace(strings.TrimSpace(cmp.Or(in.Text, in.Data)) + " " + strings.Join(in.Keys, " ")), false
	}
	return "", false
}

func describeTerminal(entry *ToolCallEntry) *ToolCallEntry {
	subject, ok := TerminalOf(entry)
	if !ok {
		return entry
	}
	verbs := terminalVerbs[entry.ToolName]
	entry.Verb, entry.LiveVerb = verbs[0](), verbs[1]()
	if subject.Missing {
		entry.Verb = locales.ToolTerminalAlreadyClosed()
	}
	entry.Target = terminalTarget(entry, subject)
	return entry
}

func terminalTarget(entry *ToolCallEntry, subject TerminalSubject) string {
	command := FirstLine(subject.Command)
	title := FirstLine(subject.Title)
	var parts []string
	if title != "" && !strings.HasPrefix(command, title) {
		parts = append(parts, title)
	}
	if entry.ToolName == "terminal_send" {
		parts = []string{cmp.Or(title, subject.TerminalID)}
		sent, _ := TerminalInputText(entry)
		command = FirstLine(sent)
	}
	if command != "" {
		parts = append(parts, command)
	}
	if len(parts) == 0 && subject.TerminalID != "" {
		parts = append(parts, subject.TerminalID)
	}
	for _, port := range subject.Ports {
		parts = append(parts, fmt.Sprintf(":%d", port))
	}
	if subject.ExitCode != nil {
		parts = append(parts, locales.TerminalExitCode(*subject.ExitCode))
	}
	return strings.Join(parts, " · ")
}
