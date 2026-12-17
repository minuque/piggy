package contextview

import (
	"strings"
	"testing"
)

func TestToolDocMarkdownKeepsOrderAndNests(t *testing.T) {
	doc, ok := toolDocMarkdown(`{"name":"ask","description":"Ask a|b","parameters":{"type":"object","required":["z"],"properties":{"z":{"type":"array","items":{"type":"object","properties":{"k":{"enum":["a","b"],"description":"line\nnext"}}}},"a":{"type":["string","null"]}}}}`)
	if !ok {
		t.Fatal("not parsed")
	}
	want := []string{
		"| `z` *required* | `object[]` |  |",
		"| `z[].k` | `\"a\" \\| \"b\"` | line next |",
		"| `a` | `string \\| null` |  |",
	}
	at := 0
	for _, w := range want {
		i := strings.Index(doc[at:], w)
		if i < 0 {
			t.Fatalf("missing %q in\n%s", w, doc)
		}
		at += i
	}
	if _, ok := toolDocMarkdown(`{"description":"x"}`); ok {
		t.Fatal("parsed without a name")
	}
}
