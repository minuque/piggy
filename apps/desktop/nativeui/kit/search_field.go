package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func SearchField(query *ui.Signal[string], placeholder, key string) *ui.TextInputElement {
	return searchField(query, placeholder, key, theme.ControlLG, theme.RadiusLG, theme.TextMD)
}

func SmallSearchField(query *ui.Signal[string], placeholder, key string) *ui.TextInputElement {
	return searchField(query, placeholder, key, theme.ControlMD, theme.RadiusMD, theme.TextSM)
}

func searchField(query *ui.Signal[string], placeholder, key string, height, radius, text float32) *ui.TextInputElement {
	field := ui.SearchField(query).Placeholder(placeholder)
	field.Key(key).Label(placeholder).Style(s.MinHeight(height), s.Padding(theme.Space1, theme.Space7), s.Radius(radius), theme.Field(), theme.Text(text))
	return field
}
