package mcp

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestMcpErrorTitleClassifiesCommonCausesOnly(t *testing.T) {
	for raw, want := range map[string]string{
		"spawn npx ENOENT": locales.McpErrorCommandNotFound("npx"),
		"spawn C:\\Program Files\\x.exe ENOENT\nstderr":  locales.McpErrorCommandNotFound("C:\\Program Files\\x.exe"),
		"spawn ./run.sh EACCES":                          locales.McpErrorCommandDenied("./run.sh"),
		"connect ECONNREFUSED 127.0.0.1:3000":            locales.McpErrorRefused(),
		"getaddrinfo ENOTFOUND mcp.example.com":          locales.McpErrorHostNotFound(),
		"MCP request initialize timed out after 60000ms": locales.McpErrorTimeout(),
		"fetch failed": locales.McpErrorUnreachable(),
		"Process exited with code 1\nECONNREFUSED in stderr": "",
		"something odd happened":                             "",
		"":                                                   "",
	} {
		if got := mcpErrorTitle(raw); got != want {
			t.Errorf("mcpErrorTitle(%q) = %q, want %q", raw, got, want)
		}
	}
}
