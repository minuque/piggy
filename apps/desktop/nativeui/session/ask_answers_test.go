package session

import (
	"encoding/json"
	"slices"
	"testing"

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
	rows := BuildTimelineRows(items, nil, nil, nil, false, false, false)
	if len(rows) != 1 || rows[0].Role != "ask" || len(rows[0].AskLines) != 2 {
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
