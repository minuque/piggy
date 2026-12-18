package kit

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

var keyAliases = map[string]string{"esc": "escape", "return": "enter"}

var keyModifiers = map[string]string{"ctrl": "Ctrl", "shift": "Shift", "alt": "Alt", "super": "Super"}

func ParseKeybinding(s string) (ui.KeyShortcut, bool) {
	if s == "" || strings.HasSuffix(s, "++") {
		return ui.KeyShortcut{}, false
	}
	parts := strings.Split(s, "+")
	name := parts[len(parts)-1]
	if alias, ok := keyAliases[name]; ok {
		name = alias
	}
	acc := make([]string, 0, len(parts))
	for _, m := range parts[:len(parts)-1] {
		mod, ok := keyModifiers[m]
		if !ok {
			return ui.KeyShortcut{}, false
		}
		acc = append(acc, mod)
	}
	k, err := ui.ParseKeyShortcut(strings.Join(append(acc, name), "+"))
	if err != nil || k.IsZero() {
		return ui.KeyShortcut{}, false
	}
	return k, true
}

func FormatKeybinding(k ui.KeyShortcut) string {
	s := strings.ToLower(k.Accelerator())
	s = strings.Replace(s, "pageup", "pageUp", 1)
	return strings.Replace(s, "pagedown", "pageDown", 1)
}

func KeybindingText(s string) string {
	if k, ok := ParseKeybinding(s); ok {
		return k.String()
	}
	return s
}

func KeybindingHint(keyFor func(id string) string, id string) func() string {
	return func() string { return KeybindingText(keyFor(id)) }
}

func FixedKeyHint(key string) func() string {
	return func() string { return KeybindingText(key) }
}
