package transcript

import (
	"encoding/json"
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func shellStatusLabel(it *gateway.TranscriptItem) string {
	switch {
	case it.Status == "running":
		return locales.ShellRunning()
	case it.Cancelled:
		return locales.ShellCancelled()
	case it.ExitCode != nil && *it.ExitCode != 0:
		return locales.ShellExitCode(fmt.Sprint(*it.ExitCode))
	default:
		return locales.ShellDone()
	}
}

func shellToolEntry(it *gateway.TranscriptItem) *session.ToolCallEntry {
	input, _ := json.Marshal(map[string]string{"command": it.Command})
	return &session.ToolCallEntry{
		CallID:   it.ID,
		ToolName: "bash",
		Variant:  "command",
		Input:    input,
		Output:   it.Output,
		Running:  it.Status == "running",
	}
}

func viewShellRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		it := row.Item
		if it == nil {
			return
		}
		running := it.Status == "running"
		failed := it.Cancelled || (it.ExitCode != nil && *it.ExitCode != 0)
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(theme.Space2),
			).Children(func() {
				ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.Padding(0, theme.SpaceHalf)).Children(func() {
					switch {
					case running:
						taskIndicator("running")
					case failed:
						taskIndicator("failed")
					default:
						taskIndicator("completed")
					}
					kit.RollText(shellStatusLabel(it), running, theme.Text(theme.TextSM), style.FontWeight(500), style.NoShrink(true)).
						Style(style.NoShrink(true), style.When(failed, style.TextColor(style.Palette.Danger)), style.When(!failed, style.TextColor(style.Palette.TextMuted)))
					if it.ExcludeFromContext {
						ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.Padding(theme.SpaceHalf, theme.Space2), style.Radius(theme.RadiusXS), style.Background(theme.HoverBg)).Children(func() {
							theme.StaticIcon("eye-off", 12, style.Palette.TextMuted)
							ui.Text(locales.ShellExcluded()).Style(theme.Text(theme.TextXS), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
						})
					}
				})
				viewToolCard(ts, st, hub, "shell:"+row.ID, shellToolEntry(it))
			})
		})
	})
}
