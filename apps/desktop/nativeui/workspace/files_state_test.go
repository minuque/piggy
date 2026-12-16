package workspace

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestUniqueSuffixMatch(t *testing.T) {
	entries := []gateway.FileSearchEntry{
		{Path: "apps/desktop/nativeui/terminalpanel/", Kind: "directory"},
		{Path: "apps/desktop/nativeui/terminalpanel/rpc.go", Kind: "file"},
		{Path: "apps/desktop/nativeui/browserpanel/rpc.go", Kind: "file"},
		{Path: "apps/desktop/nativeui/xterminalpanel/rpc.go", Kind: "file"},
	}
	cases := map[string]string{
		"terminalpanel/rpc.go": "apps/desktop/nativeui/terminalpanel/rpc.go",
		"TerminalPanel/RPC.go": "apps/desktop/nativeui/terminalpanel/rpc.go",
		"rpc.go":               "",
		"missing/rpc.go":       "",
		"terminalpanel":        "",
	}
	for in, want := range cases {
		if got := uniqueSuffixMatch(entries, in); got != want {
			t.Errorf("uniqueSuffixMatch(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestRetargetFileTab(t *testing.T) {
	st := NewState()
	st.OpenFiles.Set([]string{"a.go", "short/b.go", "c.go"})
	st.retargetFileTab("short/b.go", "full/short/b.go")
	if got, want := st.OpenFiles.Peek(), []string{"a.go", "full/short/b.go", "c.go"}; !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	st.OpenFiles.Set([]string{"full/short/b.go", "short/b.go"})
	st.retargetFileTab("short/b.go", "full/short/b.go")
	if got, want := st.OpenFiles.Peek(), []string{"full/short/b.go"}; !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
