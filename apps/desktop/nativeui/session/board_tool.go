package session

import (
	"encoding/json"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

type BoardSubject struct {
	Count *int `json:"count"`
	Clear bool `json:"clear"`
}

type boardInput struct {
	Elements []json.RawMessage `json:"elements"`
	Patches  []json.RawMessage `json:"patches"`
	IDs      []string          `json:"ids"`
	Clear    bool              `json:"clear"`
	Code     string            `json:"code"`
}

var boardVerbs = map[string][2]func() string{
	"board_read":    {locales.ToolBoardRead, locales.ToolBoardReading},
	"board_add":     {locales.ToolBoardAdded, locales.ToolBoardAdding},
	"board_update":  {locales.ToolBoardUpdated, locales.ToolBoardUpdating},
	"board_remove":  {locales.ToolBoardRemoved, locales.ToolBoardRemoving},
	"board_mermaid": {locales.ToolBoardMermaid, locales.ToolBoardMermaiding},
	"board_view":    {locales.ToolBoardViewed, locales.ToolBoardViewing},
}

func boardInputOf(entry *ToolCallEntry) boardInput {
	var in boardInput
	_ = json.Unmarshal(entry.Input, &in)
	return in
}

func BoardToolOf(entry *ToolCallEntry) (BoardSubject, bool) {
	if _, ok := boardVerbs[entry.ToolName]; !ok {
		return BoardSubject{}, false
	}
	var details struct {
		Subject BoardSubject `json:"subject"`
	}
	_ = json.Unmarshal(entry.Details, &details)
	subject, in := details.Subject, boardInputOf(entry)
	subject.Clear = subject.Clear || in.Clear
	if count := len(in.Elements) + len(in.Patches) + len(in.IDs); subject.Count == nil && count > 0 {
		subject.Count = &count
	}
	return subject, true
}

func BoardInputText(entry *ToolCallEntry) string {
	switch entry.ToolName {
	case "board_mermaid":
		return strings.TrimSpace(boardInputOf(entry).Code)
	case "board_add", "board_update", "board_remove":
		return string(entry.Input)
	}
	return ""
}

func describeBoardTool(entry *ToolCallEntry) *ToolCallEntry {
	subject, ok := BoardToolOf(entry)
	if !ok {
		return entry
	}
	verbs := boardVerbs[entry.ToolName]
	entry.Verb, entry.LiveVerb = verbs[0](), verbs[1]()
	entry.Target = ""
	if subject.Clear {
		entry.Verb = locales.ToolBoardCleared()
	} else if subject.Count != nil {
		entry.Target = locales.BoardCount(*subject.Count)
	}
	return entry
}
