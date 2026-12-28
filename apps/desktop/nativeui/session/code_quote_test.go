package session

import (
	"strings"
	"testing"
)

func TestCodeQuoteRoundTripsThroughLinkChipAndEnvelope(t *testing.T) {
	q, ok := NewCodeQuote(`src\store\a b.go`, 3, 7, "func a() {\n\treturn )\n}", "new", "为什么")
	if !ok {
		t.Fatal("valid selection rejected")
	}
	if q.Path != "src/store/a b.go" || q.Label != "a b.go:3-7" {
		t.Fatalf("quote = %#v", q)
	}
	link := DraftChipLink(q)
	body, chips := SplitDraftChips("看 " + link)
	if body != "看 "+DraftChipMark || len(chips) != 1 || chips[0] != DraftChip(q) {
		t.Fatalf("chips = %q %#v", body, chips)
	}
	parsed := ParseUserMessage(link, 0)
	if len(parsed.Parts) != 1 || parsed.Parts[0].Kind != UserPartCodeRef || parsed.CopyText != "[Code: a b.go:3-7]" {
		t.Fatalf("parsed = %#v", parsed)
	}
	envelope := "[Code: a b.go:3-7; ref=ctx-1]" + contextEnvelopeOpen + `<context kind="code" id="ctx-1">
The user attached this code selection.
path: src/store/a b.go
range: 3-7
diffSide: new
code:
  func a() {
  	return )
  }
comment:
  为什么
</context>` + contextEnvelopeClose
	parsed = ParseUserMessage(envelope, 0)
	if len(parsed.Parts) != 1 || parsed.Parts[0].URL != q.Href() {
		t.Fatalf("envelope = %#v", parsed.Parts)
	}
}

func TestCodeQuoteRejectsPathsOutsideTheWorkspace(t *testing.T) {
	for _, path := range []string{"", "/etc/passwd", `C:\a`, "../a", "a/../../b", "a\nb"} {
		if _, ok := NewCodeQuote(path, 1, 1, "x", "", ""); ok {
			t.Fatalf("path %q accepted", path)
		}
	}
	for _, bad := range []CodeQuote{{Path: "a", StartLine: 2, EndLine: 1, Text: "x"}, {Path: "a", StartLine: 1, EndLine: 1, Text: " "}} {
		if _, ok := ParseDraftChip(bad.Href(), "x"); ok {
			t.Fatalf("%#v accepted", bad)
		}
	}
	if _, ok := NewCodeQuote("a", 1, 1, strings.Repeat("x", 9000), "sideways", ""); ok {
		t.Fatal("unknown diff side accepted")
	}
}
