package terminalpanel

import (
	"strings"
	"testing"
)

func TestReadCursor(t *testing.T) {
	long := strings.Repeat("line of output\n", 1000)
	marked := long + "MARK"
	cases := []struct{ name, before, after, want string }{
		{"首次读取返回全部", "", "a\nb", "a\nb"},
		{"只返回追加", "$ ls\na", "$ ls\na\nb", "\nb"},
		{"没有新输出", "a\nb", "a\nb", ""},
		{"行内续写", ">>>", ">>> 1+1\n2\n>>>", " 1+1\n2\n>>>"},
		{"末行被改写时从该行起", "build\n10%", "build\n20%\ndone", "20%\ndone"},
		{"清屏后退回整屏", "old\noutput\nhere", "fresh", "fresh"},
		{"末尾被擦除", "a\nbc", "a\nb", ""},
		{"回滚缓冲从顶部截断", marked, marked[600:] + "\nnew", "\nnew"},
		{"截断且末行被改写", marked + "\n10%", marked[600:] + "\n20%", "20%"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := cursorAt(c.before).since(c.after); got != c.want {
				t.Fatalf("got %q, want %q", clipTest(got), c.want)
			}
		})
	}
}

func clipTest(s string) string {
	return s[:min(len(s), 80)]
}

func TestCapOutput(t *testing.T) {
	if out, skipped := capOutput("\nshort"); out != "short" || skipped != 0 {
		t.Fatalf("got %q, %d", out, skipped)
	}
	if _, skipped := capOutput(strings.Repeat("字", outputMaxChars)); skipped != 0 {
		t.Fatalf("limit counts characters, skipped %d", skipped)
	}
	out, skipped := capOutput("甲乙丙" + strings.Repeat("字", outputMaxChars-1) + "尾")
	if skipped != 3 || len([]rune(out)) != outputMaxChars || !strings.HasSuffix(out, "字尾") {
		t.Fatalf("skipped %d, kept %d", skipped, len([]rune(out)))
	}
}

func TestCapOutputStartsAtALine(t *testing.T) {
	line := strings.Repeat("字", 99) + "\n"
	text := strings.Repeat(line, outputMaxChars/100+3)
	out, skipped := capOutput(text + "尾巴")
	if !strings.HasPrefix(out, line) || !strings.HasSuffix(out, "尾巴") {
		t.Fatalf("starts with %q", clipTest(out))
	}
	if got := len([]rune(text+"尾巴")) - len([]rune(out)); got != skipped {
		t.Fatalf("skipped %d, really %d", skipped, got)
	}
	whole := strings.Repeat(line, outputMaxChars/100)
	if out, skipped = capOutput(line + whole); out != whole || skipped != 100 {
		t.Fatalf("a cut between lines moved: skipped %d", skipped)
	}
}

func TestTakeUnreadAdvancesPerPane(t *testing.T) {
	st := NewState()
	a, b := &Pane{ID: "a"}, &Pane{ID: "b"}
	if got := st.takeUnread(a, observation{text: "one"}); got != "one" {
		t.Fatalf("first read %q", got)
	}
	if got := st.takeUnread(a, observation{text: "one\ntwo"}); got != "\ntwo" {
		t.Fatalf("second read %q", got)
	}
	if got := st.takeUnread(b, observation{text: "one\ntwo"}); got != "one\ntwo" {
		t.Fatalf("other pane %q", got)
	}
	if got := st.takeUnread(a, observation{text: "editor", alt: true}); got != "editor" {
		t.Fatalf("full-screen program %q", got)
	}
	if got := st.takeUnread(a, observation{text: "one\ntwo\nthree"}); got != "\nthree" {
		t.Fatalf("after full-screen program %q", got)
	}
}
