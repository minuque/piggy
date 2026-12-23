package sidebar

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type DispatcherEntry struct {
	ID        string
	Running   int
	Attention int
	State     string
}

func dispatcherEntry(hub *session.Hub) DispatcherEntry {
	var e DispatcherEntry
	if hub.Dispatcher != nil {
		e.ID = hub.Dispatcher.ID
		e.State = hub.SessionState(e.ID)
	}
	for i, row := range hub.AttentionRows() {
		if row.Group == session.AttentionRunning {
			e.Running++
			continue
		}
		if i == 0 {
			switch row.Group {
			case session.AttentionWaiting:
				e.State = "waiting"
			case session.AttentionFailed:
				e.State = "error"
			default:
				e.State = "unread"
			}
		}
		e.Attention++
	}
	return e
}

func (e DispatcherEntry) label() string {
	parts := []string{locales.DispatcherTitle()}
	if e.Attention > 0 {
		parts = append(parts, locales.DispatcherAttention(e.Attention))
	}
	if e.Running > 0 {
		parts = append(parts, locales.DispatchRunningCount(e.Running))
	}
	return strings.Join(parts, " · ")
}

func viewDispatcherEntry(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	hovered := ui.NewSignal(false)
	isActive := func() bool {
		id := st.DispatcherSig.Get().ID
		return id != "" && st.ActiveID.Get() == id
	}
	textColor := func() style.Color {
		if isActive() || hovered.Get() {
			return style.Palette.Text
		}
		return style.Palette.TextMuted
	}
	row := ui.ButtonBase().Key("dispatcher-entry").Label(func() string { return st.DispatcherSig.Get().label() }).Style(
		style.Width(style.Fill),
		style.Height(theme.ControlLG),
		style.Padding(0, theme.Space2),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.Radius(theme.RadiusMD),
		style.NoShrink(true),
		style.Cursor(style.CursorPointer),
		theme.SidebarHover(st.glass),
		style.Background(func() style.Color {
			if isActive() {
				return theme.SidebarRaisedBg(st.glass())
			}
			return style.Transparent
		}),
		theme.RaisedLift(isActive),
	).OnHover(hovered.Set).OnClick(func() {
		hub.OpenDispatcher()
		if act.ShowChat != nil {
			act.ShowChat()
		}
	})
	row.Children(func() {
		theme.StaticIconFunc("radio", 14, textColor)
		ui.Text(locales.DispatcherTitle()).Style(
			style.FontSize(func() float32 { return bodyFontSize(ts) }),
			style.FontWeight(500),
			style.TextColor(textColor),
			style.SingleLine(true),
			style.Grow(1),
		)
		ui.DynamicOn(st.DispatcherSig.Get, func(e DispatcherEntry) {
			if e.Running > 0 {
				viewDispatcherCount(ts, "running", e.Running)
			}
			if e.State != "draft" && (e.State != "running" || e.Running == 0) {
				viewDispatcherCount(ts, e.State, e.Attention)
			}
		})
	})
}

func viewDispatcherCount(ts *theme.ThemeState, state string, count int) {
	icon, color := kit.StateIcon(state)
	if icon == "" {
		return
	}
	ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		statusIconView(ts, icon, color)
		if count > 0 {
			ui.Text(strconv.Itoa(count)).Style(
				style.FontSize(func() float32 { return statusFontSize(ts) }),
				style.FontWeight(500),
				style.FontFeatures("tnum"),
				style.TextColor(color),
			)
		}
	})
}
