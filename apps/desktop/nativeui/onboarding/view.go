package onboarding

import (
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

const (
	sceneNarrow = 860
	stageMargin = theme.Space8 * 2
	stageAnchor = 480
)

var (
	sceneTx = &ui.Transition{Animation: ui.Animation{Duration: theme.MotionSlow, Ease: ui.EaseOut}}
	sheetTx = &ui.Transition{Animation: ui.Animation{Duration: theme.MotionBase, Ease: ui.EaseOut}, Height: true}
)

func View(st *State, act Actions) {
	win := act.Window
	ui.OnCleanup(func() { cancelLogin(st, act) })
	watchProviders(st, act)
	watchInstalled(st, act)

	size := ui.Current().Size()
	narrow := func() bool { return size.Get().Width < sceneNarrow }
	pigW := func() float32 {
		if narrow() {
			return size.Get().Width * 0.42
		}
		return min(540, size.Get().Width*0.46)
	}
	stageW := func() float32 {
		if narrow() {
			return size.Get().Width * 0.52
		}
		return min(480, size.Get().Width*0.46)
	}
	stageRight := func() float32 {
		if narrow() {
			return size.Get().Width * 0.04
		}
		return size.Get().Width * 0.07
	}

	scene := ui.Box().Key("onboarding").Style(
		s.Position(s.Absolute),
		s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
		s.ZIndex(40),
		s.Overflow(s.Clip),
		ui.GradientFill(ui.LinearGradient{Angle: 180, From: theme.BrandSkyTop, To: theme.BrandSkyBottom}),
		ui.Animate(sceneTx),
		s.Exit(s.Opacity(0)),
	)
	scene.OnFileDragOver(func(over bool) {
		st.folderOver.Set(over && st.currentStepID() == stepProject && !st.leaving.Peek())
	})
	scene.OnFileDrop(func(files []string) {
		if st.currentStepID() == stepProject {
			dropFolder(st, act, files)
		}
	})
	scene.Children(func() {
		pig := newPig(st, pigW)
		scene.OnPointerMove(pig.lookAt)
		ui.ScrollView().Style(
			s.Position(s.Absolute),
			s.Top(0), s.Bottom(0),
			s.Right(func() s.Length { return s.Px(stageRight() - stageMargin) }),
			s.Width(func() s.Length { return s.Px(stageW() + 2*stageMargin) }),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(func() s.Edges {
					top := max(theme.Space10*2, (size.Get().Height-stageAnchor)/2)
					return s.Pad(top, stageMargin, theme.Space10, stageMargin)
				}),
			).Children(func() {
				ui.Dynamic(func() {
					if !st.leaving.Get() {
						stage(st, act, st.currentStepID())
					}
				})
			})
		})
		sceneNav(st, act, win)
		providerPalette(st, act)
	})
}

func stage(st *State, act Actions, step string) {
	ui.Column().Key("ob-stage:"+step).Style(s.Width(s.Fill), s.Gap(theme.Space5), kit.ViewSwitchMotion()).Children(func() {
		ui.Text(func() string {
			switch step {
			case stepRuntime:
				return runtimeTitle(st.Status.Get())
			case stepModels:
				return locales.OnboardingModelsTitle()
			}
			return projectTitle(st)
		}).Style(theme.HeroText(), s.FontWeight(theme.WeightSemibold), s.TextColor(theme.White))
		ui.Column().Key("ob-sheet").Style(
			s.Width(s.Fill),
			s.Padding(theme.Space4),
			s.Gap(theme.Space3),
			s.Radius(theme.Radius2XL),
			s.Background(s.Palette.Background),
			s.Shadow(theme.ShadowDialog),
			s.Overflow(s.Clip),
			ui.Animate(sheetTx),
		).Children(func() {
			ui.Dynamic(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
					switch step {
					case stepRuntime:
						runtimeStep(st, act)
					case stepModels:
						modelsStep(st, act)
					default:
						projectStep(st, act)
					}
				})
			})
		})
	})
}

func watchInstalled(st *State, act Actions) {
	c := ui.Current()
	ui.Watch(func() bool {
		rt := st.Status.Get()
		return rt.OK && !rt.Installing
	}, func(ready, _ bool) {
		if !ready || !st.Status.Peek().JustInstalled || st.currentStepID() != stepRuntime {
			return
		}
		c.After(advanceDelay, func() {
			if st.Active.Peek() && st.currentStepID() == stepRuntime {
				continueFromRuntime(st, act)
			}
		})
	})
}

func sceneNav(st *State, act Actions, win *kit.WindowActions) {
	bar := ui.Current().TitleBar()
	window := ui.Current()
	ui.Themed(func() *ui.Theme { return theme.BrandTheme(window.Theme()) }).Style(
		s.Position(s.Absolute),
		s.Left(0), s.Top(0), s.Right(0),
		s.Background(s.Transparent),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(func() s.Length { return s.Px(max(bar.Get().Height, float32(48))) }),
			s.Padding(func() s.Edges { return s.Pad(0, bar.Get().Right+theme.Space4, 0, bar.Get().Left+theme.Space4) }),
			s.Gap(theme.Space2),
			s.Align(s.Center),
		).DragWindow().Children(func() {
			ui.Show(func() bool { return st.stepIdx.Get() > 0 && !st.launching.Get() && !st.leaving.Get() }, func() {
				navButton("ob-back", "arrow-left", locales.OnboardingBack(), func() { st.goStep(st.stepIdx.Peek() - 1) })
			})
			ui.Spacer()
			ui.Show(func() bool { return canSkip(st) }, func() {
				navButton("ob-skip", "", locales.OnboardingSkipForNow(), func() { skipStep(st, act) })
			})
			kit.WindowControls(win)
		})
	})
}

func canSkip(st *State) bool {
	if st.launching.Get() || st.leaving.Get() {
		return false
	}
	return st.currentStepID() != stepRuntime
}

func skipStep(st *State, act Actions) {
	if st.currentStepID() == stepModels {
		cancelLogin(st, act)
		st.goStep(st.stepIdx.Peek() + 1)
		return
	}
	finish(st, act, "", "")
}

func navButton(key, icon, label string, onClick func()) {
	ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(theme.ControlLG),
		s.Padding(0, theme.Space3),
		s.Gap(theme.Space1),
		s.Radius(theme.RadiusMD),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.MediaHover)),
	).OnClick(onClick).Children(func() {
		if icon != "" {
			theme.StaticIcon(icon, theme.IconMD, theme.White).Style(theme.TextIcon(theme.TextLG))
		}
		ui.Text(label).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.TextColor(theme.White))
	})
}

func stepFooter(content func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Justify(s.End)).Children(content)
}

func errorText(text string) {
	ui.Text(text).Selectable().Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.Danger))
}
