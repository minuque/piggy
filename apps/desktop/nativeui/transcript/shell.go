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
				style.Gap(6),
			).Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Padding(0, 2)).Children(func() {
					switch {
					case running:
						taskIndicator("running")
					case failed:
						taskIndicator("failed")
					default:
						taskIndicator("completed")
					}
					kit.RollText(shellStatusLabel(it), running, style.FontSize(12), style.FontWeight(500), style.NoShrink(true)).
						Style(style.NoShrink(true), style.When(failed, style.TextColor(theme.DangerSolid)), style.When(!failed, style.TextColor(style.Palette.TextMuted)))
					if it.ExcludeFromContext {
						ui.Row().Style(style.Gap(4), style.Align(style.Center), style.Padding(1, 6), style.Radius(4), style.Background(theme.HoverBg)).Children(func() {
							theme.StaticIcon("eye-off", 12, style.Palette.TextMuted)
							ui.Text(locales.ShellExcluded()).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
						})
					}
				})
				viewToolCard(ts, st, hub, "shell:"+row.ID, shellToolEntry(it))
			})
		})
	})
}
