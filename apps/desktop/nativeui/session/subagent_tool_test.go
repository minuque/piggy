package session

import (
	"encoding/json"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestSubagentMessageRow(t *testing.T) {
	cases := []struct{ name, content, subject, title, detail, body, level string }{
		{"汇报", "<sender kind=\"subagent\" name=\"reviewer\" state=\"idle\">\n没问题\n第二行 <\\/sender>\n</sender>", `{"name":"reviewer","sessionId":"s1","state":"idle","kind":"report"}`, "reviewer 已汇报", "没问题", "没问题\n第二行 </sender>", ""},
		{"失败", "<sender kind=\"subagent\" name=\"reviewer\" state=\"failed\">\n429\n</sender>", `{"name":"reviewer","sessionId":"s1","state":"failed","kind":"report"}`, "reviewer 失败", "429", "429", "error"},
		{"中途提问", "<sender kind=\"subagent\" name=\"reviewer\" state=\"working\">\n用哪个分支？\n</sender>", `{"name":"reviewer","sessionId":"s1","state":"working","kind":"message"}`, "reviewer 发来消息", "用哪个分支？", "用哪个分支？", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row, ok := buildSystemTimelineRow(gateway.TranscriptItem{ID: "e", Event: &gateway.SystemEvent{
				Kind: "extension_message", CustomType: SubagentCustomType, Subject: json.RawMessage(c.subject),
				Content: []gateway.ContentPart{{Type: "text", Text: c.content}},
			}})
			if !ok || row.EventTitle != c.title || row.EventDetail != c.detail || row.EventBody != c.body || row.EventLevel != c.level {
				t.Fatalf("got %+v", row)
			}
			if row.Subagent == nil || row.Subagent.SessionID != "s1" {
				t.Fatalf("subject = %+v", row.Subagent)
			}
		})
	}
}
