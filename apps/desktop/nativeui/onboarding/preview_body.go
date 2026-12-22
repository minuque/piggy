package onboarding

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func previewMain(st *State, act Actions) {
	pv := st.pv
	ui.Column().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(s.Fill),
		s.Radius(theme.RadiusLG),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Dynamic(func() {
			isRuntime := st.currentStepID() == stepRuntime
			d := pv.activeSession()
			title := d.title()
			if isRuntime {
				title = locales.OnboardingPreviewRuntimeTitle()
			}
			tab := pv.tab.Get()
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(theme.ControlLG),
				s.Padding(0, theme.Space3),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.BorderColor(theme.BorderSubtle),
				s.BorderWidth(0, 0, 1, 0),
			).Children(func() {
				if !pv.sidebarOpen.Get() {
					miniIconButton("pv-open-sb", "layers", locales.SidebarExpand(), false, func() { pv.sidebarOpen.Set(true) })
				}
				ui.Box().Style(s.Padding(theme.SpaceHalf, theme.Space2), s.Radius(theme.RadiusXS), s.Background(s.Palette.SurfaceHover), s.NoShrink(true)).Children(func() {
					ui.Text(st.previewProject()).Style(theme.Text(theme.TextXS), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
				})
				ui.Text(title).Style(theme.Text(theme.TextSM), s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
				if isRuntime {
					runtimeBadge(st.Status.Get())
					return
				}
				ui.Row().Style(s.Gap(theme.SpaceHalf), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					miniIconButton("pv-tab-chat", "message-square", locales.WorkspaceChat(), tab == "chat", func() { pv.tab.Set("chat") })
					miniIconButton("pv-tab-git", "git-branch", locales.WorkspaceGit(), tab == "git", func() { pv.tab.Set("git") })
					miniIconButton("pv-tab-term", "terminal", locales.TerminalToggle(), tab == "terminal", func() { pv.tab.Set("terminal") })
				})
			})
			if isRuntime {
				runtimeBody(st, act)
				return
			}
			switch tab {
			case "git":
				gitBody(act, d)
			case "terminal":
				terminalBody(act)
			default:
				transcriptBody(st, act, d)
				previewComposer(st, act)
			}
		})
	})
}

func runtimeBadge(rt RuntimeStatus) {
	label := locales.OnboardingPreviewPending()
	bg := s.Palette.SurfaceHover
	fg := s.Palette.TextMuted
	if rt.OK {
		label, bg, fg = locales.OnboardingReady(), theme.SuccessSubtle, s.Palette.Success
	} else if rt.Installing {
		label, bg, fg = fmt.Sprintf("%d%%", rt.Progress), theme.CyanSubtle, theme.Cyan
	}
	ui.Box().Style(s.Padding(theme.SpaceHalf, theme.Space2), s.Radius(theme.RadiusFull), s.Background(bg), s.NoShrink(true)).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextXS), s.FontWeight(600), s.TextColor(fg))
	})
}

func codePanel(children func()) {
	ui.Column().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.Padding(theme.Space2),
		s.Gap(theme.Space1),
		s.Radius(theme.RadiusMD),
		s.Background(theme.CodeSurfaceBg),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Overflow(s.Clip),
	).Children(children)
}

func monoLine(act Actions, text string, size float32, col s.Color) ui.Element {
	return ui.Text(text).Style(s.Font(monoFont(act)), s.FontSize(size), s.TextColor(col))
}

func runtimeBody(st *State, act Actions) {
	rt := st.Status.Get()
	dot := s.Palette.Danger
	banner := locales.OnboardingPreviewWaitingInstall()
	if rt.OK {
		dot = s.Palette.Success
		banner = locales.OnboardingPreviewVerified()
	} else if rt.Installing {
		dot = theme.Cyan
		banner = locales.OnboardingInstalling(rt.ActiveTarget, rt.Progress)
	}
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Padding(theme.Space3), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			if rt.Installing {
				ringSpinner(13, theme.Cyan)
			} else {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(theme.RadiusXS), s.Background(dot))
			}
			ui.Text(banner).Style(theme.Text(theme.TextSM), s.FontWeight(500))
		})
		ui.ScrollView().Key("ob-runtime-log").Style(
			s.Grow(1),
			s.Width(s.Fill),
			s.Radius(theme.RadiusMD),
			s.Background(theme.CodeSurfaceBg),
			s.BorderWidth(1),
			s.BorderColor(theme.BorderSubtle),
		).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2), s.Gap(theme.Space1)).Children(func() {
				if len(rt.Logs) == 0 {
					monoLine(act, locales.OnboardingPreviewWaitingLog(), 10.5, s.Palette.TextMuted.Alpha(0.65))
					return
				}
				start := max(0, len(rt.Logs)-120)
				for i, l := range rt.Logs[start:] {
					col := s.Palette.TextMuted
					switch l.Level {
					case "ok":
						col = s.Palette.Success
					case "cmd":
						col = theme.Cyan
					case "error":
						col = s.Palette.Danger
					}
					monoLine(act, l.Text, 10.5, col).Key(fmt.Sprintf("rtlog:%d", start+i)).Selectable()
				}
			})
		})
	})
}

func diffLines(act Actions, d demoSession, size float32, single bool) {
	for _, line := range []struct {
		text   string
		bg, fg s.Color
	}{{d.delLine, theme.DangerSubtle, s.Palette.Danger}, {d.addLine, theme.SuccessSubtle, s.Palette.Success}} {
		item := line
		ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space2), s.Background(item.bg)).Children(func() {
			ui.Text(item.text).Style(s.Font(monoFont(act)), s.FontSize(size), s.TextColor(item.fg), s.SingleLine(single))
		})
	}
}

func gitBody(act Actions, d demoSession) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Padding(theme.Space3), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("git-branch", 12, theme.Cyan)
			ui.Text(locales.OnboardingPreviewGitSummary()).Style(theme.Text(theme.TextSM), s.FontWeight(500))
			ui.Spacer()
			ui.Text(d.adds).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Success), s.FontWeight(600))
			ui.Text(d.dels).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Danger), s.FontWeight(600))
		})
		ui.Column().Style(
			s.Width(s.Fill),
			s.Radius(theme.RadiusMD),
			s.Background(theme.CodeSurfaceBg),
			s.BorderWidth(1),
			s.BorderColor(theme.BorderSubtle),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space3), s.BorderColor(theme.BorderSubtle), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Text(d.tool()).Style(s.Font(monoFont(act)), theme.Text(theme.TextXS), s.FontWeight(500))
			})
			diffLines(act, d, 10, false)
		})
	})
}

func terminalBody(act Actions) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Padding(theme.Space3)).Children(func() {
		codePanel(func() {
			monoLine(act, "$ pnpm check:touched", 10.5, theme.Cyan)
			monoLine(act, "✓ oxlint (0.5s)", 10.5, s.Palette.Success)
			monoLine(act, "✓ go test ./nativeui/... (2.4s)", 10.5, s.Palette.Success)
			monoLine(act, "✓ all checks passed", 10.5, s.Palette.TextMuted)
		})
	})
}

func userBubble(key, text string) {
	ui.Row().Key(key).Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
		ui.Box().Style(s.MaxWidth(s.Percent(84)), s.Padding(theme.Space2, theme.Space3), s.Radius(theme.RadiusLG), s.Background(theme.UserBubbleBg)).Children(func() {
			ui.Text(text).Style(theme.Text(theme.TextSM))
		})
	})
}

func transcriptBody(st *State, act Actions, d demoSession) {
	pv := st.pv
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space2)).Children(func() {
			userBubble("pv-prompt", d.prompt())
			expanded := pv.diffExpanded.Get()
			ui.Column().Style(
				s.Width(s.Fill),
				s.Radius(theme.RadiusMD),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
				s.Overflow(s.Clip),
			).Children(func() {
				tool := d.tool()
				ui.ButtonBase().Key("pv-tool-toggle").Label(tool).Style(
					s.Width(s.Fill),
					s.Padding(theme.Space2, theme.Space2),
					s.Gap(theme.Space2),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(func() { pv.diffExpanded.Set(!pv.diffExpanded.Peek()) }).Children(func() {
					chev := "chevron-right"
					if expanded {
						chev = "chevron-down"
					}
					theme.StaticIcon(chev, 12, s.Palette.TextMuted)
					theme.StaticIcon("file-code", 12, theme.Cyan)
					ui.Text(tool).Style(theme.Text(theme.TextXS), s.FontWeight(500), s.TextColor(theme.Cyan), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					ui.Text(d.adds).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Success), s.FontWeight(600))
					ui.Text(d.dels).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Danger), s.FontWeight(600))
				})
				if expanded {
					ui.Column().Style(s.Width(s.Fill), s.Background(theme.CodeSurfaceBg), s.BorderColor(theme.BorderSubtle), s.BorderWidth(1, 0, 0, 0)).Children(func() {
						diffLines(act, d, 9.8, true)
					})
				}
			})
			ui.Text(d.reply()).Style(theme.Text(theme.TextSM), s.LineHeight(1.45))
			for i, msg := range pv.extra.Get() {
				key := fmt.Sprintf("pv-msg:%d", i)
				if msg.user {
					userBubble(key, msg.text)
				} else {
					ui.Text(msg.text).Key(key).Style(theme.Text(theme.TextSM), s.LineHeight(1.45))
				}
			}
		})
	})
}

func contextRing() {
	ui.Box().Tooltip(locales.OnboardingPreviewContext(28)).Style(s.Width(16), s.Height(16), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx := r.X + r.W/2
		cy := r.Y + r.H/2
		rad := min(r.W, r.H)/2 - 2
		p.StrokePath((&ui.Path{}).Circle(cx, cy, rad), 1.6, s.Palette.Border)
		p.StrokePath(arcPath(cx, cy, rad, -math.Pi/2, math.Pi*2*0.28, 12), 1.8, theme.ContextMessages)
	})
}

func previewComposer(st *State, act Actions) {
	c := ui.Current()
	pv := st.pv
	lead := st.defaultModel.Get()
	pillBg := s.Transparent
	pillBorder := s.Transparent
	if st.currentStepID() == stepModels {
		pillBg = theme.SelectedBg
		pillBorder = s.Palette.Accent
	} else if lead.ID == "" {
		pillBg = s.Palette.SurfaceHover
		pillBorder = theme.BorderSubtle
	}
	ui.Row().Style(
		s.Margin(0, theme.Space3, theme.Space2, theme.Space3),
		s.Padding(theme.Space1, theme.Space2, theme.Space1, theme.Space2),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusCard),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Align(s.Center),
	).Children(func() {
		miniIconButton("pv-attach", "plus", locales.ComposerAddAttachment(), false, func() {})
		ui.TextInput(pv.draft).
			Placeholder(locales.OnboardingPreviewPlaceholder()).
			OnSubmit(func() { st.sendPreviewPrompt(c) }).
			Key("pv-composer-input").
			Style(s.Grow(1), s.MinWidth(60), s.Height(theme.ControlSM), s.Padding(0, theme.Space1), theme.Text(theme.TextSM), s.Background(s.Transparent), s.BorderWidth(0))
		contextRing()
		ui.ButtonBase().Key("pv-model-pill").Label(locales.OnboardingSketchSwitchModel()).Tooltip(locales.OnboardingSketchSwitchModel()).Style(
			s.Padding(theme.Space1, theme.Space2),
			s.Gap(theme.Space1),
			s.Radius(theme.RadiusXL),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Background(pillBg),
			s.BorderWidth(1),
			s.BorderColor(pillBorder),
			s.Hover(s.Background(theme.HoverBg)),
			s.NoShrink(true),
		).OnClick(func() {
			cycleDefaultModel(st, act)
			st.bumpSketch()
		}).Children(func() {
			if lead.ID != "" {
				theme.ModelLogo(lead.Provider, lead.ID, 13)
				ui.Text(modelName(st, lead)).Style(theme.Text(theme.TextXS), s.FontWeight(500), s.SingleLine(true))
			} else {
				ui.Text(locales.OnboardingPreviewPickModel()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
			}
			theme.StaticIcon("chevron-down", 12, s.Palette.TextMuted)
		})
		ui.ButtonBase().Key("pv-send").Label(locales.ComposerSend()).Style(
			s.Width(theme.ControlSM),
			s.Height(theme.ControlSM),
			s.Radius(theme.RadiusXL),
			s.Background(s.Palette.Accent),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.NoShrink(true),
		).OnClick(func() { st.sendPreviewPrompt(c) }).Children(func() {
			theme.StaticIcon("arrow-up", 12, s.Palette.AccentText)
		})
	})
}
