package mcp

import (
	"regexp"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

var (
	reSpawnError   = regexp.MustCompile(`^spawn (.+) (ENOENT|EACCES|EPERM)$`)
	reNetworkError = regexp.MustCompile(`\b(ECONNREFUSED|ENOTFOUND|ETIMEDOUT)\b|(?i)\btimed out\b|^fetch failed$`)
)

func mcpErrorTitle(raw string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(raw), "\n")
	first = strings.TrimSpace(first)
	if m := reSpawnError.FindStringSubmatch(first); m != nil {
		if m[2] == "ENOENT" {
			return locales.McpErrorCommandNotFound(m[1])
		}
		return locales.McpErrorCommandDenied(m[1])
	}
	m := reNetworkError.FindStringSubmatch(first)
	switch {
	case m == nil:
		return ""
	case m[1] == "ECONNREFUSED":
		return locales.McpErrorRefused()
	case m[1] == "ENOTFOUND":
		return locales.McpErrorHostNotFound()
	case m[1] == "ETIMEDOUT" || strings.EqualFold(m[0], "timed out"):
		return locales.McpErrorTimeout()
	}
	return locales.McpErrorUnreachable()
}
