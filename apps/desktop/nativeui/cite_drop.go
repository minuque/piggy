package nativeui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var dropVeil = theme.SurfaceCard.Alpha(0.55)

func (w *Workbench) dragSession(meta gateway.SessionMetadata, on bool) {
	if !on {
		w.cites.End()
		return
	}
	w.sidebar.RestoreSelectionForDrag(w.hub, meta.ID)
	w.cites.Begin(&kit.CiteDrag{
		Icon:      "message-square",
		Hint:      locales.ComposerDropSession(),
		SessionID: meta.ID,
		Cite: func(dest kit.CiteDest) {
			target, hub := w.composer, w.hub
			if dest.Side {
				target, hub = w.side.composer, w.side.hub
			}
			if meta.ID == hub.ActiveSessionID {
				return
			}
			if cur, ok := w.hub.SessionByID(meta.ID); ok {
				meta = cur
			}
			target.AppendSessionReference(hub, meta.ID, w.hub.SessionTitle(meta))
		},
	})
}

func (w *Workbench) takeDroppedFiles(area ui.Element, st *composer.State, hub *session.Hub) (over func() bool) {
	files := ui.NewSignal(false)
	area.OnFileDragOver(files.Set).OnFileDrop(func(paths []string) {
		if !st.DisabledSig.Peek() && len(paths) > 0 {
			hub.StageFilePaths(paths)
		}
	})
	return func() bool { return files.Get() && !st.DisabledSig.Get() }
}

func (w *Workbench) viewDropTarget(st *composer.State, hub *session.Hub, dest kit.CiteDest, filesOver func() bool) {
	ui.Show(filesOver, func() { viewDropVeil("paperclip", locales.ComposerDropFiles()) })
	ui.DynamicOn(w.cites.Current, func(d *kit.CiteDrag) {
		if d == nil || st.DisabledSig.Peek() || st.Answering() {
			return
		}
		if d.SessionID != "" && d.SessionID == hub.ActiveSessionID {
			return
		}
		over := ui.NewSignal(false)
		ui.Box().Style(
			style.Position(style.Absolute),
			style.Left(0),
			style.Top(0),
			style.Right(0),
			style.Bottom(0),
			style.ZIndex(10),
		).OnDragOver(func(_ any, in bool) { over.Set(in) }).
			OnDrop(func(_ any, _ ui.Point) { d.Cite(dest) }).
			Children(func() {
				ui.Show(over, func() { viewDropVeil(d.Icon, d.Hint) })
			})
	})
}

func viewDropVeil(icon, label string) {
	veil := ui.Box().Key("cite-drop").Role(ui.RoleStatus).Label(label).IgnoreInput(true).Style(
		style.Position(style.Absolute),
		style.Left(theme.Space2),
		style.Top(theme.Space2),
		style.Right(theme.Space2),
		style.Bottom(theme.Space2),
		style.ZIndex(10),
		style.BorderWidth(1),
		style.BorderStyle(style.Dashed),
		style.BorderColor(style.Palette.Accent),
	)
	kit.DropHint(veil, kit.DropHintSpec{
		Icon:     icon,
		Label:    label,
		TextSize: theme.TextMD,
		Radius:   theme.RadiusXL,
		Veil:     func() style.Color { return dropVeil },
		IconCol:  func() style.Color { return theme.AccentInk },
		TextCol:  func() style.Color { return style.Palette.Text },
	})
}
