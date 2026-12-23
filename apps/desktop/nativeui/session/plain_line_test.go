package session

import "testing"

func TestPlainLineReadsLikeASentence(t *testing.T) {
	for in, want := range map[string]string{
		"## 结论\n正文":           "结论",
		"---\n\n- **已修好** 登录": "已修好 登录",
		"```\ncode\n```":      "code",
		"1. 先看 `main.go`":     "先看 main.go",
		"\n\n> 引用":            "引用",
		"普通一句话":               "普通一句话",
	} {
		if got := PlainLine(in); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}
