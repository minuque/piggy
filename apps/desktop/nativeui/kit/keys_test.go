package kit

import (
	"runtime"
	"slices"
	"testing"
)

func TestShortcutPartsSplitIntoOneCapPerKey(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip()
	}
	for key, want := range map[string][]string{
		"ctrl+shift+u": {"Ctrl", "Shift", "U"},
		"ctrl+up":      {"Ctrl", "↑"},
		"alt+p":        {"Alt", "P"},
		"shift+tab":    {"Shift", "Tab"},
		"escape":       {"Esc"},
		"ctrl+,":       {"Ctrl", ","},
		"ctrl+`":       {"Ctrl", "`"},
	} {
		k, ok := ParseKeybinding(key)
		if !ok {
			t.Fatalf("%s 解析失败", key)
		}
		if got := ShortcutParts(k); !slices.Equal(got, want) {
			t.Errorf("%s 拆成 %q，应为 %q", key, got, want)
		}
	}
}
