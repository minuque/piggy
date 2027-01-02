package main

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func isEnglishLocale() bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(labLocale)), "en")
}

func initLabLocaleEnv() {
	if tag := strings.TrimSpace(labLocale); tag != "" {
		_ = os.Setenv("MYGO_LOCALE", tag)
	}
}

func applyLabLocale() {
	if tag := strings.TrimSpace(labLocale); tag != "" {
		mygo.App.SetLocale(tag)
	}
}

func labText(zh, en string) string {
	if isEnglishLocale() {
		return en
	}
	return zh
}

var enSessionTitles = map[string]string{
	"s-side":          "Verify state source",
	"s-preview":       "File preview & annotations",
	"s-preview-many":  "Artifact groups",
	"s-rich":          "Markdown & tool calls",
	"s-stream":        "Streaming response",
	"s-queue":         "Queued follow-ups",
	"s-ask":           "Design Lab architecture Q&A",
	"s-genui":         "Charts & tables",
	"s-genui-ask":     "Interactive decision cards",
	"s-genui-drawing": "Architecture diagrams",
	"s-external":      "External CLI session",
	"s-ext-outdated":  "Extensions pending reload",
	"s-retry":         "Retry & recovery",
	"s-media":         "Images, audio & video",
	"s-compact":       "Auto-compacting context",
	"s-ctx-near":      "Near compaction threshold",
	"s-ctx-over":      "Over compaction limit",
	"s-ctx-off":       "Auto-compact disabled",
	"s-ctx-freed":     "Context compacted",
	"s-tasks":         "Background tasks & subagents",
	"s-fork":          "Fork: serial checks",
	"s-no-project":    "Weekend hiking packing list",
	"s-ext":           "Extension widgets & dialogs",
	"s-error":         "Aborted & failed turns",
	"s-histfail":      "History read error",
	"s-long":          "Long thread (160 messages)",
	"s-child":         "Review composer IME handling",
	"s-sub-e2e":       "Run full e2e suite",
	"s-sub-search":    "Audit hardcoded styles",
	"s-sub-docs":      "Organize docs directory",
	"s-sub-old":       "Split tasks",
}

const enRichMarkdown = "## Summary\n\nBoth the sidebar and transcript read from `session.Hub`, so mock data plugs in **without** touching `nativeui`.\n\n" +
	"### Key points\n\n1. `GatewayClient` is an interface and can be swapped wholesale\n2. History streams via `TranscriptPage`; live updates via `session_progress`\n   - Deltas: `assistant_delta`\n   - Completion: `item_finished`\n3. Settings pages all route through `DoJSON`\n\n" +
	"```go\nfunc (c *labClient) Prompt(ctx context.Context, id, msg, batch string) (*gateway.SessionSnapshot, error) {\n\treturn c.startTurn(id, msg)\n}\n```"

const enLongUserMessage = "Please walk through the native workbench coverage checklist:\n" +
	"1. Sidebar project groups and pinned ordering\n" +
	"2. Long session title truncation and hover tooltip\n" +
	"3. Auto-stick on streaming and manual scroll detach\n" +
	"4. Fade-collapse and expand toggle for long user bubbles\n" +
	"5. Reply quote chips and file mention chips\n" +
	"6. Slash commands and skill trigger chips\n" +
	"7. Local shell commands, context-excluded runs, and non-zero exits\n" +
	"8. Model switch and thinking level dividers\n" +
	"9. Auto-compaction, context handoff, and branch summary rows\n" +
	"10. Queued send failures and extension notices\n" +
	"11. External CLI read-only follow bar and fork action\n" +
	"12. Summarize any remaining gaps once verified."

func localizeWorld(w *labWorld) {
	if !isEnglishLocale() {
		return
	}
	for _, s := range w.sessions {
		if title, ok := enSessionTitles[s.meta.ID]; ok {
			s.meta.SessionName = title
		} else if strings.HasPrefix(s.meta.ID, "s-archived-") {
			s.meta.SessionName = "Fix sidebar refresh after drag"
		}
		switch s.meta.ID {
		case "s-rich":
			s.history = enRichHistory()
		case "s-tasks":
			localizeTasksSession(s)
		case "s-ask":
			localizeAskSession(s)
		case "s-child":
			s.history = []gateway.TranscriptItem{
				userAt("s-child-u1", ts(62), "Review composer IME handling"),
				assistantAt("s-child-a1", ts(63), text("Reading composer/view.go first.")),
			}
		case "s-sub-e2e":
			s.history = []gateway.TranscriptItem{
				userAt("s-sub-e2e-u1", ts(62), "Run full e2e suite and pinpoint failures"),
				assistantAt("s-sub-e2e-a1", ts(63), text("Connection dropped while starting the test case.")),
			}
		case "s-sub-search":
			s.history = []gateway.TranscriptItem{
				userAt("s-sub-search-u1", ts(62), "Find any hardcoded colors or font sizes"),
				assistantAt("s-sub-search-a1", ts(63), text("No hardcoded colors found.")),
			}
		case "s-sub-docs":
			s.history = []gateway.TranscriptItem{
				userAt("s-sub-docs-u1", ts(62), "Organize docs directory"),
				assistantAt("s-sub-docs-a1", ts(63), text("Merged two duplicate guides.")),
			}
		}
	}
}

func enRichHistory() []gateway.TranscriptItem {
	readCall, readRes := toolPair("c-read", "read", ts(2), map[string]any{"path": `apps\desktop\nativeui\app.go`, "offset": 60, "limit": 40}, "func NewWorkbench(opts WorkbenchOptions) *Workbench {\n\tw := &Workbench{\n\t\tpickDirectory: opts.PickDirectory,\n\t...", false)
	grepCall, grepRes := toolPair("c-grep", "grep", ts(2), map[string]any{"pattern": "GatewayClient", "path": "apps/desktop/nativeui"}, "nativeui/aliases.go:9\nnativeui/app.go:23\nnativeui/session/hub.go:30", false)
	editCall, editRes := toolPair("c-edit", "edit", ts(3), map[string]any{"path": `docs\DESIGN.md`, "oldText": "Design Lab is the source of truth\nOld debug entry", "newText": "Design Lab is the source of truth\nNative lab: go run ./cmd/designlab\nOne window per scenario"}, "Successfully replaced text in docs/DESIGN.md", false)
	writeCall, writeRes := toolPair("c-write", "write", ts(3), map[string]any{"path": `apps\desktop\cmd\designlab\main.go`, "content": "package main\n\nfunc main() {\n\trun()\n}\n"}, "Wrote 5 lines", false)
	bashCall, bashRes := toolPair("c-bash", "bash", ts(4), map[string]any{"command": "go vet ./cmd/designlab"}, "", false)
	failCall, failRes := toolPair("c-fail", "bash", ts(4), map[string]any{"command": "go test ./nativeui/... -run TestMissing"}, "--- FAIL: TestMissing (0.00s)\n    app_test.go:12: expected 3 rows, got 2\nFAIL\nexit status 1", true)
	webCall, webRes := toolPair("c-web", "web_search", ts(5), map[string]any{"query": "mygo ui router gallery example"}, "1. examples/gallery — A tour of the toolkit\n2. docs/ui/router.md", false)
	termCall, termRes := toolPair("c-term", "terminal_open", ts(5), map[string]any{"command": "pnpm dev", "title": "Website"}, "term-lab-1 \"Website\" · running · listening on :5173\nready in 180 ms", false)
	termRes.Details = json.RawMessage(`{"subject":{"terminalId":"term-lab-1","title":"Website","command":"pnpm dev","status":"running","ports":[5173],"waited":"match"}}`)
	replyUser := "/skill:show-me ref " +
		replyRefLink("s-rich", "r-a4", "State driven by session.Hub", "Both the sidebar and transcript read from session.Hub, so mock data plugs in without touching nativeui.", "Include the queued message state source too") +
		" and double-check the init order in @apps/desktop/nativeui/app.go."
	return []gateway.TranscriptItem{
		userAt("r-u1", ts(0), "Check if nativeui can take mock data, and document the design-lab setup.\n\nRequirements:\n- Keep production code untouched\n- Cover every UI state"),
		assistantAt("r-a1", ts(1), thinking("Check what Workbench depends on. It receives Client via WorkbenchOptions, and Hub only reads GatewayClient."), text("I'll read the entry point and interface definitions first."), readCall, grepCall),
		readRes, grepRes,
		systemAt("r-e1", ts(1), gateway.SystemEvent{Kind: "model_change", Model: &gateway.ModelRef{Provider: "anthropic", ID: "claude-opus-5-5"}, Previous: json.RawMessage(`{"provider":"anthropic","id":"claude-sonnet-5-5"}`)}),
		systemAt("r-e2", ts(1), gateway.SystemEvent{Kind: "thinking_level_change", ThinkingLevel: "high"}),
		assistantAt("r-a2", ts(3), text("The interface can be swapped cleanly. Updating the docs and adding the entry point."), editCall, writeCall),
		editRes, writeRes,
		assistantAt("r-a3", ts(4), text("Running checks now."), bashCall, failCall, webCall, termCall),
		bashRes, failRes, webRes, termRes,
		shellAt("r-sh1", ts(4)+20_000, "git status -s", "M apps/desktop/cmd/designlab/fixtures.go\n", 0, false),
		shellAt("r-sh2", ts(4)+30_000, "echo local-only", "local-only\n", 0, true),
		shellAt("r-sh3", ts(4)+40_000, "go test ./cmd/designlab -run TestNone", "testing: warning: no tests to run\nexit status 1\n", 1, false),
		userAt("r-u2", ts(6), "Summarize the findings"),
		assistantAt("r-a4", ts(7), thinking("Summarize conclusions, trade-offs, and the mock entry point."), text(enRichMarkdown)),
		userAt("r-u3", ts(8), replyUser),
		assistantAt("r-a7", ts(9), text("`NewWorkbench` creates `session.Hub` first, then binds the queued message listener.")),
		userAt("r-u4", ts(10), enLongUserMessage),
		assistantAt("r-a8", ts(11), text("Checklist received — filling in the remaining states one by one.")),
	}
}

func localizeTasksSession(s *labSession) {
	for i := range s.tasks {
		switch s.tasks[i].ID {
		case "t1":
			s.tasks[i].Description = "Review composer"
			s.tasks[i].Prompt = "Review composer IME handling"
			s.tasks[i].Steps = []string{"Read composer/view.go", "Run IME tests"}
		case "t5":
			s.tasks[i].Description = "Organize docs"
			s.tasks[i].Prompt = "Organize docs directory"
		}
	}
	spawnCall, spawnRes := toolPair("tk-spawn", "subagent_spawn", ts(61), map[string]any{"name": "reviewer", "task": "Review composer IME handling"}, "Started reviewer on anthropic/claude-opus-5-5.", false)
	spawnRes.Details = json.RawMessage(`{"subject":{"name":"reviewer","sessionId":"s-child","state":"working"}}`)
	e2eCall, e2eRes := toolPair("tk-e2e", "subagent_spawn", ts(61), map[string]any{"name": "e2e", "task": "Run full e2e suite and pinpoint failures"}, "Started e2e on anthropic/claude-opus-5-5.", false)
	e2eRes.Details = json.RawMessage(`{"subject":{"name":"e2e","sessionId":"s-sub-e2e","state":"failed"}}`)
	searchCall, searchRes := toolPair("tk-search", "subagent_spawn", ts(61), map[string]any{"name": "searcher", "task": "Audit hardcoded colors and font sizes across nativeui"}, "Started searcher on openai/gpt-5.2.", false)
	searchRes.Details = json.RawMessage(`{"subject":{"name":"searcher","sessionId":"s-sub-search","state":"working"}}`)
	stopCall, stopRes := toolPair("tk-stop", "subagent_stop", ts(61), map[string]any{"name": "docs"}, "docs · stopped", false)
	stopRes.Details = json.RawMessage(`{"subject":{"name":"docs","sessionId":"s-sub-docs","state":"stopped"}}`)
	termCall, termRes := toolPair("tk-term", "terminal_open", ts(61), map[string]any{"command": "pnpm dev", "title": "Website"}, "listening on :5173", false)
	termRes.Details = json.RawMessage(`{"subject":{"terminalId":"term-lab-1","title":"Website","command":"pnpm dev","status":"running","ports":[5173]}}`)
	history := []gateway.TranscriptItem{
		userAt("tk-u1", ts(60), "Run checks across all three packages in parallel"),
		assistantAt("tk-a1", ts(61), text("Background tasks started.")),
	}
	for i := range s.tasks {
		history = append(history, gateway.TranscriptItem{ID: "tk-" + s.tasks[i].ID, Role: "task", Task: &s.tasks[i], Timestamp: ts(61)})
	}
	history = append(history,
		assistantAt("tk-a2", ts(61), spawnCall, e2eCall, searchCall, stopCall, termCall),
		spawnRes, e2eRes, searchRes, stopRes, termRes,
		systemAt("tk-r1", ts(62), gateway.SystemEvent{
			Kind:       "extension_message",
			CustomType: "piggy.subagent",
			Content:    []gateway.ContentPart{text("<sender kind=\"subagent\" name=\"searcher\" state=\"idle\">\n## Hardcoded style audit\n\nNo hardcoded colors or raw font sizes found outside `theme`.\n</sender>")},
			Subject:    json.RawMessage(`{"name":"searcher","sessionId":"s-sub-search","state":"idle","kind":"report"}`),
		}),
	)
	s.history = history
}

func localizeAskSession(s *labSession) {
	allowCustom := false
	answeredInput := map[string]any{"questions": []map[string]any{
		{"header": "Plan", "question": "Where should design-lab live?", "options": []map[string]string{{"label": "cmd/designlab"}, {"label": "Build tag"}}},
		{"header": "Scope", "question": "What should v1 cover?", "multiSelect": true, "options": []map[string]string{{"label": "Full workbench"}, {"label": "Onboarding"}, {"label": "Error states"}, {"label": "Settings"}}},
		{"header": "Strategy", "question": "How should long answers and attachments display?", "options": []map[string]string{{"label": "Show everything inline"}, {"label": "Collapse behind toggle"}}},
	}}
	answeredRaw, _ := json.Marshal(answeredInput)
	custom := "Show everything inline, render long answers full-width, and match attachment icons by file extension."
	details, _ := json.Marshal(map[string]any{"answers": []map[string]any{
		{"questionIndex": 0, "question": "Where should design-lab live?", "kind": "option", "answer": "cmd/designlab"},
		{"questionIndex": 1, "question": "What should v1 cover?", "kind": "multi", "answer": "Reconnect notice", "selected": []string{"Full workbench", "Onboarding"}},
		{"questionIndex": 2, "question": "How should long answers and attachments display?", "kind": "custom", "answer": custom},
	}})
	reply := "Plan: cmd/designlab palette.go\nScope: Full workbench, Onboarding, Reconnect notice qa-card-spec.png\nStrategy: " + custom + " design-notes.md\n\n<attached_files>\n" +
		"- design-notes.md — text/markdown — 12288 — " + labCwdMain + `\docs\design-notes.md` + "\n" +
		"- palette.go — text/x-go — 4301 — " + labCwdMain + `\apps\desktop\nativeui\theme\palette.go` + "\n" +
		"- qa-card-spec.png — image/png — 188416 — " + labCwdMain + `\.piggy\attachments\qa-card-spec.png` + "\n" +
		"</attached_files>"
	pendingInput := map[string]any{"questions": []map[string]any{
		{"header": "Plan", "question": "Where should design-lab live?", "options": []map[string]string{{"label": "cmd/designlab", "description": "Standalone entry point, excluded from release builds"}, {"label": "Build tag", "description": "Reuse main binary with a designlab build tag"}}},
		{"header": "Scope", "question": "What should v1 cover?", "multiSelect": true, "options": []map[string]string{{"label": "Full workbench"}, {"label": "Onboarding"}, {"label": "Error states"}, {"label": "Settings"}}},
		{"header": "Theme", "question": "Which theme should be default?", "allowCustom": allowCustom, "options": []map[string]string{{"label": "System"}, {"label": "Light"}, {"label": "Dark"}}},
	}}
	pendingRaw, _ := json.Marshal(pendingInput)
	m := labModels[0].ref()
	s.history = []gateway.TranscriptItem{
		userAt("askd-u1", ts(22), "Help me plan design-lab"),
		{ID: "askd-a1", Role: "assistant", Status: "complete", Model: &m, Timestamp: ts(23), Content: []gateway.ContentPart{
			text("A few details to confirm before starting."),
			{Type: "toolCall", ToolCallID: "askd-call", ToolName: gateway.AskToolName, Input: answeredRaw},
		}},
		{ID: "askd-r1", Role: "tool", ToolCallID: "askd-call", ToolName: gateway.AskToolName, Input: answeredRaw, Details: details, Status: "complete", Timestamp: ts(24),
			Content: []gateway.ContentPart{text(reply)}},
		assistantAt("askd-a2", ts(25), text("Got it — spinning up a standalone `cmd/designlab` entry point covering the workbench and onboarding first.")),
		userAt("ask-u1", ts(26), "Refine v2 scope as well"),
		{ID: "ask-a1", Role: "assistant", Status: "complete", Model: &m, Timestamp: ts(27), Content: []gateway.ContentPart{
			text("Confirm a couple of choices before we proceed."),
			{Type: "toolCall", ToolCallID: "ask-call", ToolName: gateway.AskToolName, Input: pendingRaw},
		}},
		{ID: "ask-r1", Role: "tool", ToolCallID: "ask-call", ToolName: gateway.AskToolName, Input: pendingRaw, Status: "running", Timestamp: ts(27)},
	}
}
