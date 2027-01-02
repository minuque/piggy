package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var codemodeCallStates = map[string]string{"running": "running", "ok": "completed", "error": "failed"}

func viewCodemodeCalls(ts *theme.ThemeState, calls []session.CodemodeCall) {
	kit.ScrollFadeY(200, style.Palette.Background, func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.Space1, theme.Space3)).Children(func() {
			for _, call := range calls {
				viewCodemodeCall(ts, call)
			}
		})
	})
}

func viewCodemodeCall(ts *theme.ThemeState, call session.CodemodeCall) {
	detail, detailColor := call.Args, style.Palette.TextMuted
	if call.Error != "" {
		detail, detailColor = session.FirstLine(call.Error), style.Palette.Danger
	}
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space2), style.Padding(theme.Space1, 0)).Children(func() {
		ui.Text(call.Name).Style(
			style.Font(ts.BodyFont),
			style.FontSize(ts.ProcessSize),
			style.FontWeight(theme.WeightMedium),
			style.SingleLine(true),
			style.NoShrink(true),
		)
		kit.CutTip(ui.Text(detail).Style(
			style.Font(ts.BodyFont),
			style.FontSize(ts.ProcessSize),
			style.TextColor(detailColor),
			style.SingleLine(true),
			style.Grow(1),
			style.MinWidth(0),
		))
		viewStepDuration(ts, func() string { return formatStepDuration(int64(call.DurationMs)) })
		taskIndicator(codemodeCallStates[call.Status])
	})
}
