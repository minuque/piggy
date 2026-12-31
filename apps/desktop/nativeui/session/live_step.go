package session

import (
	"cmp"
	"regexp"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type LiveStep struct {
	Text    string
	Since   int64
	Added   int
	Removed int
}

var changeDirRe = regexp.MustCompile(`^(?:(?:cd|pushd|Set-Location)\s+(?:"[^"]*"|'[^']*'|[^\s;&|]+)\s*(?:&&|;|$)\s*)+`)

func (b *rowBuilder) liveStep() LiveStep {
	for i := len(b.steps) - 1; i >= 0; i-- {
		tool := b.steps[i].Tool
		if tool == nil || !tool.Running || tool.showsOwnProgress() {
			continue
		}
		return LiveStep{Text: tool.liveText(), Since: b.startedAt(tool), Added: tool.Added, Removed: tool.Removed}
	}
	return LiveStep{}
}

func (b *rowBuilder) startedAt(tool *ToolCallEntry) int64 {
	started, seen := b.in.toolStartedAt[tool.CallID], b.in.callSeenAt[tool.CallID]
	since := cmp.Or(started, seen, tool.StartedAt)
	if seen > 0 {
		since = min(since, seen)
	}
	return since
}

func (e *ToolCallEntry) showsOwnProgress() bool {
	return e.ToolName == gateway.AskToolName || e.ToolName == gateway.AskWithUIToolName || e.ImageCall != nil || e.Drawing != DrawingNone
}

func (e *ToolCallEntry) liveText() string {
	verb, target := e.LiveVerb, e.Target
	switch {
	case e.Writing:
		target = ""
	case e.Variant == "command":
		target = commandGist(stringField(e.Args(), "command", "cmd", "script"))
	case verb == liveToolVerb(e.Variant, e.ToolName):
		name := e.ToolName
		if e.ToolName == codemodeTool {
			target = ""
			for _, call := range codemodeCalls(e.Details) {
				if call.Status == "running" {
					name = call.Name
				}
			}
		}
		verb = liveToolVerb(e.Variant, bareToolName(name))
	}
	return strings.TrimSpace(verb + " " + target)
}

func bareToolName(name string) string {
	if !strings.HasPrefix(name, "mcp__") {
		return name
	}
	return name[strings.LastIndex(name, "__")+2:]
}

func commandGist(command string) string {
	for line := range strings.Lines(command) {
		if gist := strings.TrimSpace(changeDirRe.ReplaceAllString(strings.TrimSpace(line), "")); gist != "" {
			if runes := []rune(gist); len(runes) > 512 {
				return string(runes[:512]) + "…"
			}
			return gist
		}
	}
	return FirstLine(command)
}
