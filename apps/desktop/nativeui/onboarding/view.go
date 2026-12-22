package onboarding

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Actions struct {
	Port          RuntimeSetupPort
	Hub           *session.Hub
	ThemeState    *theme.ThemeState
	RunUI         func(func())
	UpdateStatus  func(RuntimeStatus)
	Window        *kit.WindowActions
	OnThemePref   func()
	OnSidebarPref func()
	PickDirectory func() (string, error)
	OpenProject   func(cwd, sessionID string)
	OpenExternal  func(string)
	CopyText      func(string)
}

func (a Actions) runUI(fn func()) {
	if a.RunUI != nil {
		a.RunUI(fn)
		return
	}
	fn()
}

func View(st *State, act Actions) {
	win := act.Window
	if win != nil && win.AlwaysOnTop != nil {
		cp := *win
		cp.AlwaysOnTop = nil
		cp.SetAlwaysOnTop = nil
		win = &cp
	}
	ui.OnCleanup(func() { cancelLogin(st, act) })
	watchProviders(st, act)

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		topBar(st, act, win)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MaxWidth(1140),
				s.Margin(s.AutoMargin),
				s.Padding(theme.Space9, theme.Space8),
				s.Gap(theme.Space8),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				ui.Column().Style(s.Width(440), s.MinWidth(380), s.Gap(theme.Space4), s.NoShrink(true)).Children(func() {
					ui.Dynamic(func() {
						switch st.currentStepID() {
						case stepWelcome:
							welcomeStep(st)
						case stepRuntime:
							runtimeStep(st, act)
						case stepModels:
							modelsStep(st, act)
						case stepAppearance:
							appearanceStep(st, act)
						default:
							projectStep(st, act)
						}
					})
				})
				previewStage(st, act)
			})
		})
	})
}

func topBar(st *State, act Actions, win *kit.WindowActions) {
	bar := ui.Current().TitleBar()
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(func() s.Length { return s.Px(max(bar.Get().Height, float32(48))) }),
		s.Padding(func() s.Edges { return s.Pad(0, bar.Get().Right+theme.Space4, 0, bar.Get().Left+theme.Space6) }),
		s.Align(s.Center),
		s.BorderColor(theme.BorderSubtle),
		s.BorderWidth(0, 0, 1, 0),
	).DragWindow().Children(func() {
		ui.Row().Style(s.Grow(1), s.Basis(0), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.AppLogo(18)
			ui.Text(func() string { return st.currentStep().script() }).Style(
				s.Font(handFont()),
				s.Italic(true),
				theme.Text(theme.TextLG),
				s.FontWeight(500),
				s.TextColor(s.Palette.Accent),
			)
		})
		progressBar(st)
		ui.Row().Style(s.Grow(1), s.Basis(0), s.Gap(theme.Space2), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			ui.Show(func() bool { return canSkip(st) }, func() {
				ghostButton("ob-skip", locales.BoardSkip(), func() { finish(st, act, "", "") })
			})
			kit.WindowControls(win)
		})
	})
}

func canSkip(st *State) bool {
	if st.currentStepID() == stepProject || st.launching.Get() {
		return false
	}
	if st.existing() {
		return true
	}
	return st.Status.Get().OK
}

func progressBar(st *State) {
	ui.Dynamic(func() {
		steps := st.steps()
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			for i, step := range steps {
				idx := i
				label := step.label()
				ui.Dynamic(func() {
					cur := st.stepIdx.Get()
					reachable := idx <= st.reached.Get() && !st.launching.Get()
					w := float32(18)
					bg := s.Palette.Border
					if idx == cur {
						w = 28
						bg = s.Palette.Accent
					} else if idx < cur {
						bg = s.Palette.Accent.Alpha(0.48)
					}
					pill := ui.ButtonBase().Key(fmt.Sprintf("ob-step:%d", idx)).Label(label).Tooltip(label).Disabled(!reachable).Style(
						s.Padding(theme.Space1, theme.Space1),
						s.Cursor(s.CursorPointer),
						s.Align(s.Center),
						s.Justify(s.Center),
					).OnClick(func() { st.goStep(idx) })
					pill.Children(func() {
						dot := ui.Box().Style(s.Width(w), s.Height(6), s.Radius(theme.RadiusFull), s.Background(bg))
						if idx == cur {
							dot.DrawOver(drawProgressRing)
						}
					})
				})
			}
		})
	})
}

func drawProgressRing(p *ui.Painter, r ui.Rect) {
	ring := (&ui.Path{}).
		MoveTo(r.X-3, r.Y-2).
		CubeTo(r.X+r.W*0.3, r.Y-4.2, r.X+r.W*0.72, r.Y-3.8, r.X+r.W+3.5, r.Y-1.5).
		CubeTo(r.X+r.W+5.5, r.Y+r.H*0.5, r.X+r.W+4.5, r.Y+r.H+2.5, r.X+r.W+2, r.Y+r.H+3.2).
		CubeTo(r.X+r.W*0.65, r.Y+r.H+4.2, r.X+r.W*0.25, r.Y+r.H+3.6, r.X-3.2, r.Y+r.H+2).
		CubeTo(r.X-5.2, r.Y+r.H*0.5, r.X-4.6, r.Y-0.5, r.X-3, r.Y-2).
		Cap(ui.RoundCap).Join(ui.RoundJoin)
	p.StrokePath(ring, 1.35, inkColor(p).Alpha(0.55))
}

func stepFooter(st *State, right func()) {
	ui.Row().Style(s.Width(s.Fill), s.Margin(theme.Space2, 0, 0, 0), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		if st.stepIdx.Get() > 0 && !st.launching.Get() {
			ghostIconButton("ob-back", "arrow-left", locales.OnboardingBack(), func() { st.goStep(st.stepIdx.Peek() - 1) })
		}
		ui.Spacer()
		if right != nil {
			right()
		}
	})
}

func ghostButton(key, label string, onClick func()) ui.Element {
	return ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(theme.ControlLG),
		s.Padding(0, theme.Space3),
		s.Radius(theme.RadiusMD),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(s.Transparent),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
	})
}

func ghostIconButton(key, icon, label string, onClick func()) ui.Element {
	return ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(theme.ControlLG),
		s.Padding(0, theme.Space3, 0, theme.Space2),
		s.Gap(theme.Space1),
		s.Radius(theme.RadiusMD),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(s.Transparent),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick).Children(func() {
		theme.StaticIcon(icon, 14, s.Palette.TextMuted)
		ui.Text(label).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
	})
}

func choiceCard(key, label string, selected bool, onClick func()) {
	bg := theme.SurfaceCard
	border := s.Palette.Border
	if selected {
		bg = theme.SelectedBg
		border = s.Palette.Accent
	}
	ui.ButtonBase().Key(key).Label(label).Style(
		s.Grow(1),
		s.Height(46),
		s.Radius(theme.RadiusLG),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextMD), s.FontWeight(500))
	})
}

func errorText(text string) {
	ui.Text(text).Selectable().Style(theme.Text(theme.TextMD), s.TextColor(theme.DangerSolid))
}
