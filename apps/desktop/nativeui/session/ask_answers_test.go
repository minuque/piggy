package session

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

var askTestQuestions = []BoardQuestion{
	{Header: "方案", Question: "放在哪里？", Options: []BoardOption{{Label: "cmd"}, {Label: "tools"}}},
	{Header: "范围", Question: "覆盖哪些？", Multiple: true, Options: []BoardOption{{Label: "工作台"}, {Label: "引导页"}, {Label: "设置页"}}},
}

func TestToggleOptionSingleClearsTextMultiKeepsIt(t *testing.T) {
	single := ToggleOption(BoardAnswer{Text: "自己写"}, "cmd", false)
	if single.Text != "" || !slices.Equal(single.Picked, []string{"cmd"}) {
		t.Fatalf("single pick must replace typed text, got %+v", single)
	}
	multi := ToggleOption(BoardAnswer{Picked: []string{"工作台"}, Text: "再加个错误态"}, "引导页", true)
	if multi.Text != "再加个错误态" || !slices.Equal(multi.Picked, []string{"工作台", "引导页"}) {
		t.Fatalf("multi pick must keep typed text, got %+v", multi)
	}
}

func TestFormatAskAnswersCombinesMultiAndAppendsFiles(t *testing.T) {
	got := FormatAskAnswers(askTestQuestions, []BoardAnswer{
		{Picked: []string{"cmd"}, Text: "残留"},
		{Picked: []string{"工作台", "引导页"}, Text: "错误态"},
	}, [][]string{{"spec.png"}, {"notes.md", "palette.go"}})
	want := "方案：残留 spec.png\n范围：工作台、引导页、错误态 notes.md palette.go"
	if got != want {
		t.Fatalf("formatted reply\n got %q\nwant %q", got, want)
	}
}

func TestAskReplyFilesFollowTheirQuestion(t *testing.T) {
	input, _ := json.Marshal(map[string]any{"questions": []map[string]any{
		{"header": "方案", "question": "放在哪里？", "options": []map[string]string{{"label": "cmd"}, {"label": "tools"}}},
		{"header": "范围", "question": "覆盖哪些？", "multiSelect": true, "options": []map[string]string{{"label": "工作台"}, {"label": "引导页"}}},
	}})
	reply := "方案：cmd spec.png\n范围：工作台、错误态 notes.md\n\n<attached_files>\n" +
		"- spec.png — image/png — 10\n" +
		"- notes.md — text/markdown — 12 — /tmp/notes.md\n" +
		"- loose.txt — text/plain — 3 — /tmp/loose.txt\n" +
		"</attached_files>"
	items := []gateway.TranscriptItem{
		{ID: "a1", Role: "assistant", Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "tc", ToolName: gateway.AskToolName, Input: input}}},
		{ID: "t1", Role: "tool", ToolCallID: "tc", ToolName: gateway.AskToolName, Status: "complete"},
		{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: reply}, {Type: "image", Data: "aW1n", MimeType: "image/png"}}},
	}
	rows := askRowAfterToolRow(t, BuildTimelineRows(items, nil, nil, nil, false, false, false))
	if len(rows[0].AskLines) != 2 {
		t.Fatalf("expected one folded ask row, got %+v", rows)
	}
	first, second := rows[0].AskLines[0], rows[0].AskLines[1]
	if !slices.Equal(first.Picked, []string{"cmd"}) || first.Custom != "" || len(first.Images) != 1 || len(first.Files) != 0 {
		t.Fatalf("first line should own the image only, got %+v", first)
	}
	if !slices.Equal(second.Picked, []string{"工作台"}) || second.Custom != "错误态" {
		t.Fatalf("multi line should combine picks and custom text, got %+v", second)
	}
	if len(second.Files) != 1 || second.Files[0].Name != "notes.md" || second.Files[0].Path != "/tmp/notes.md" {
		t.Fatalf("second line should own notes.md, got %+v", second.Files)
	}
	if len(rows[0].AskFiles) != 1 || rows[0].AskFiles[0].Name != "loose.txt" || len(rows[0].Images) != 0 {
		t.Fatalf("only unowned files stay on the record, got files=%+v images=%d", rows[0].AskFiles, len(rows[0].Images))
	}
}

func askRowAfterToolRow(t *testing.T, rows []TimelineRow) []TimelineRow {
	t.Helper()
	if len(rows) != 2 || rows[0].Role != "tools" || rows[1].Role != "ask" {
		t.Fatalf("expected the ask tool row then its record, got %+v", rows)
	}
	steps := rows[0].Steps
	if len(steps) != 1 || steps[0].Tool == nil || steps[0].Tool.ToolName != gateway.AskToolName {
		t.Fatalf("the tool row should hold the ask call, got %+v", steps)
	}
	return rows[1:]
}

func TestPendingAskShowsAsRunningToolRow(t *testing.T) {
	input := json.RawMessage(`{"questions":[{"question":"放在哪里？","options":[{"label":"cmd"}]}]}`)
	items := []gateway.TranscriptItem{
		{ID: "u0", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "开始"}}},
		{ID: "a1", Role: "assistant", Timestamp: 2000, Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "tc", ToolName: gateway.AskToolName, Input: input}}},
		{ID: "t1", Role: "tool", ToolCallID: "tc", ToolName: gateway.AskToolName, Status: "running", Timestamp: 2100},
	}
	rows := BuildTimelineRows(items, nil, nil, nil, true, false, false)
	last := rows[len(rows)-1]
	if last.Role != "tools" || len(last.Steps) != 1 || last.Steps[0].Tool == nil {
		t.Fatalf("pending ask should show as a tool row, got %+v", rows)
	}
	if tool := last.Steps[0].Tool; !tool.Running || tool.LiveVerb != locales.ToolRunningNamed(gateway.AskToolName) {
		t.Fatalf("pending ask tool = %+v", tool)
	}
	if b := AskBoard(items); b == nil || b.ID != "tc" {
		t.Fatalf("a running ask should open the board, got %+v", b)
	}
	items[2].Status = "error"
	if b := AskBoard(items); b != nil {
		t.Fatalf("a stopped ask should not open the board, got %+v", b)
	}
}

func TestAskRecordReadsAnswersFromToolResult(t *testing.T) {
	input, _ := json.Marshal(map[string]any{"questions": []map[string]any{
		{"header": "方案", "question": "放在哪里？", "options": []map[string]string{{"label": "cmd"}, {"label": "tools"}}},
	}})
	details := json.RawMessage(`{"answers":[{"questionIndex":0,"question":"放在哪里？","kind":"option","answer":"cmd"}]}`)
	reply := "方案：cmd spec.png\n\n<attached_files>\n- spec.png — image/png — 10\n</attached_files>"
	items := []gateway.TranscriptItem{
		{ID: "a1", Role: "assistant", Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "tc", ToolName: gateway.AskToolName, Input: input}}},
		{ID: "t1", Role: "tool", ToolCallID: "tc", ToolName: gateway.AskToolName, Status: "complete", Details: details,
			Content: []gateway.ContentPart{{Type: "text", Text: reply}, {Type: "image", Data: "aW1n", MimeType: "image/png"}}},
		{ID: "a2", Role: "assistant", Content: []gateway.ContentPart{{Type: "text", Text: "好，用 cmd"}}},
	}
	rows := BuildTimelineRows(items, nil, nil, nil, false, false, false)
	var ask *TimelineRow
	for i := range rows {
		if rows[i].Role == "ask" {
			ask = &rows[i]
		}
	}
	if ask == nil || len(ask.AskLines) != 1 {
		t.Fatalf("expected an ask record from the tool result, got %+v", rows)
	}
	if line := ask.AskLines[0]; !slices.Equal(line.Picked, []string{"cmd"}) || len(line.Images) != 1 {
		t.Fatalf("answer line should pick cmd and own the image, got %+v", line)
	}
	if last := rows[len(rows)-1]; last.Role != "assistant" {
		t.Fatalf("the reply after the ask should stay, got %+v", last)
	}
}

func TestInterruptedAskShowsStoppedToolRow(t *testing.T) {
	input := json.RawMessage(`{"questions":[{"question":"放在哪里？","options":[{"label":"cmd"}]}]}`)
	items := []gateway.TranscriptItem{
		{ID: "u0", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "开始"}}},
		{ID: "a1", Role: "assistant", Status: "aborted", Timestamp: 2000, Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "tc", ToolName: gateway.AskToolName, Input: input}}},
	}
	rows := BuildTimelineRows(items, nil, nil, nil, false, false, false)
	var tools *TimelineRow
	for i := range rows {
		if rows[i].Role == "tools" {
			tools = &rows[i]
		}
		if rows[i].Role == "ask" {
			t.Fatalf("an unanswered ask has no record, got %+v", rows[i])
		}
	}
	if tools == nil || len(tools.Steps) != 1 || tools.Steps[0].Tool.Running {
		t.Fatalf("interrupted ask should stay as a stopped tool row, got %+v", rows)
	}
	if !strings.HasPrefix(tools.SummaryLabel, locales.Stopped()) {
		t.Fatalf("interrupted ask summary = %q, want stopped", tools.SummaryLabel)
	}
}
