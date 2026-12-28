package header

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	cwdFoldWidth    = 320
	parentFoldWidth = 240
	dirFoldWidth    = 160
	FoldWidth       = 720
	titleFlash      = 3 * time.Second
)

type State struct {
	Title     *ui.Signal[string]
	Flash     *ui.Signal[bool]
	Cwd       *ui.Signal[string]
	CwdPath   *ui.Signal[string]
	NoProject *ui.Signal[bool]
	Parent    *ui.Signal[Parent]
	Access    *ui.Signal[Access]

	name    string
	session string
	timer   *time.Timer
}

type Parent struct {
	ID    string
	Title string
	Back  string
}

type Actions struct {
	LeftPad     func(ui.TitleBar) float32
	HasSession  func() bool
	IconsRev    func()
	Metrics     *ui.Signal[string]
	ShowMetrics *ui.Signal[bool]
	Window      *kit.WindowActions
	ViewSwitch  func()
}

func NewState() *State {
	return &State{
		Title:     ui.NewSignal(locales.NewSession()),
		Flash:     ui.NewSignal(false),
		Cwd:       ui.NewSignal(""),
		CwdPath:   ui.NewSignal(""),
		NoProject: ui.NewSignal(false),
		Parent:    ui.NewSignal(Parent{}),
		Access:    ui.NewSignal(Access{}),
	}
}

func (st *State) SyncTitle(hub *session.Hub, title string, runUI func(func())) {
	name := ""
	if s, ok := hub.SessionByID(hub.ActiveSessionID); ok {
		name = strings.TrimSpace(s.SessionName)
	}
	sameSession := hub.ActiveSessionID != "" && st.session == hub.ActiveSessionID
	if sameSession && st.name != name && st.Title.Peek() != title {
		st.flash(runUI)
	}
	st.session = hub.ActiveSessionID
	st.name = name
	st.Title.Set(title)
}

func (st *State) flash(runUI func(func())) {
	st.StopFlash()
	st.Flash.Set(true)
	st.timer = time.AfterFunc(titleFlash, func() {
		runUI(func() { st.Flash.Set(false) })
	})
}

func (st *State) StopFlash() {
	if st.timer != nil {
		st.timer.Stop()
	}
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	c := ui.Current()
	bar := c.TitleBar()

	row := ui.Row()
	rowW := row.Size()
	folded := func() bool { return rowW.Get().Width < FoldWidth }
	row.Style(
		style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
		style.Padding(func() style.Edges {
			b := bar.Get()
			return style.Pad(0, b.Right+theme.Space2, 0, act.LeftPad(b))
		}),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(0, 0, 1, 0),
	).DragWindow().Children(func() {
		crumb := ui.Row().Style(style.Gap(theme.Space2), style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Overflow(style.Clip))
		crumbW := crumb.Size()
		cwdFolded := func() bool { return crumbW.Get().Width < cwdFoldWidth }
		parentFolded := func() bool { return crumbW.Get().Width < parentFoldWidth }
		dirShown := func() bool { return st.Parent.Get().ID == "" || crumbW.Get().Width >= dirFoldWidth }
		crumb.Children(func() {
			ui.Show(func() bool { return act.HasSession() && st.Cwd.Get() != "" && dirShown() }, func() {
				dir := ui.ButtonBase().Key("header-dir").Label(func() string { return st.Cwd.Get() }).
					Group().
					Style(
						style.Gap(theme.Space2),
						style.Padding(0),
						style.Background(style.Transparent),
						style.BorderWidth(0),
						style.Align(style.Center),
						style.NoShrink(true),
						style.Cursor(style.CursorPointer),
					).
					Tooltip(func() string {
						if cwdFolded() {
							return st.Cwd.Get()
						}
						return ""
					}).
					OnClick(func() {
						if st.NoProject.Peek() {
							hub.OpenProjectDraft("")
						} else if cwd := st.CwdPath.Peek(); cwd != "" {
							hub.OpenDraftSession(cwd)
						}
					})
				dir.Children(func() {
					ui.Dynamic(func() {
						act.IconsRev()
						cwd := st.CwdPath.Get()
						if st.NoProject.Get() {
							cwd = ""
						}
						theme.ProjectIcon(projectIconSpec(hub, cwd), false, theme.InlineIconSize(ts.UISize.Get()))
					})
					ui.Show(func() bool { return !cwdFolded() }, func() {
						kit.CutTip(ui.Text(st.Cwd).Style(
							style.FontSize(ts.UISize),
							style.FontWeight(theme.WeightMedium),
							style.TextColor(style.Palette.TextMuted),
							style.GroupHover(style.TextColor(style.Palette.Text)),
							style.MaxLines(1),
							style.MaxWidth(180),
							style.NoShrink(true),
						))
					})
				})
				crumbSlash(ts)
			})
			ui.DynamicOn(st.Parent.Get, func(parent Parent) {
				if parent.ID != "" {
					viewParent(ts, hub, parent, parentFolded)
				}
			})
			kit.CutTip(ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX))).Children(func() {
				kit.RollText(st.Title, st.Flash,
					style.FontSize(ts.UISize),
					style.FontWeight(theme.WeightSemibold),
					style.SingleLine(true),
					style.MinWidth(0),
				)
			})
		})

		ui.DynamicOn(st.Access.Get, func(access Access) {
			if access.Readonly {
				viewAccess(hub, access, folded)
			}
		})

		ui.Show(func() bool { return act.ShowMetrics.Get() && act.Metrics.Get() != "" && !folded() }, func() {
			ui.Text(act.Metrics).Style(theme.Text(theme.TextXS), style.TextColor(style.Palette.TextMuted), style.MaxLines(1), style.NoShrink(true), style.FontFeatures("tnum"))
		})

		kit.WindowControlsWith(act.Window, act.ViewSwitch)
	})
}

func crumbSlash(ts *theme.ThemeState) {
	ui.Text("/").Style(
		style.FontSize(ts.UISize),
		style.TextColor(theme.TextDim),
		style.NoShrink(true),
	)
}

func viewParent(ts *theme.ThemeState, hub *session.Hub, parent Parent, folded func() bool) {
	btn := ui.ButtonBase().Key("header-parent").Label(parent.Back).Tooltip(parent.Back).
		Style(
			style.Height(theme.ControlSM),
			style.Padding(0, theme.Space1),
			style.Gap(theme.Space1),
			style.Radius(theme.RadiusSM),
			style.Align(style.Center),
			style.NoShrink(true),
			style.Cursor(style.CursorPointer),
			style.TextColor(style.Palette.TextMuted),
			style.Hover(style.Background(theme.HoverBg), style.TextColor(style.Palette.Text)),
		).
		OnClick(func() { hub.SelectSession(parent.ID) })
	btn.Children(func() {
		theme.StaticIconFor(btn, "arrow-left", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.InlineIcon(ts.UISize.Get))
		ui.Show(func() bool { return !folded() }, func() {
			ui.Text(parent.Title).Style(
				style.FontSize(ts.UISize),
				style.FontWeight(theme.WeightMedium),
				style.MaxWidth(180),
				style.SingleLine(true),
			)
		})
	})
	crumbSlash(ts)
}

func projectIconSpec(hub *session.Hub, cwd string) theme.ProjectIconSpec {
	if hub == nil {
		return theme.ProjectIconSpec{}
	}
	ic, _ := session.ProjectIconFor(hub.Prefs, cwd)
	return theme.ProjectIconSpec(ic)
}
