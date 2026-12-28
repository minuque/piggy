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
	confirmDialog(open, "triangle-alert", style.Palette.Danger, theme.DangerSubtle, title, messageBody(message), cancelLabel, onCancel, actions...)
}

func DangerConfirm[T, M ui.StringValue](open *ui.Signal[bool], title T, message M, cancelLabel string, onCancel func(), dangerLabel string, onDanger func()) {
	confirmDialog(open, "triangle-alert", style.Palette.Danger, theme.DangerSubtle, title, messageBody(message), cancelLabel, onCancel, ConfirmAction{ButtonDanger, dangerLabel, onDanger})
}

func DangerConfirmWith[T ui.StringValue](open *ui.Signal[bool], title T, body func(), cancelLabel string, onCancel func(), dangerLabel string, onDanger func()) {
	confirmDialog(open, "triangle-alert", style.Palette.Danger, theme.DangerSubtle, title, body, cancelLabel, onCancel, ConfirmAction{ButtonDanger, dangerLabel, onDanger})
}

func Confirm[T, M ui.StringValue](open *ui.Signal[bool], title T, message M, cancelLabel string, confirmLabel string, onConfirm func()) {
	confirmDialog(open, "info", theme.Cyan, theme.CyanSubtle, title, messageBody(message), cancelLabel, nil, ConfirmAction{ButtonPrimary, confirmLabel, onConfirm})
}

func ConfirmWith[T ui.StringValue](open *ui.Signal[bool], title T, body func(), cancelLabel string, confirmLabel string, onConfirm func()) {
	confirmDialog(open, "info", theme.Cyan, theme.CyanSubtle, title, body, cancelLabel, nil, ConfirmAction{ButtonPrimary, confirmLabel, onConfirm})
}

func messageBody[M ui.StringValue](message M) func() {
	return func() {
		if m, ok := any(message).(string); !ok || m != "" {
			msg := ui.Text(message).Style(
				style.Width(style.Fill),
				style.MinWidth(0),
				style.BreakAll(true),
				theme.Text(theme.TextMD),
				style.LineHeight(theme.LineCompact),
				style.TextColor(style.Palette.TextMuted),
			)
			if !ok {
				msg.Hidden(func() bool { return stringValueOf(message) == "" })
			}
		}
	}
}

func confirmDialog[T ui.StringValue](open *ui.Signal[bool], icon string, iconColor, iconBg style.Color, title T, body func(), cancelLabel string, onCancel func(), actions ...ConfirmAction) {
	c := ui.Current()
	size := c.Size()
	Dialog(open, func(panel ui.Element) {
		panel.Role(ui.RoleAlertDialog).Label(title).Style(DialogPanelMotion(), style.Dynamic(func() style.Attr {
			room := max(size.Get().Width-48, 0)
			return style.Of(
				style.MinWidth(min(340, room)),
				style.MaxWidth(min(440, room)),
				style.Padding(0),
				style.Gap(0),
				style.Overflow(style.Clip),
				theme.DialogSurface(),
			)
		}))
		ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(theme.Space5),
			style.Gap(theme.Space3),
			style.Align(style.Start),
		).Children(func() {
			ui.Box().Style(
				style.Width(theme.ControlLG),
				style.Height(theme.ControlLG),
				style.NoShrink(true),
				style.Radius(theme.RadiusMD),
				style.Background(iconBg),
				style.Justify(style.Center),
				style.Align(style.Center),
			).Children(func() {
				theme.StaticIcon(icon, theme.IconLG, iconColor)
			})
			ui.Column().Style(
				style.Grow(1),
				style.MinWidth(0),
				style.Gap(theme.Space2),
				style.Padding(theme.SpaceHalf, 0, 0, 0),
			).Children(func() {
				ui.Text(title).Style(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.BreakAll(true),
					style.FontWeight(theme.WeightSemibold),
					theme.Text(theme.TextLG),
					style.LineHeight(theme.LineCompact),
					style.TextColor(style.Palette.Text),
				)
				body()
			})
		})
		ui.Row().Style(
			style.Gap(theme.Space2),
			style.Wrap(true),
			style.Justify(style.End),
			style.Width(style.Fill),
			style.Padding(theme.Space3, theme.Space5),
			style.Background(theme.SubtleBg),
			style.BorderWidth(1, 0, 0, 0),
			style.BorderColor(theme.BorderSubtle),
		).Children(func() {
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
