package kit

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TextInput(value *ui.Signal[string]) *ui.TextInputElement {
	field := ui.TextInput(value)
	field.Style(theme.Field())
	return field
}

func TextArea(value *ui.Signal[string]) *ui.TextAreaElement {
	field := ui.TextArea(value)
	field.Style(theme.Field())
	return field
}

func Select[V ui.ListValue[string]](selected *ui.Signal[string], options V) ui.Element {
	return ui.Select(selected, options).Style(theme.Field())
}
