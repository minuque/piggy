package session

import (
	"encoding/json"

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
}

var boardVerbs = map[string]func() string{
	"board_read":   locales.ToolBoardReading,
	"board_add":    locales.ToolBoardAdding,
	"board_update": locales.ToolBoardUpdating,
	"board_remove": locales.ToolBoardRemoving,
	"board_view":   locales.ToolBoardViewing,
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
	entry.LiveVerb = boardVerbs[entry.ToolName]()
	entry.Target = ""
	if !subject.Clear && subject.Count != nil {
		entry.Target = locales.BoardCount(*subject.Count)
	}
	return entry
}
