package session

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

const codemodeTool = "codemode"

type CodemodeCall struct {
	Name       string  `json:"name"`
	Args       string  `json:"args"`
	Status     string  `json:"status"`
	Error      string  `json:"error"`
	DurationMs float64 `json:"durationMs"`
}

func codemodeCalls(details json.RawMessage) []CodemodeCall {
	var payload struct {
		Calls []CodemodeCall `json:"calls"`
	}
	_ = json.Unmarshal(details, &payload)
	return payload.Calls
}

func CodemodeOf(entry *ToolCallEntry) (code string, calls []CodemodeCall, ok bool) {
	if entry.ToolName != codemodeTool {
		return "", nil, false
	}
	code, _ = entry.Args()["code"].(string)
	return code, codemodeCalls(entry.Details), true
}

func describeCodemode(entry *ToolCallEntry) *ToolCallEntry {
	code, calls, ok := CodemodeOf(entry)
	if !ok {
		return entry
	}
	if len(calls) > 0 {
		entry.Target = codemodeSummary(calls)
		return entry
	}
	for line := range strings.Lines(code) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "//") {
			entry.Target = line
			break
		}
	}
	return entry
}

func codemodeSummary(calls []CodemodeCall) string {
	var names []string
	counts := map[string]int{}
	failed := 0
	for _, call := range calls {
		if counts[call.Name] == 0 {
			names = append(names, call.Name)
		}
		counts[call.Name]++
		if call.Status == "error" {
			failed++
		}
	}
	for i, name := range names {
		if n := counts[name]; n > 1 {
			names[i] = fmt.Sprintf("%s ×%d", name, n)
		}
	}
	if failed > 0 {
		names = append(names, locales.StepsFailed(failed))
	}
	return strings.Join(names, " · ")
}
