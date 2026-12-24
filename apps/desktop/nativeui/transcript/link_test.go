package transcript

import "testing"

func TestOnLinkLeavesAnchorsToMarkdown(t *testing.T) {
	var opened []string
	st := &State{openExternal: func(url string) { opened = append(opened, url) }}
	if st.onLink("#usage") || len(opened) != 0 {
		t.Fatalf("anchor should fall through, opened %v", opened)
	}
	if !st.onLink("https://example.com") || len(opened) != 1 {
		t.Fatalf("external link should be handled, opened %v", opened)
	}
}
