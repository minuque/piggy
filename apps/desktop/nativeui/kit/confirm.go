package kit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type ConfirmAction struct {
	Variant ButtonVariant
	Label   string
	Run     func()
}

func DangerChoice[T, M ui.StringValue](open *ui.Signal[bool], title T, message M, cancelLabel string, onCancel func(), actions ...ConfirmAction) {
	confirmDialog(open, "triangle-alert", style.Palette.Danger, title, messageBody(message), cancelLabel, onCancel, actions...)
}

func DangerConfirm[T, M ui.StringValue](open *ui.Signal[bool], title T, message M, cancelLabel string, onCancel func(), dangerLabel string, onDanger func()) {
	confirmDialog(open, "triangle-alert", style.Palette.Danger, title, messageBody(message), cancelLabel, onCancel, ConfirmAction{ButtonDanger, dangerLabel, onDanger})
}

func Confirm[T, M ui.StringValue](open *ui.Signal[bool], title T, message M, cancelLabel string, confirmLabel string, onConfirm func()) {
	confirmDialog(open, "info", theme.Cyan, title, messageBody(message), cancelLabel, nil, ConfirmAction{ButtonPrimary, confirmLabel, onConfirm})
}

func ConfirmWith[T ui.StringValue](open *ui.Signal[bool], title T, body func(), cancelLabel string, confirmLabel string, onConfirm func()) {
	confirmDialog(open, "info", theme.Cyan, title, body, cancelLabel, nil, ConfirmAction{ButtonPrimary, confirmLabel, onConfirm})
}

func messageBody[M ui.StringValue](message M) func() {
	return func() {
		if m, ok := any(message).(string); !ok || m != "" {
			msg := ui.Text(message).Style(style.TextColor(style.Palette.TextMuted))
			if !ok {
				msg.Hidden(func() bool { return stringValueOf(message) == "" })
			}
		}
	}
}

func confirmDialog[T ui.StringValue](open *ui.Signal[bool], icon string, iconColor style.Color, title T, body func(), cancelLabel string, onCancel func(), actions ...ConfirmAction) {
	c := ui.Current()
	size := c.Size()
	ui.Dialog(open, func(panel ui.Element) {
		panel.Role(ui.RoleAlertDialog).Label(title).Style(style.Dynamic(func() style.Attr {
			room := max(size.Get().Width-48, 0)
			return style.Of(style.MinWidth(min(280, room)), style.MaxWidth(min(420, room)))
		}))
		ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
			theme.StaticIcon(icon, theme.IconMD, iconColor).Style(theme.TextIcon(theme.TextXL))
			ui.Text(title).Style(style.FontWeight(theme.WeightSemibold), theme.Text(theme.TextXL))
		})
		body()
		ui.Row().Style(style.Gap(theme.Space2), style.Wrap(true), style.Justify(style.End), style.Padding(theme.Space2, 0, 0, 0)).Children(func() {
			Button(ButtonSecondary, cancelLabel).AutoFocus().Style(style.MaxWidth(style.Fill)).OnClick(func() {
				open.Set(false)
				if onCancel != nil {
					onCancel()
				}
			})
			for _, action := range actions {
				Button(action.Variant, action.Label).Style(style.MaxWidth(style.Fill)).OnClick(func() {
					open.Set(false)
					if action.Run != nil {
						action.Run()
					}
				})
			}
		})
	})
}

func stringValueOf[T ui.StringValue](v T) string {
	switch x := any(v).(type) {
	case string:
		return x
	case func() string:
		return x()
	case *ui.Signal[string]:
		return x.Get()
	case *ui.Memo[string]:
		return x.Get()
	case *ui.Async[string]:
		return x.Get()
	}
	return ""
}
