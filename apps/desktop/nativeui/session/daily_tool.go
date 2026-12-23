package session

import (
	"cmp"
	"encoding/json"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

type DailySubject struct {
	Date   string `json:"date"`
	Mode   string `json:"mode"`
	Status string `json:"status"`
	Query  string `json:"query"`
	Quote  string `json:"quote"`
	Count  *int   `json:"count"`
}

type dailyInput struct {
	Date    string `json:"date"`
	Mode    string `json:"mode"`
	Text    string `json:"text"`
	OldText string `json:"oldText"`
	NewText string `json:"newText"`
	Query   string `json:"query"`
}

var dailyVerbs = map[string][2]func() string{
	"daily_read":            {locales.ToolDailyRead, locales.ToolDailyReading},
	"daily_list":            {locales.ToolDailyListed, locales.ToolDailyListing},
	"daily_edit":            {locales.ToolDailyEdited, locales.ToolDailyEditing},
	"daily_comment_resolve": {locales.ToolDailyResolved, locales.ToolDailyResolving},
}

func dailyInputOf(entry *ToolCallEntry) dailyInput {
	var in dailyInput
	_ = json.Unmarshal(entry.Input, &in)
	return in
}

func DailyOf(entry *ToolCallEntry) (DailySubject, bool) {
	if _, ok := dailyVerbs[entry.ToolName]; !ok {
		return DailySubject{}, false
	}
	var details struct {
		Subject DailySubject `json:"subject"`
	}
	_ = json.Unmarshal(entry.Details, &details)
	subject, in := details.Subject, dailyInputOf(entry)
	subject.Date = cmp.Or(subject.Date, in.Date)
	subject.Mode = cmp.Or(subject.Mode, in.Mode)
	subject.Query = cmp.Or(subject.Query, in.Query)
	return subject, true
}

func DailyInputText(entry *ToolCallEntry) string {
	in := dailyInputOf(entry)
	return strings.TrimSpace(cmp.Or(in.Text, in.NewText, in.OldText))
}

func describeDailyTool(entry *ToolCallEntry) *ToolCallEntry {
	subject, ok := DailyOf(entry)
	if !ok {
		return entry
	}
	verbs := dailyVerbs[entry.ToolName]
	entry.Verb, entry.LiveVerb = verbs[0](), verbs[1]()
	var parts []string
	add := func(part string) {
		if part != "" {
			parts = append(parts, part)
		}
	}
	add(subject.Date)
	switch entry.ToolName {
	case "daily_list":
		if subject.Query != "" {
			entry.Verb, entry.LiveVerb = locales.ToolDailySearched(), locales.ToolDailySearching()
			add(subject.Query)
		}
		if subject.Count != nil {
			add(locales.DailyCount(*subject.Count))
		}
	case "daily_edit":
		switch subject.Status {
		case "human_editing_paragraph":
			entry.Verb = locales.ToolDailyNotEdited()
			add(locales.DailyYouAreEditing())
		case "rev_mismatch":
			entry.Verb = locales.ToolDailyNotEdited()
			add(locales.DailyNoteChanged())
		default:
			add(FirstLine(DailyInputText(entry)))
		}
	case "daily_comment_resolve":
		add(FirstLine(subject.Quote))
	}
	entry.Target = strings.Join(parts, " · ")
	return entry
}
