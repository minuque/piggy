package session

import (
	"encoding/json"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestDescribeSubagent(t *testing.T) {
	cases := []struct{ name, tool, input, details, verb, live, target string }{
		{"启动时还没有结果", "subagent_spawn", `{"name":"reviewer","task":"审查登录\n细节"}`, ``, "已启动子代理", "正在启动子代理", "reviewer · 审查登录"},
		{"等到失败", "subagent_spawn", `{"name":"reviewer","task":"审查登录","wait":true}`, `{"subject":{"name":"reviewer","sessionId":"s1","state":"failed"}}`, "已启动子代理", "正在启动子代理", "reviewer · 审查登录 · 失败"},
		{"发给子代理", "subagent_send", `{"to":"reviewer","message":"再看一遍"}`, `{"subject":{"name":"reviewer","sessionId":"s1","state":"working"}}`, "已给子代理发消息", "正在给子代理发消息", "reviewer · 再看一遍"},
		{"发给主代理", "subagent_send", `{"to":"main","message":"用哪个分支"}`, ``, "已给子代理发消息", "正在给子代理发消息", "主代理 · 用哪个分支"},
		{"停止不重复写状态", "subagent_stop", `{"name":"reviewer"}`, `{"subject":{"name":"reviewer","state":"stopped"}}`, "已停止子代理", "正在停止子代理", "reviewer"},
		{"列出数量", "subagent_list", `{}`, `{"subject":{"count":2}}`, "已列出子代理", "正在列出子代理", "2 个"},
		{"其他工具不变", "web_search", `{"name":"x"}`, ``, "web_search", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := describeTool(&ToolCallEntry{ToolName: c.tool, Verb: c.tool, Input: json.RawMessage(c.input), Details: json.RawMessage(c.details)})
			if got.Verb != c.verb || got.LiveVerb != c.live || got.Target != c.target {
				t.Fatalf("got %q %q %q", got.Verb, got.LiveVerb, got.Target)
			}
		})
	}
}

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
