package session

import (
	"encoding/json"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func describeAskTool(entry *ToolCallEntry) *ToolCallEntry {
	if entry.ToolName != gateway.AskToolName {
		return entry
	}
	var in struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if json.Unmarshal(entry.Input, &in) == nil && len(in.Questions) > 0 {
		entry.Target = FirstLine(in.Questions[0].Question)
	}
	return entry
}
