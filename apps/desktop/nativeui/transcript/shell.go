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

func shellFailureLabel(it *gateway.TranscriptItem) string {
	switch {
	case it.Cancelled:
		return locales.ShellCancelled()
	case it.ExitCode != nil && *it.ExitCode != 0:
		return locales.ShellExitCode(fmt.Sprint(*it.ExitCode))
	default:
		return ""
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
	live := ui.NewMemoFunc(func() *session.ToolCallEntry {
		it := slot.Row.Get().Item
		if it == nil {
			return nil
		}
		return shellToolEntry(it)
	}, sameToolEntry)
	shape := ui.NewMemoFunc(func() *gateway.TranscriptItem { return slot.Row.Get().Item }, func(a, b *gateway.TranscriptItem) bool { return !shellShapeChanged(a, b) })
	ui.DynamicOn(shape.Get, func(it *gateway.TranscriptItem) {
		if it == nil {
			return
		}
		running := it.Status == "running"
		failure := shellFailureLabel(it)
		key := "shell:" + slot.ID
		entry := shellToolEntry(it)
		chatLane().Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Radius(theme.RadiusSM),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
				style.Overflow(style.Clip),
			).Children(func() {
				ui.Row().Style(
					style.Width(style.Fill),
					style.Padding(theme.Space2, theme.Space3),
					style.Gap(theme.Space2),
					style.Align(style.Start),
					style.Background(theme.CodeSurfaceBg),
				).Children(func() {
					ui.Box().Group().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
						viewCodeText(ts, shellCommandSpans(clip(it.Command, 4000)))
						if it.Command != "" {
							hoverCopyButton("copyin:"+key, it.Command, style.Position(style.Absolute), style.Top(0), style.Right(0))
						}
					})
					ui.Row().Style(
						style.Height(func() float32 { return ts.CodeSize.Get() * toolCodeLineHeight }),
						style.Align(style.Center),
						style.Gap(theme.Space1),
						style.NoShrink(true),
					).Children(func() {
						if it.ExcludeFromContext {
							excluded := locales.ShellExcluded()
							if failure != "" {
								excluded += " · "
							}
							ui.Text(excluded).Style(
								style.Font(ts.BodyFont),
								style.FontSize(ts.ProcessSize),
								style.TextColor(style.Palette.TextMuted),
								style.SingleLine(true),
								style.NoShrink(true),
							)
						}
						if running {
							kit.Spinner(theme.IconMD, theme.Cyan).Label(locales.ShellRunning()).Style(theme.InlineIcon(ts.ProcessSize))
							return
						}
						if failure == "" {
							theme.StaticIcon("check", theme.IconMD, style.Palette.Success).Label(locales.ShellDone()).Style(theme.InlineIcon(ts.ProcessSize))
							return
						}
						ui.Text(failure).Style(
							style.Font(ts.BodyFont),
							style.FontSize(ts.ProcessSize),
							style.TextColor(style.Palette.Danger),
							style.SingleLine(true),
							style.NoShrink(true),
						)
					})
				})
				if hasToolOutput(entry) {
					ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
					viewToolOutputBody(ts, st, hub, key, entry, live.Get)
				} else if running {
					ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
					viewPendingOutput(ts)
				}
			})
		})
	})
}
