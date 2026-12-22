package onboarding

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type demoMessage struct {
	user bool
	text string
}

type demoSession struct {
	id      string
	project string
	ago     func() string
	title   func() string
	prompt  func() string
	tool    func() string
	adds    string
	dels    string
	delLine string
	addLine string
	reply   func() string
}

var demoSessions = []demoSession{
	{
		id:      "s1",
		project: "my-app",
		ago:     locales.OnboardingDemoJustNow,
		title:   locales.OnboardingDemo1Title,
		prompt:  locales.OnboardingDemo1Prompt,
		tool:    func() string { return locales.OnboardingDemoEdited("appearance.go") },
		adds:    "+18",
		dels:    "−2",
		delLine: `- const theme = "dark"`,
		addLine: `+ ui.Segmented(theme, "system", "light", "dark")`,
		reply:   locales.OnboardingDemo1Reply,
	},
	{
		id:      "s2",
		project: "my-app",
		ago:     func() string { return "2h" },
		title:   locales.OnboardingDemo2Title,
		prompt:  locales.OnboardingDemo2Prompt,
		tool:    func() string { return locales.OnboardingDemoEdited("upload_retry.ts") },
		adds:    "+11",
		dels:    "−4",
		delLine: `- await retryUpload(file)`,
		addLine: `+ await closePrevSocket().then(() => retryUpload(file))`,
		reply:   locales.OnboardingDemo2Reply,
	},
	{
		id:      "s3",
		project: "api-server",
		ago:     func() string { return "1d" },
		title:   locales.OnboardingDemo3Title,
		prompt:  locales.OnboardingDemo3Prompt,
		tool:    func() string { return locales.OnboardingDemoEdited("package.json") },
		adds:    "+2",
		dels:    "−2",
		delLine: `- "@earendil-works/pi-coding-agent": "1.8.0"`,
		addLine: `+ "@earendil-works/pi-coding-agent": "1.9.1"`,
		reply:   locales.OnboardingDemo3Reply,
	},
}

type previewState struct {
	sidebarOpen  *ui.Signal[bool]
	activeID     *ui.Signal[string]
	tab          *ui.Signal[string]
	diffExpanded *ui.Signal[bool]
	draft        *ui.Signal[string]
	extra        *ui.Signal[[]demoMessage]
}

func newPreviewState() *previewState {
	return &previewState{
		sidebarOpen:  ui.NewSignal(true),
		activeID:     ui.NewSignal("s1"),
		tab:          ui.NewSignal("chat"),
		diffExpanded: ui.NewSignal(true),
		draft:        ui.NewSignal(""),
		extra:        ui.NewSignalFunc([]demoMessage(nil), nil),
	}
}

func (pv *previewState) activeSession() demoSession {
	id := pv.activeID.Get()
	for _, d := range demoSessions {
		if d.id == id {
			return d
		}
	}
	return demoSessions[0]
}

func (pv *previewState) open(id string) {
	pv.activeID.Set(id)
	pv.tab.Set("chat")
	pv.extra.Set(nil)
}

func (st *State) sendPreviewPrompt(c *ui.Context) {
	pv := st.pv
	text := strings.TrimSpace(pv.draft.Peek())
	if text == "" {
		return
	}
	pv.draft.Set("")
	pv.extra.Set(append(slices.Clone(pv.extra.Peek()), demoMessage{user: true, text: text}))
	c.After(380*time.Millisecond, func() {
		reply := locales.OnboardingDemoReplyFallback()
		if m := st.defaultModel.Peek(); m.ID != "" {
			reply = locales.OnboardingDemoReply(modelName(st, m), text)
		}
		pv.extra.Set(append(slices.Clone(pv.extra.Peek()), demoMessage{text: reply}))
	})
}

func (st *State) previewProject() string {
	if !st.existing() {
		return "piggy"
	}
	if cwd := st.selectedProject.Get(); cwd != "" {
		return session.ProjectName(cwd)
	}
	return st.pv.activeSession().project
}

func previewStage(st *State, act Actions) {
	stage := ui.Box().Style(
		s.Grow(1),
		s.MinWidth(420),
		s.MaxWidth(640),
		s.Padding(theme.Space7, theme.Space3, theme.Space7, theme.Space3),
	).Draw(dotGridDraw)
	attachSketchOverlay(stage, st)
	stage.Children(func() {
		sketchLabels(st)
		ui.Row().Key("ob-preview").Style(
			s.Width(s.Fill),
			s.Height(416),
			s.Padding(theme.Space2),
			s.Gap(theme.Space2),
			s.Radius(theme.RadiusXL),
			s.Background(theme.FrameBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Align(s.Stretch),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Show(st.pv.sidebarOpen, func() { previewSidebar(st) })
			previewMain(st, act)
		})
	})
}

func sketchLabel(text string, attrs ...s.Attr) {
	base := []s.Attr{
		s.Position(s.Absolute),
		s.Font(handFont()),
		s.Italic(true),
		theme.Text(theme.TextMD),
		s.FontWeight(500),
		s.TextColor(s.Palette.Accent),
	}
	ui.Text(text).Style(append(base, attrs...)...)
}

func sketchLabels(st *State) {
	ui.Dynamic(func() {
		switch st.currentStepID() {
		case stepRuntime:
			text := locales.OnboardingSketchLiveOutput()
			if st.Status.Get().OK {
				text = locales.OnboardingSketchVerified()
			}
			sketchLabel(text, s.Top(3), s.Right(26))
		case stepModels:
			sketchLabel(locales.OnboardingSketchSwitchModel(), s.Bottom(3), s.Right(130))
		case stepAppearance:
			if !st.pv.sidebarOpen.Get() {
				return
			}
			text := locales.SidebarModeFolders()
			if st.sidebarIdx.Get() == 1 {
				text = locales.SidebarModeInbox()
			}
			sketchLabel(text, s.Top(3), s.Left(46))
		case stepProject:
			if !st.existing() && st.pv.sidebarOpen.Get() {
				sketchLabel(locales.OnboardingSketchNewProject(), s.Top(3), s.Left(42))
			}
		}
	})
}

func miniIconButton(key, icon, label string, active bool, onClick func()) ui.Element {
	bg := s.Transparent
	col := s.Palette.TextMuted
	if active {
		bg = theme.SelectedBg
		col = s.Palette.Accent
	}
	return ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(theme.ControlSM),
		s.Height(theme.ControlSM),
		s.Radius(theme.RadiusSM),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(bg),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick).Children(func() {
		theme.StaticIcon(icon, 12, col)
	})
}

func previewSidebar(st *State) {
	pv := st.pv
	ui.Column().Style(
		s.Width(172),
		s.NoShrink(true),
		s.Height(s.Fill),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SidebarBg),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(theme.ControlLG),
			s.Padding(0, theme.Space2),
			s.Gap(theme.Space1),
			s.Align(s.Center),
			s.BorderColor(theme.BorderSubtle),
			s.BorderWidth(0, 0, 1, 0),
		).Children(func() {
			miniIconButton("pv-toggle-sb", "layers", locales.SidebarCollapse(), false, func() { pv.sidebarOpen.Set(false) })
			ui.Spacer()
			miniIconButton("pv-sb-search", "search", locales.SidebarSearch(), false, func() {})
			miniIconButton("pv-sb-new", "square-pen", locales.CreateSession(), false, func() {
				pv.tab.Set("chat")
				pv.extra.Set(nil)
			})
		})
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Padding(theme.Space2), s.Gap(theme.Space1), s.Overflow(s.Clip)).Children(func() {
			ui.Dynamic(func() { previewSidebarRows(st) })
		})
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(theme.ControlLG),
			s.Padding(0, theme.Space2),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.BorderColor(theme.BorderSubtle),
			s.BorderWidth(1, 0, 0, 0),
		).Children(func() {
			miniIconButton("pv-settings", "settings", locales.SettingsTitle(), false, func() {})
			miniIconButton("pv-pick", "folder-plus", locales.SidebarAddProject(), false, func() {})
		})
	})
}

func previewSidebarRows(st *State) {
	pv := st.pv
	id := st.currentStepID()
	if !st.existing() && id != stepAppearance {
		if id == stepProject {
			incomingSlot(st.hoverFolder.Get())
			return
		}
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space2)).Children(func() {
			theme.StaticIcon("folder", 18, s.Palette.TextMuted.Alpha(0.5))
			ui.Text(locales.OnboardingPreviewWaitingProject()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
		})
		return
	}
	activeID := pv.activeID.Get()
	if st.sidebarIdx.Get() == 1 {
		for _, d := range demoSessions {
			item := d
			inboxRow(item, item.id == activeID, func() { pv.open(item.id) })
		}
		return
	}
	project := ""
	for _, d := range demoSessions {
		item := d
		if item.project != project {
			project = item.project
			groupHeader(project)
		}
		folderRow(item, item.id == activeID, func() { pv.open(item.id) })
	}
}

func incomingSlot(ready bool) {
	bg := theme.SelectedBg.Alpha(0.65)
	border := s.Palette.Accent.Alpha(0.45)
	sub := locales.OnboardingPreviewYourProject()
	icon := "folder"
	if ready {
		bg = theme.SelectedBg
		border = s.Palette.Accent
		sub = locales.OnboardingPreviewReadyToOpen()
		icon = "folder-open"
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space2), s.Gap(theme.SpaceHalf), s.Radius(theme.RadiusMD), s.Background(bg), s.BorderWidth(1), s.BorderColor(border)).Children(func() {
		ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
			theme.StaticIcon(icon, 12, s.Palette.Accent)
			ui.Text(sub).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Accent), s.FontWeight(500))
		})
		ui.Text(locales.OnboardingPreviewFirstSession()).Style(theme.Text(theme.TextSM), s.FontWeight(600), s.SingleLine(true))
	})
}

func groupHeader(name string) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space1, theme.SpaceHalf, theme.Space1), s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
		theme.StaticIcon("chevron-down", 12, s.Palette.TextMuted)
		theme.StaticIcon("folder", 12, s.Palette.TextMuted)
		ui.Text(name).Style(theme.Text(theme.TextXS), s.FontWeight(600), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	})
}

func folderRow(d demoSession, active bool, onClick func()) {
	bg := s.Transparent
	fg := s.Palette.TextMuted
	wt := s.Weight(400)
	if active {
		bg = theme.SelectedBg
		fg = s.Palette.Text
		wt = s.Weight(500)
	}
	title := d.title()
	ui.ButtonBase().Key("pv-row:"+d.id).Label(title).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space1, theme.Space2, theme.Space1, theme.Space4),
		s.Radius(theme.RadiusSM),
		s.Background(bg),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick).Children(func() {
		ui.Text(title).Style(theme.Text(theme.TextSM), s.FontWeight(wt), s.TextColor(fg), s.SingleLine(true))
	})
}

func inboxRow(d demoSession, active bool, onClick func()) {
	bg := theme.SurfaceCard
	border := theme.BorderSubtle
	if active {
		bg = theme.SelectedBg
		border = s.Palette.Accent.Alpha(0.42)
	}
	title := d.title()
	ui.ButtonBase().Key("pv-inbox:"+d.id).Label(title).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space2),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusMD),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Align(s.Stretch),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick).Children(func() {
		if active {
			ui.Box().Style(s.Width(2), s.Radius(theme.Radius2XS), s.Background(theme.InboxCardLine), s.NoShrink(true))
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(d.project).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
				ui.Spacer()
				ui.Text(d.ago()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
			})
			ui.Text(title).Style(theme.Text(theme.TextSM), s.FontWeight(500), s.SingleLine(true))
		})
	})
}
