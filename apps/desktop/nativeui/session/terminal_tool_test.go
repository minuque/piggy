package session

import (
	"encoding/json"
	"testing"
)

func TestDescribeTerminal(t *testing.T) {
	cases := []struct{ name, tool, input, details, verb, target string }{
		{"标题与命令不同", "terminal_open", `{"command":"npm run dev"}`, `{"subject":{"terminalId":"t1","title":"站点","command":"npm run dev","ports":[5173]}}`, "已启动终端", "站点 · npm run dev · :5173"},
		{"标题取自命令时不重复", "terminal_read", `{"terminalId":"t1"}`, `{"subject":{"terminalId":"t1","title":"npm run","command":"npm run dev","exitCode":1}}`, "已读取终端", "npm run dev · 退出码 1"},
		{"输入显示按键", "terminal_send", `{"terminalId":"t1","text":"npm test","keys":["Enter"]}`, `{"subject":{"terminalId":"t1","title":"站点"}}`, "已输入终端", "站点 · npm test Enter"},
		{"输入还没有结果时带终端编号", "terminal_send", `{"terminalId":"t1","data":"y"}`, ``, "已输入终端", "t1 · y"},
		{"还没有结果时用参数", "terminal_read", `{"terminalId":"t1"}`, ``, "已读取终端", "t1"},
		{"重复关闭另说", "terminal_close", `{"terminalId":"t1"}`, `{"subject":{"terminalId":"t1","status":"closed","missing":true}}`, "终端早已关闭", "t1"},
		{"其他工具不变", "web_search", `{}`, ``, "web_search", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := describeTerminal(&ToolCallEntry{ToolName: c.tool, Verb: c.tool, Input: json.RawMessage(c.input), Details: json.RawMessage(c.details)})
			if got.Verb != c.verb || got.Target != c.target {
				t.Fatalf("got %q %q", got.Verb, got.Target)
			}
		})
	}
}
