package theme

import "testing"

func TestDuotoneIconsParse(t *testing.T) {
	loadDuotoneIcons()
	if len(duotoneIcons) == 0 {
		t.Fatal("expected vendored duotone icons")
	}
	required := []string{
		"message-square", "folder-open", "folders", "terminal",
		"cpu", "plug", "wrench", "zap", "file-code", "file-text",
		"layers", "search", "filter", "keyboard", "git-compare",
		"archive", "circle-alert", "wifi-off", "lock", "globe", "inbox",
	}
	for _, name := range required {
		layers := lookupDuotone(name)
		if len(layers) == 0 {
			t.Errorf("duotone icon %q has no layers", name)
		}
	}
}
