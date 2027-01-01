package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	labSidebarWidth   = 200
	labSearchWidth    = 260
	labContentWidth   = 960
	labResultGroup    = 120
	labBareMinHeight  = 340
	labBareMaxHeight  = 900
	labBareHeaderPad  = 120
	labBarePartHeight = 160
	labBareFrameGap   = 56
	labBareFrameDefH  = 200
)

type controlResponse struct {
	OK      bool   `json:"ok,omitempty"`
	Title   string `json:"title,omitempty"`
	Width   int    `json:"width,omitempty"`
	Height  int    `json:"height,omitempty"`
	Matched int    `json:"matched,omitempty"`
	Error   string `json:"error,omitempty"`
}

var activeShell *labShell

type labPage struct {
	key      string
	group    string
	title    string
	sections []string
	view     func()
	parts    []labPart
	plain    bool
	frames   []labFrame
}

type labPart struct {
	title string
	view  func()
}

type labFrame struct {
	title  string
	height float32
	half   bool
	view   func()
}

type labHit struct {
	id      string
	page    string
	section string
	title   string
	where   string
	text    string
}

type labShell struct {
	ts       *theme.ThemeState
	pages    []labPage
	hits     []labHit
	page     *ui.Signal[string]
	nav      *ui.Signal[string]
	query    *ui.Signal[string]
	pick     *ui.Signal[int]
	mode     *ui.Signal[int]
	bare     *ui.Signal[bool]
	play     *ui.Signal[bool]
	resetSeq *ui.Signal[int]
	part     *ui.Signal[string]
	copied   *ui.Signal[string]
	flash    *ui.Signal[string]
	groups   map[string]*ui.Signal[bool]
	scrolls  map[string]*ui.ScrollState
	anchors  map[string]ui.Element
	win      *mygo.Window
	jump     string
}

func newLabShell(start string) *labShell {
	sh := &labShell{
		ts:       theme.NewThemeState(),
		page:     ui.NewSignal(start),
		nav:      ui.NewSignal(start),
		query:    ui.NewSignal(""),
		pick:     ui.NewSignal(0),
		mode:     ui.NewSignal(labThemeMode()),
		bare:     ui.NewSignal(labBare),
		play:     ui.NewSignal(labPlay),
		resetSeq: ui.NewSignal(0),
		part:     ui.NewSignal(strings.TrimSpace(labPartFilter)),
		copied:   ui.NewSignal(""),
		flash:    ui.NewSignal(""),
		groups:   map[string]*ui.Signal[bool]{},
		scrolls:  map[string]*ui.ScrollState{},
		anchors:  map[string]ui.Element{},
	}
	sh.pages = sh.buildPages()
	for _, p := range sh.pages {
		if _, ok := sh.groups[p.group]; !ok {
			sh.groups[p.group] = ui.NewSignal(p.group == sh.groupOf(start))
		}
		sh.scrolls[p.key] = ui.NewScrollState()
		sh.hits = append(sh.hits, labHit{id: p.key, page: p.key, title: p.title, where: p.group, text: strings.ToLower(p.title + " " + p.group + " " + p.key)})
		for _, raw := range p.sectionTitles() {
			name, ref := splitSectionTitle(raw)
			sh.hits = append(sh.hits, labHit{id: p.key + "/" + raw, page: p.key, section: raw, title: name, where: p.title, text: strings.ToLower(name + " " + ref)})
		}
	}
	return sh
}

func (sh *labShell) scenarioPages() []labPage {
	var pages []labPage
	for _, sc := range scenarios {
		if len(sc.variants) == 0 {
			continue
		}
		p := labPage{key: "scene-" + sc.key, group: "场景", title: sc.title, view: func() { sh.viewScenario(sc) }}
		for _, v := range sc.variants {
			p.sections = append(p.sections, v.label+"（"+v.key+"）")
		}
		pages = append(pages, p)
	}
	sessions := labPage{key: "scene-sessions", group: "场景", title: "会话状态", view: sh.viewSessionScenes}
	for _, item := range sessionScenes() {
		sessions.sections = append(sessions.sections, item.title+"（"+item.id+"）")
	}
	return slices.Insert(pages, 1, sessions)
}

func (sh *labShell) buildPages() []labPage {
	st := newComponentGalleryState()
	retrying, skeleton, auth := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	return append(sh.scenarioPages(),
		labPage{key: "buttons", group: "操作", title: "按钮", parts: buttonParts(st)},
		labPage{key: "icon-buttons", group: "操作", title: "图标按钮", parts: iconButtonParts(st)},
		labPage{key: "menus", group: "操作", title: "菜单", parts: menuParts()},
		labPage{key: "shortcuts", group: "操作", title: "快捷键", parts: shortcutParts(sh.ts)},
		labPage{key: "inputs", group: "输入", title: "输入框", parts: inputParts()},
		labPage{key: "choices", group: "输入", title: "选择控件", parts: choiceParts()},
		labPage{key: "settings", group: "输入", title: "设置行", parts: settingParts()},
		labPage{key: "tags", group: "数据", title: "徽标", parts: []labPart{{"语义颜色（kit.Tag）", st.partTags}, {"Diff 芯片（kit.DiffChip）", st.partDiff}}},
		labPage{key: "states", group: "数据", title: "状态图标", parts: []labPart{{"会话状态（kit.StateIcon）", st.partStates}, {"AI 生图等待（kit.ImageWaitCanvas）", st.partImageWait}}},
		labPage{key: "media", group: "数据", title: "语音与视频", parts: []labPart{{"生成等待（kit.ViewSpeechWait / ViewVideoWait）", st.partMediaWait}, {"播放（kit.ViewAudio / ViewVideo）", st.partMediaPlayer}, {"失败与放不了（kit.ViewMediaFailed）", st.partMediaTrouble}}},
		labPage{key: "numbers", group: "数据", title: "动态文字", parts: numberParts(st)},
		labPage{key: "overflow", group: "数据", title: "文字省略", parts: overflowParts()},
		labPage{key: "notices", group: "反馈", title: "通知条", parts: []labPart{{"三种级别（kit.TrayNoticeRow）", st.partNotices}}},
		labPage{key: "toasts", group: "反馈", title: "Toast", parts: toastParts()},
		labPage{key: "dialogs", group: "反馈", title: "确认弹框", parts: dialogParts()},
		labPage{key: "popovers", group: "浮层与导航", title: "列表弹层", parts: []labPart{{"搜索与选中（kit.PopoverList）", st.partPopover}}},
		labPage{key: "palette", group: "浮层与导航", title: "命令面板", parts: paletteParts()},
		labPage{key: "tabs", group: "浮层与导航", title: "标签页", parts: tabParts()},
		labPage{key: "notes", group: "浮层与导航", title: "备注编辑", parts: noteParts(sh.ts)},
		labPage{key: "drops", group: "浮层与导航", title: "拖放提示", parts: dropParts()},
		labPage{key: "icon-ui", group: "图标", title: "界面图标", parts: []labPart{{"同行图标跟随字号（theme.TextIcon）", viewInlineIcons}, {"Kubai 动效图标（theme.MutedGlyphFor）", viewMotionIcons}}},
		labPage{key: "icon-files", group: "图标", title: "文件与项目", parts: fileIconParts()},
		labPage{key: "icon-vendors", group: "图标", title: "模型与供应商", parts: vendorParts()},
		labPage{key: "icon-art", group: "图标", title: "双色", parts: []labPart{{"双色图标（theme.DuotoneIconTile）", viewDuotoneIcons}}},
		labPage{key: "empty-first", group: "空状态", title: "首次使用", frames: emptyFirstFrames()},
		labPage{key: "empty-none", group: "空状态", title: "无结果", frames: emptyNoneFrames()},
		labPage{key: "empty-done", group: "空状态", title: "全部完成", frames: emptyDoneFrames()},
		labPage{key: "empty-failed", group: "空状态", title: "失败与离线", view: func() { viewSkeletonToggle(skeleton) }, frames: emptyFailedFrames(retrying, skeleton)},
		labPage{key: "empty-access", group: "空状态", title: "无权限", frames: emptyAccessFrames(auth)},
		labPage{key: "empty-figure", group: "空状态", title: "图形", frames: emptyFigureFrames()},
		labPage{key: "empty-skeleton", group: "空状态", title: "骨架屏", frames: skeletonFrames()},
		labPage{key: "token-color", group: "设计 Token", title: "颜色", plain: true, parts: colorParts()},
		labPage{key: "token-text", group: "设计 Token", title: "字体", plain: true, parts: textParts()},
		labPage{key: "token-shape", group: "设计 Token", title: "圆角与阴影", plain: true, parts: shapeParts()},
		labPage{key: "token-size", group: "设计 Token", title: "间距与尺寸", plain: true, parts: sizeParts()},
		labPage{key: "token-motion", group: "设计 Token", title: "动效", plain: true, parts: motionParts()},
	)
}

func (p labPage) sectionTitles() []string {
	titles := slices.Clone(p.sections)
	for _, part := range p.parts {
		titles = append(titles, part.title)
	}
	for _, frame := range p.frames {
		titles = append(titles, frame.title)
	}
	return titles
}

type sessionScene struct{ id, title string }

func sessionScenes() []sessionScene {
	var out []sessionScene
	for _, item := range fullWorld().sessions {
		if m := item.meta; m.SessionName != "" && !m.Subagent && m.SubagentInfo == nil && !strings.HasPrefix(m.ID, "s-dp") {
			out = append(out, sessionScene{m.ID, m.SessionName})
		}
	}
	return out
}

func (sh *labShell) viewSessionScenes() {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		for i, item := range sessionScenes() {
			if i > 0 {
				ui.Divider()
			}
			sh.sceneRow(item.title, item.id, "", func() {
				sc, ok := findScenario("full")
				if !ok {
					return
				}
				initial := startSession
				startSession = item.id
				openScenario(sc)
				startSession = initial
			})
		}
	})
}

func (sh *labShell) searching() bool { return strings.TrimSpace(sh.query.Get()) != "" }

func (sh *labShell) matches() []labHit {
	q := strings.ToLower(strings.TrimSpace(sh.query.Get()))
	var out []labHit
	for _, h := range sh.hits {
		if strings.Contains(h.text, q) {
			out = append(out, h)
		}
	}
	return out
}

func (sh *labShell) open(page, section string) {
	sh.query.Set("")
	sh.nav.Set(page)
	sh.expand(sh.groupOf(page))
	if sh.page.Peek() != page {
		sh.jump = section
		sh.page.Set(page)
		return
	}
	sh.reveal(section)
}

func (sh *labShell) groupOf(page string) string {
	for _, p := range sh.pages {
		if p.key == page {
			return p.group
		}
	}
	return ""
}

func (sh *labShell) expand(group string) {
	for name, open := range sh.groups {
		open.Set(name == group)
	}
}

func (sh *labShell) reveal(section string) {
	if section == "" {
		return
	}
	sh.flash.Set(section)
	if el, ok := sh.anchors[section]; ok {
		el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
	}
}

func (sh *labShell) reset() {
	sh.pages = sh.buildPages()
	sh.query.Set("")
	sh.flash.Set("")
	for _, p := range sh.pages {
		sh.scrolls[p.key] = ui.NewScrollState()
	}
	sh.resetSeq.Set(sh.resetSeq.Peek() + 1)
}

func (sh *labShell) view() {
	c := ui.Current()
	ui.Watch(sh.mode.Get, func(mode, _ int) {
		labTheme = []string{"auto", "light", "dark"}[mode]
		sh.ts.ThemeOverride.Set(mode)
	})
	ui.Effect(func() { sh.ts.Apply(c) })
	ui.Watch(sh.searching, func(on, _ bool) {
		if on {
			sh.nav.Set("")
		} else if sh.nav.Peek() == "" {
			sh.nav.Set(sh.page.Peek())
		}
	})
	ui.Watch(sh.flash.Get, func(now, _ string) {
		if now != "" {
			c.After(1200*time.Millisecond, func() {
				if sh.flash.Peek() == now {
					sh.flash.Set("")
				}
			})
		}
	})
	for name, open := range sh.groups {
		ui.Watch(open.Get, func(on, _ bool) {
			if on {
				sh.expand(name)
			}
		})
	}
	kit.ToastViewport(sh.ts, nil, nil)
	ui.Watch(sh.query.Get, func(_, _ string) { sh.pick.Set(0) })
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.DynamicOn(sh.bare.Get, func(bare bool) {
			if bare {
				if sh.play.Get() {
					sh.playBar()
				}
				ui.Column().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Width(s.Fill)).Children(sh.content)
				return
			}
			sh.topBar()
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
				sh.sidebar()
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Hidden(sh.searching).Children(sh.content)
				ui.Show(sh.searching, sh.results)
			})
		})
	})
}

func (sh *labShell) playBar() {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space3), s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	).Children(func() {
		if labTitlePrefix != "" {
			kit.Tag(labTitlePrefix, theme.AccentInk, theme.SelectedBg)
		}
		ui.Text(func() string {
			title := sh.page.Get()
			if p, ok := sh.findPage(title); ok {
				title = p.title
			}
			if part := sh.part.Get(); part != "" {
				return title + " · " + part
			}
			return title
		}).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium))
		ui.Spacer()
		ui.Segmented(sh.mode, "跟随系统", "浅色", "深色").Key("play-theme")
		kit.SmallButton(kit.ButtonSecondary, "重置").Key("play-reset").OnClick(sh.reset)
	})
}

func (sh *labShell) topBar() {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space3), s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Text("Design Lab").Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold))
		ui.Spacer()
		field := kit.SearchField(sh.query, "搜索组件或 Token", "lab-search")
		field.Label("搜索").Style(s.Width(labSearchWidth))
		field.OnTextKey(sh.searchKey)
		ui.Shortcut(ui.Cmd, ui.KeyK, func() { field.Focus() })
		ui.Segmented(sh.mode, "跟随系统", "浅色", "深色").Key("gallery-theme")
	})
}

func (sh *labShell) searchKey(k ui.TextKey) bool {
	if !ui.Untrack(sh.searching) {
		return false
	}
	found := ui.Untrack(sh.matches)
	if len(found) == 0 {
		return false
	}
	at := min(sh.pick.Peek(), len(found)-1)
	switch k.Key {
	case ui.KeyDown:
		sh.pick.Set((at + 1) % len(found))
	case ui.KeyUp:
		sh.pick.Set((at + len(found) - 1) % len(found))
	case ui.KeyEnter:
		sh.open(found[at].page, found[at].section)
	default:
		return false
	}
	return true
}

func (sh *labShell) sidebar() {
	ui.Sidebar(sh.nav, func() {
		for i, p := range sh.pages {
			if i > 0 && sh.pages[i-1].group == p.group {
				continue
			}
			ui.SidebarSection(p.group, sh.groups[p.group], func() {
				for _, item := range sh.pages {
					if item.group == p.group {
						ui.SidebarItem(item.key, nil, item.title).Key("nav:" + item.key)
					}
				}
			})
		}
	}).Key("lab-nav").Style(s.Width(labSidebarWidth)).OnChange(func() { sh.open(sh.nav.Peek(), "") })
}

func filterPage(p labPage, part string) (labPage, int) {
	needle := strings.ToLower(strings.TrimSpace(part))
	if needle == "" {
		return p, len(p.parts) + len(p.frames)
	}
	out := p
	out.parts = nil
	out.frames = nil
	for _, item := range p.parts {
		if strings.Contains(strings.ToLower(item.title), needle) {
			out.parts = append(out.parts, item)
		}
	}
	for _, frame := range p.frames {
		if strings.Contains(strings.ToLower(frame.title), needle) {
			out.frames = append(out.frames, frame)
		}
	}
	return out, len(out.parts) + len(out.frames)
}

func estimateBareHeight(p labPage) int {
	total := labBareHeaderPad
	if len(p.parts) > 0 {
		total += len(p.parts) * labBarePartHeight
	}
	for i := 0; i < len(p.frames); i++ {
		h := int(p.frames[i].height)
		if h <= 0 {
			h = labBareFrameDefH
		}
		if p.frames[i].half && i+1 < len(p.frames) && p.frames[i+1].half {
			nextH := int(p.frames[i+1].height)
			if nextH <= 0 {
				nextH = labBareFrameDefH
			}
			h = max(h, nextH)
			i++
		}
		total += h + labBareFrameGap
	}
	if len(p.parts) == 0 && len(p.frames) == 0 {
		return 560
	}
	return min(labBareMaxHeight, max(labBareMinHeight, total))
}

func shellWindowSize(p labPage, bare bool, part string) (width, height, minWidth, minHeight int) {
	if !bare {
		return 1160, 780, 820, 560
	}
	filtered, _ := filterPage(p, part)
	height = estimateBareHeight(filtered)
	return labContentWidth, height, 820, min(labBareMinHeight, height)
}

func (sh *labShell) findPage(key string) (labPage, bool) {
	for _, p := range sh.pages {
		if p.key == key {
			return p, true
		}
	}
	return labPage{}, false
}

func (sh *labShell) content() {
	ui.DynamicOn(func() string {
		return sh.page.Get() + "\x00" + sh.part.Get() + "\x00" + strconv.FormatBool(sh.bare.Get()) + "\x00" + strconv.Itoa(sh.resetSeq.Get())
	}, func(_ string) {
		clear(sh.anchors)
		key := sh.page.Peek()
		partFilter := sh.part.Peek()
		for _, rawPage := range sh.pages {
			if rawPage.key != key {
				continue
			}
			p, _ := filterPage(rawPage, partFilter)
			ui.ScrollView().TrackScroll(sh.scrolls[key]).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill), s.MaxWidth(labContentWidth), s.Gap(theme.Space6),
					s.Padding(theme.Space6, theme.Space8, theme.Space10, theme.Space8),
				).Children(func() {
					ui.Text(p.title).Style(theme.Text(theme.TextDisplay), s.FontWeight(theme.WeightSemibold))
					if p.view != nil {
						p.view()
					}
					for _, part := range p.parts {
						sh.section(part.title, !p.plain, part.view)
					}
					sh.frames(p.frames)
				})
			})
		}
		if section := sh.jump; section != "" {
			sh.jump = ""
			sh.reveal(section)
		}
	})
}

func (sh *labShell) applyControl(page, themeName, part string, bare *bool, width, height int) (controlResponse, error) {
	if page == "" {
		page = sh.page.Peek()
	}
	p, ok := sh.findPage(page)
	if !ok {
		if sc, found := findScenario(page); found && sc.page != "" {
			page = sc.page
			p, ok = sh.findPage(page)
		}
	}
	if !ok {
		return controlResponse{}, fmt.Errorf("未知页面 %q", page)
	}
	nextPart := strings.TrimSpace(part)
	_, matched := filterPage(p, nextPart)
	if nextPart != "" && matched == 0 {
		return controlResponse{}, fmt.Errorf("页面 %q 没有匹配 -part %q 的小节", page, nextPart)
	}
	nextBare := sh.bare.Peek()
	if bare != nil {
		nextBare = *bare
	}
	if themeName != "" {
		switch themeName {
		case "auto":
			labTheme = "auto"
			sh.mode.Set(0)
		case "light":
			labTheme = "light"
			sh.mode.Set(1)
		case "dark":
			labTheme = "dark"
			sh.mode.Set(2)
		default:
			return controlResponse{}, fmt.Errorf("未知主题 %q", themeName)
		}
	}
	labBare = nextBare
	labPartFilter = nextPart
	sh.query.Set("")
	sh.flash.Set("")
	sh.scrolls[page] = ui.NewScrollState()
	sh.bare.Set(nextBare)
	sh.part.Set(nextPart)
	sh.nav.Set(page)
	sh.expand(p.group)
	sh.page.Set(page)

	w, h, _, _ := shellWindowSize(p, nextBare, nextPart)
	if width > 0 {
		w = width
	}
	if height > 0 {
		h = height
	}
	if sh.win != nil {
		curW, curH := sh.win.ContentSize()
		if curW != w*labScale || curH != h*labScale {
			sh.win.SetContentSize(w*labScale, h*labScale)
		}
		sh.win.SetTitle("Design Lab · " + p.title)
	}
	return controlResponse{OK: true, Title: p.title, Width: w, Height: h, Matched: matched}, nil
}

func (sh *labShell) frames(frames []labFrame) {
	for i := 0; i < len(frames); i++ {
		if !frames[i].half {
			sh.frame(frames[i])
			continue
		}
		pair := frames[i:min(i+2, len(frames))]
		i++
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
			for _, frame := range pair {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() { sh.frame(frame) })
			}
		})
	}
}

func (sh *labShell) frame(frame labFrame) {
	size := s.Padding(theme.Space3)
	if frame.height > 0 {
		size = s.Height(frame.height)
	}
	box := ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2))
	sh.anchors[frame.title] = box
	box.Children(func() {
		sh.flashTitle(frame.title, frame.title)
		ui.Column().Style(
			s.Width(s.Fill), size, s.Radius(theme.RadiusXL), s.Background(s.Palette.Background),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip),
		).Children(frame.view)
	})
}

func (sh *labShell) results() {
	ui.ScrollView().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(labContentWidth), s.Padding(theme.Space5, theme.Space6), s.Gap(theme.SpaceHalf)).Children(func() {
			ui.Dynamic(func() {
				found := sh.matches()
				if len(found) == 0 {
					kit.NoResults(kit.NoResultsSpec{Title: "没有匹配「" + sh.query.Peek() + "」的内容", OnClear: func() { sh.query.Set("") }})
					return
				}
				for i, h := range found {
					sh.resultRow(i, h)
				}
			})
		})
	})
}

func (sh *labShell) resultRow(i int, h labHit) {
	on := func() bool { return sh.pick.Get() == i }
	row := ui.ButtonBase().Key("hit:"+h.id).Label(h.title).Style(
		s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center), s.Padding(theme.Space2, theme.Space3), s.Radius(theme.RadiusSM),
		s.Background(func() s.Color {
			if on() {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
	).OnHover(func(in bool) {
		if in {
			sh.pick.Set(i)
		}
	}).OnClick(func() { sh.open(h.page, h.section) })
	ui.Watch(on, func(now, _ bool) {
		if now {
			row.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})
	_, ref := splitSectionTitle(h.section)
	row.Children(func() {
		ui.Text(h.where).Style(s.Width(labResultGroup), s.NoShrink(true), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		ui.Text(h.title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		ui.Text(ref).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Font("monospace"))
	})
}

func splitSectionTitle(raw string) (name, ref string) {
	name, rest, ok := strings.Cut(raw, "（")
	ref = strings.TrimSuffix(rest, "）")
	if !ok || strings.ContainsFunc(ref, func(r rune) bool { return r > 127 }) {
		return raw, ""
	}
	return name, ref
}

func (sh *labShell) section(raw string, boxed bool, body func()) {
	name, ref := splitSectionTitle(raw)
	section := ui.Column().Key("sec:"+raw).Style(s.Width(s.Fill), s.Gap(theme.Space3), s.NoShrink(true))
	sh.anchors[raw] = section
	section.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
			sh.flashTitle(raw, name)
			ui.Spacer()
			if strings.Contains(ref, ".") {
				sh.refButton(ref)
			}
		})
		if !boxed {
			body()
			return
		}
		ui.Column().Style(
			s.Width(s.Fill), s.Gap(theme.Space4), s.Padding(theme.Space5),
			s.Radius(theme.RadiusXL), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(body)
	})
}

func (sh *labShell) refButton(ref string) {
	c := ui.Current()
	btn := ui.ButtonBase().Key("ref:"+ref).Label("复制 "+ref).Tooltip("复制").Style(
		s.Padding(theme.SpaceHalf, theme.Space2), s.Radius(theme.RadiusSM), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(func() {
		c.WriteClipboard(ref)
		sh.copied.Set(ref)
		c.After(theme.MotionSlow*4, func() {
			if sh.copied.Peek() == ref {
				sh.copied.Set("")
			}
		})
	})
	btn.Children(func() {
		ui.Text(func() string {
			if sh.copied.Get() == ref {
				return "已复制"
			}
			return ref
		}).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Font("monospace"))
	})
}

func (sh *labShell) viewScenario(sc scenario) {
	if sc.key == "workbench" {
		ui.Row().Style(s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
			ui.Text("更新状态").Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
			ui.Segmented(updateIdx, updateLabels()...).Key("update-state")
		})
	}
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		for i, v := range sc.variants {
			if i > 0 {
				ui.Divider()
			}
			sh.sceneRow(v.label, v.key, v.desc, func() {
				sc.pick.Set(i)
				openScenario(sc.current())
			})
		}
	})
}

func (sh *labShell) sceneRow(title, key, desc string, open func()) {
	raw := title + "（" + key + "）"
	row := ui.Row().Key("scene:"+key).Style(s.Width(s.Fill), s.Gap(theme.Space5), s.Align(s.Center), s.Padding(theme.Space3, 0))
	sh.anchors[raw] = row
	row.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				sh.flashTitle(raw, title)
				ui.Text(key).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Font("monospace"))
			})
			if desc != "" {
				ui.Text(desc).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
			}
		})
		kit.SecondaryButton("打开").Key("open:" + key).Style(s.NoShrink(true)).OnClick(open)
	})
}

func (sh *labShell) flashTitle(raw, text string) {
	ui.Text(text).Style(
		theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold),
		s.Radius(theme.RadiusXS), s.Padding(0, theme.Space1), s.Margin(0, 0, 0, -theme.Space1),
		s.Background(func() s.Color {
			if sh.flash.Get() == raw {
				return s.Palette.Accent.Alpha(0.2)
			}
			return s.Palette.Accent.Alpha(0)
		}),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: theme.MotionSlow}}),
	)
}

func openPageWithError(key string) (bool, error) {
	sh := newLabShell(key)
	p, ok := sh.findPage(key)
	if !ok {
		return false, nil
	}
	if strings.TrimSpace(labPartFilter) != "" {
		if _, matched := filterPage(p, labPartFilter); matched == 0 {
			return false, fmt.Errorf("页面 %q 没有匹配 -part %q 的小节", key, labPartFilter)
		}
	}
	w, h, minW, minH := shellWindowSize(p, labBare, labPartFilter)
	opts := labWindow("shell", w, h, minW, minH)
	if labBare {
		opts.Title = labWindowTitle("Design Lab · " + p.title)
	} else {
		opts.Title = labWindowTitle("Piggy Design Lab")
	}
	opts.Content = labContent(sh.view)
	win := mygo.NewWindow(opts)
	sh.win = win
	activeShell = sh
	return true, nil
}

func openPage(key string) bool {
	opened, err := openPageWithError(key)
	return opened && err == nil
}
