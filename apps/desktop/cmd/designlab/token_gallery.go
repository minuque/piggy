package main

import (
	"fmt"
	"reflect"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type themeToken[T any] struct {
	name  string
	value T
}

type tokenGroup[T any] struct {
	title  string
	tokens []themeToken[T]
}

var colorTokens = []tokenGroup[s.Color]{
	{"基础", []themeToken[s.Color]{
		{"Palette.Background", s.Palette.Background},
		{"Palette.Surface", s.Palette.Surface},
		{"Palette.SurfaceHover", s.Palette.SurfaceHover},
		{"Palette.SurfacePressed", s.Palette.SurfacePressed},
		{"Palette.Border", s.Palette.Border},
		{"Palette.Text", s.Palette.Text},
		{"Palette.TextMuted", s.Palette.TextMuted},
		{"TextStrong", theme.TextStrong},
		{"Link", theme.Link},
		{"Palette.Accent", s.Palette.Accent},
		{"White", theme.White},
		{"Black", theme.Black},
	}},
	{"容器与分隔", []themeToken[s.Color]{
		{"FrameBg", theme.FrameBg},
		{"SidebarBg", theme.SidebarBg},
		{"SurfaceCard", theme.SurfaceCard},
		{"StatusBarBg", theme.StatusBarBg},
		{"UserBubbleBg", theme.UserBubbleBg},
		{"CodeSurfaceBg", theme.CodeSurfaceBg},
		{"TooltipBg", theme.TooltipBg},
		{"TooltipBorder", theme.TooltipBorder},
		{"BorderSubtle", theme.BorderSubtle},
		{"InboxCardLine", theme.InboxCardLine},
		{"TreeGuide", theme.TreeGuide},
		{"MinimapMarker", theme.MinimapMarker},
		{"Scrim", theme.Scrim},
	}},
	{"悬停与选中", []themeToken[s.Color]{
		{"HoverBg", theme.HoverBg},
		{"SelectedBg", theme.SelectedBg},
		{"RowFlash", theme.RowFlash},
		{"RaisedBg", theme.RaisedBg},
		{"RaisedTrack", theme.RaisedTrack},
		{"GlassHoverBg", theme.GlassHoverBg},
		{"GlassSelectedBg", theme.GlassSelectedBg},
	}},
	{"状态", []themeToken[s.Color]{
		{"Cyan", theme.Cyan},
		{"CyanSubtle", theme.CyanSubtle},
		{"Palette.Success", s.Palette.Success},
		{"SuccessSubtle", theme.SuccessSubtle},
		{"Palette.Warning", s.Palette.Warning},
		{"WarningSubtle", theme.WarningSubtle},
		{"Palette.Danger", s.Palette.Danger},
		{"DangerSubtle", theme.DangerSubtle},
		{"DangerSolid", theme.DangerSolid},
	}},
	{"按钮", []themeToken[s.Color]{
		{"BtnControl", theme.BtnControl},
	}},
	{"上下文占用", []themeToken[s.Color]{
		{"ContextPrompt", theme.ContextPrompt},
		{"ContextTools", theme.ContextTools},
		{"ContextMemory", theme.ContextMemory},
		{"ContextMcp", theme.ContextMcp},
		{"ContextSkills", theme.ContextSkills},
		{"ContextMessages", theme.ContextMessages},
		{"ContextFree", theme.ContextFree},
		{"ContextReserved", theme.ContextReserved},
	}},
	{"空状态", []themeToken[s.Color]{
		{"EmptyAccent", theme.EmptyAccent},
		{"EmptyNeutral", theme.EmptyNeutral},
		{"EmptyAlert", theme.EmptyAlert},
	}},
	{"图片查看与标注", []themeToken[s.Color]{
		{"MediaScrim", theme.MediaScrim},
		{"MediaPanel", theme.MediaPanel},
		{"MediaPanelHover", theme.MediaPanelHover},
		{"MediaText", theme.MediaText},
		{"MediaTextMuted", theme.MediaTextMuted},
		{"MediaLine", theme.MediaLine},
		{"MediaHover", theme.MediaHover},
		{"MediaCheckerA", theme.MediaCheckerA},
		{"MediaCheckerB", theme.MediaCheckerB},
	}},
	{"首启引导", []themeToken[s.Color]{
		{"BrandSkyTop", theme.BrandSkyTop},
		{"BrandSkyBottom", theme.BrandSkyBottom},
		{"PigSkin", theme.PigSkin},
		{"PigSnout", theme.PigSnout},
		{"PigInk", theme.PigInk},
	}},
}

var textTokens = []themeToken[float32]{
	{"TextXS", theme.TextXS},
	{"TextSM", theme.TextSM},
	{"TextMD", theme.TextMD},
	{"TextLG", theme.TextLG},
	{"TextXL", theme.TextXL},
	{"TextDisplay", theme.TextDisplay},
	{"TextHero", theme.TextHero},
}

var weightTokens = []themeToken[s.Weight]{
	{"WeightRegular", theme.WeightRegular},
	{"WeightMedium", theme.WeightMedium},
	{"WeightSemibold", theme.WeightSemibold},
}

var radiusTokens = []themeToken[float32]{
	{"Radius2XS", theme.Radius2XS},
	{"RadiusXS", theme.RadiusXS},
	{"RadiusSM", theme.RadiusSM},
	{"RadiusMD", theme.RadiusMD},
	{"RadiusLG", theme.RadiusLG},
	{"RadiusXL", theme.RadiusXL},
	{"Radius2XL", theme.Radius2XL},
	{"RadiusComposer", theme.RadiusComposer},
	{"RadiusCard", theme.RadiusCard},
	{"RadiusFull", theme.RadiusFull},
	{"RadiusPopover", theme.RadiusPopover},
	{"RadiusPopoverRow", theme.RadiusPopoverRow},
}

var shadowTokens = []themeToken[[]s.BoxShadow]{
	{"ShadowTooltip", theme.ShadowTooltip},
	{"ShadowPopover", theme.ShadowPopover},
	{"ShadowDialog", theme.ShadowDialog},
}

var spaceTokens = []themeToken[float32]{
	{"SpaceHalf", theme.SpaceHalf},
	{"Space1", theme.Space1},
	{"Space2", theme.Space2},
	{"Space3", theme.Space3},
	{"Space4", theme.Space4},
	{"Space5", theme.Space5},
	{"Space6", theme.Space6},
	{"Space7", theme.Space7},
	{"Space8", theme.Space8},
	{"Space9", theme.Space9},
	{"Space10", theme.Space10},
	{"PopoverInset", theme.PopoverInset},
	{"PaneBorder", theme.PaneBorder},
}

var controlTokens = []themeToken[float32]{
	{"ScrollTrack", theme.ScrollTrack},
	{"ControlSM", theme.ControlSM},
	{"ControlMD", theme.ControlMD},
	{"ControlLG", theme.ControlLG},
	{"ControlXL", theme.ControlXL},
}

var iconTokens = []themeToken[float32]{
	{"IconSM", theme.IconSM},
	{"IconMD", theme.IconMD},
	{"IconLG", theme.IconLG},
	{"IconXL", theme.IconXL},
	{"Icon2XL", theme.Icon2XL},
}

var motionTokens = []themeToken[time.Duration]{
	{"MotionFast", theme.MotionFast},
	{"MotionBase", theme.MotionBase},
	{"MotionSlow", theme.MotionSlow},
}

const (
	tokenNameWidth  = 160
	tokenValueWidth = 64
	colorCellWidth  = 264
	motionTrack     = 320
	motionDot       = 24
)

var tokenTabs = []string{"颜色", "字体", "圆角与阴影", "间距与尺寸", "动效", "图标与图示"}

func openTokenGallery() { openGallery("tokens", "设计 Token", tokenTabs, viewTokens) }

func viewTokens(tab int) {
	switch tab {
	case 0:
		viewColorTokens()
	case 1:
		viewTextTokens()
	case 2:
		viewShapeTokens()
	case 3:
		viewSizeTokens()
	case 4:
		viewMotionTokens()
	default:
		viewIconTokens()
	}
}

func px(v float32) string { return strconv.FormatFloat(float64(v), 'f', -1, 32) + "px" }

func tokenName(name string) ui.Element {
	return ui.Text(name).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.SingleLine(true))
}

func tokenValue(value string) ui.Element {
	return ui.Text(value).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Font("monospace"), s.SingleLine(true))
}

func tokenSection(title string, body func()) {
	ui.Column().Key("tokens:"+title).Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		ui.Text(title).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold))
		body()
	})
}

func tokenRow(name, value string, sample func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4), s.Align(s.Center)).Children(func() {
		tokenName(name).Style(s.Width(tokenNameWidth), s.NoShrink(true))
		tokenValue(value).Style(s.Width(tokenValueWidth), s.NoShrink(true))
		sample()
	})
}

func resolveColor(c s.Color, t *ui.Theme, dark bool) s.Color {
	if light, night, ok := c.Pair(); ok {
		side := light
		if dark {
			side = night
		}
		return resolveColor(side, t, dark).Alpha(float32(c.A) / 255)
	}
	if i := c.Token(); i > 0 {
		name := reflect.TypeFor[s.Colors]().Field(i - 1).Name
		return reflect.ValueOf(t).Elem().FieldByName(name).Interface().(s.Color).Alpha(float32(c.A) / 255)
	}
	return c
}

func colorValue(c s.Color) string {
	if c.A == 0 {
		return "透明"
	}
	hex := fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	if c.A == 255 {
		return hex
	}
	return fmt.Sprintf("%s %d%%", hex, (int(c.A)*100+127)/255)
}

func viewColorTokens() {
	light, dark := theme.BuildTheme(false), theme.BuildTheme(true)
	for _, group := range colorTokens {
		tokenSection(group.title, func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4), s.Wrap(true)).Children(func() {
				for _, tk := range group.tokens {
					ui.Row().Key(tk.name).Style(s.Width(colorCellWidth), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
						ui.Row().Style(s.NoShrink(true), s.Radius(theme.RadiusMD), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
							for _, t := range []*ui.Theme{light, dark} {
								ui.Themed(t).Style(s.Background(s.Palette.Background)).Children(func() {
									ui.Box().Style(s.Width(theme.Space10), s.Height(theme.Space10), s.Background(tk.value))
								})
							}
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
							tokenName(tk.name)
							day, night := colorValue(resolveColor(tk.value, light, false)), colorValue(resolveColor(tk.value, dark, true))
							tokenValue(day)
							if night != day {
								tokenValue(night)
							}
						})
					})
				}
			})
		})
	}
}

func viewTextTokens() {
	tokenSection("字号", func() {
		for _, tk := range textTokens {
			tokenRow(tk.name, px(tk.value), func() {
				ui.Text("侧栏与对话 Session 0123").Style(theme.Text(tk.value))
			})
		}
	})
	tokenSection("字重", func() {
		for _, tk := range weightTokens {
			tokenRow(tk.name, strconv.Itoa(int(tk.value)), func() {
				ui.Text("侧栏与对话 Session 0123").Style(theme.Text(theme.TextXL), s.FontWeight(tk.value))
			})
		}
	})
	tokenSection("字体", func() {
		for _, font := range []themeToken[string]{{"界面", ""}, {"代码", "monospace"}} {
			tokenRow(font.name, "", func() {
				ui.Text("侧栏与对话 Session 0123 => {}").Style(theme.Text(theme.TextXL), s.Font(font.value))
			})
		}
	})
}

func viewShapeTokens() {
	tile := func(name, value string, attrs ...s.Attr) {
		ui.Column().Key(name).Style(s.Gap(theme.Space2), s.Width(tokenNameWidth)).Children(func() {
			ui.Box().Style(append([]s.Attr{
				s.Width(s.Fill),
				s.Height(96),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			}, attrs...)...)
			tokenName(name)
			if value != "" {
				tokenValue(value)
			}
		})
	}
	tiles := func(body func()) {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space6), s.Wrap(true)).Children(body)
	}
	tokenSection("圆角", func() {
		tiles(func() {
			for _, tk := range radiusTokens {
				tile(tk.name, px(tk.value), s.Radius(tk.value))
			}
		})
	})
	tokenSection("阴影", func() {
		tiles(func() {
			for _, tk := range shadowTokens {
				tile(tk.name, fmt.Sprintf("Y %s / %s", px(tk.value[0].Y), px(tk.value[0].Blur)), s.Radius(theme.RadiusXL), s.Shadow(tk.value))
			}
		})
	})
	tokenSection("弹层外观", func() {
		tiles(func() {
			tile("TooltipSurface", "", theme.TooltipSurface())
			tile("PopoverSurface", "", theme.PopoverSurface())
			tile("DialogSurface", "", theme.DialogSurface())
		})
	})
	viewRaisedTokens()
	viewMaterialEdgeTokens()
}

func viewRaisedTokens() {
	selected := ui.NewSignal(1)
	light, dark := theme.BuildTheme(false), theme.BuildTheme(true)
	track := func(label string, pick *ui.Signal[int], interactive bool) {
		ui.Column().Key("raised:"+label).Style(s.Gap(theme.Space2)).Children(func() {
			ui.Row().Style(
				s.Padding(theme.SpaceHalf),
				s.Gap(theme.SpaceHalf),
				s.Radius(theme.RadiusMD),
				s.Background(theme.RaisedTrack),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				for i, item := range []string{"未选中项", "选中项"} {
					idx := i
					active := func() bool { return pick.Get() == idx }
					el := ui.ButtonBase().Label(item).Style(
						s.Height(theme.ControlMD),
						s.Padding(0, theme.Space4),
						s.Radius(theme.RadiusSM),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Cursor(s.CursorPointer),
						s.Background(func() s.Color {
							if active() {
								return theme.RaisedBg
							}
							return s.Transparent
						}),
						s.TextColor(func() s.Color {
							if active() {
								return s.Palette.Text
							}
							return s.Palette.TextMuted
						}),
						theme.RaisedLift(active),
						theme.RaisedHover(active),
					)
					if interactive {
						el.OnClick(func() { pick.Set(idx) })
					}
					el.Children(func() {
						ui.Text(item).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium))
					})
				}
			})
			tokenValue(label)
		})
	}
	tokenSection("凸起与凹槽（Raised）", func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space6), s.Wrap(true), s.Align(s.Start)).Children(func() {
			track("当前主题（点击切换）", selected, true)
			for _, side := range []struct {
				label string
				t     *ui.Theme
			}{
				{"浅色 RaisedBg + RaisedLift", light},
				{"深色 RaisedBg（无投影）", dark},
			} {
				ui.Themed(side.t).Style(
					s.Padding(theme.Space3),
					s.Radius(theme.RadiusLG),
					s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					track(side.label, selected, true)
				})
			}
		})
	})
}

func viewMaterialEdgeTokens() {
	light, dark := theme.BuildTheme(false), theme.BuildTheme(true)
	tokenSection("按钮阴影与主区玻璃边缘", func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space6), s.Wrap(true), s.Align(s.Start)).Children(func() {
			for _, side := range []struct {
				name  string
				value string
				t     *ui.Theme
				night bool
			}{
				{"ButtonShadow（浅色）", "Y 0.5 / 1.5", light, false},
				{"ButtonShadow（深色）", "3 层阴影", dark, true},
			} {
				ui.Column().Key(side.name).Style(s.Gap(theme.Space2), s.Width(tokenNameWidth)).Children(func() {
					ui.Themed(side.t).Style(
						s.Width(s.Fill),
						s.Height(96),
						s.Radius(theme.RadiusLG),
						s.Background(s.Palette.Background),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Box().Style(
							s.Width(108),
							s.Height(theme.ControlLG),
							s.Radius(theme.RadiusMD),
							s.Background(theme.BtnControl),
							s.Shadow(theme.ButtonShadow(1, side.night)),
							s.Align(s.Center),
							s.Justify(s.Center),
						).Children(func() {
							ui.Text("按钮").Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text))
						})
					})
					tokenName(side.name)
					tokenValue(side.value)
				})
			}
			for _, pane := range []struct {
				name     string
				value    string
				material bool
			}{
				{"GlassPane（实底）", "material = false", false},
				{"GlassPane（玻璃）", "material = true", true},
			} {
				mat := pane.material
				ui.Column().Key(pane.name).Style(s.Gap(theme.Space2), s.Width(tokenNameWidth)).Children(func() {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(96),
						s.Padding(theme.Space3),
						s.Radius(theme.RadiusLG),
						s.Background(s.Palette.SurfaceHover),
					).Children(func() {
						ui.Box().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Radius(theme.RadiusXL),
							s.Background(theme.SurfaceCard),
							theme.GlassPane(func() bool { return mat }),
							s.Align(s.Center),
							s.Justify(s.Center),
						).Children(func() {
							ui.Text("主区").Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
						})
					})
					tokenName(pane.name)
					tokenValue(pane.value)
				})
			}
		})
	})
}

func viewSizeTokens() {
	tokenSection("间距", func() {
		for _, tk := range spaceTokens {
			tokenRow(tk.name, px(tk.value), func() {
				ui.Box().Style(s.Width(tk.value), s.Height(theme.Space4), s.Radius(theme.Radius2XS), s.Background(s.Palette.TextMuted))
			})
		}
	})
	tokenSection("尺寸", func() {
		for _, tk := range controlTokens {
			tokenRow(tk.name, px(tk.value), func() {
				ui.Box().Style(s.Width(tokenNameWidth), s.Height(tk.value), s.Radius(theme.RadiusSM), s.Background(s.Palette.SurfaceHover))
			})
		}
	})
	tokenSection("图标尺寸", func() {
		for _, tk := range iconTokens {
			tokenRow(tk.name, px(tk.value), func() {
				theme.StaticIcon("check", tk.value, s.Palette.Text)
			})
		}
	})
}

func viewMotionTokens() {
	end := ui.NewSignal(false)
	tokenSection("时长", func() {
		for _, tk := range motionTokens {
			tokenRow(tk.name, fmt.Sprintf("%dms", tk.value.Milliseconds()), func() {
				ui.Box().Style(s.Width(motionTrack), s.Height(motionDot), s.Radius(theme.RadiusFull), s.Background(s.Palette.SurfaceHover)).Children(func() {
					ui.Box().Style(
						s.Width(motionDot),
						s.Height(motionDot),
						s.Radius(theme.RadiusFull),
						s.Background(s.Palette.TextMuted),
						s.X(func() float32 {
							if end.Get() {
								return motionTrack - motionDot
							}
							return 0
						}),
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: tk.value, Ease: ui.EaseOut}}),
					)
				})
			})
		}
		ui.Row().Children(func() {
			kit.SecondaryButton("播放").OnClick(func() { end.Set(!end.Peek()) })
		})
	})
}

func viewIconTokens() {
	tokenSection("同行图标跟随字号（theme.TextIcon）", func() {
		for _, tk := range []themeToken[float32]{
			{"TextXS", theme.TextXS},
			{"TextSM", theme.TextSM},
			{"TextMD", theme.TextMD},
			{"TextLG", theme.TextLG},
			{"TextXL", theme.TextXL},
		} {
			tokenRow(tk.name, fmt.Sprintf("%s → %s", px(tk.value), px(theme.InlineIconSize(tk.value))), func() {
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					theme.StaticIcon("info", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(tk.value))
					ui.Text("同行图标对齐示例 Alignment 0123").Style(theme.Text(tk.value))
				})
			})
		}
	})

	kubaiNames := []string{
		"check", "copy", "search", "settings",
		"plus", "trash", "rotate-cw", "send",
		"download", "bell", "star", "pin",
		"filter", "archive", "folder-open", "terminal",
	}
	tokenSection("Kubai 动效图标（悬停触发动画 · MutedGlyphFor）", func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Wrap(true)).Children(func() {
			for _, name := range kubaiNames {
				cell := ui.Row().Key("kubai:"+name).Style(
					s.Width(136),
					s.Padding(theme.Space2, theme.Space3),
					s.Gap(theme.Space2),
					s.Align(s.Center),
					s.Radius(theme.RadiusLG),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(theme.BorderSubtle),
					s.Hover(s.Background(theme.HoverBg)),
				)
				cell.Children(func() {
					theme.MutedGlyphFor(cell, name, theme.IconXL)
					tokenValue(name)
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4), s.Wrap(true), s.Align(s.Center)).Children(func() {
			tokenValue("Glyph 直连（悬停图标）：")
			for _, item := range []themeToken[s.Color]{
				{"check", s.Palette.Success},
				{"rotate-cw", theme.Cyan},
				{"star", s.Palette.Warning},
				{"bell", s.Palette.Accent},
			} {
				ui.Row().Key("glyph-direct:"+item.name).Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
					theme.Glyph(item.name, theme.IconXL, item.value)
					tokenValue(item.name)
				})
			}
		})
	})

	duotoneNames := []string{
		"message-square", "terminal", "folder-open", "globe",
		"plug", "filter", "archive", "git-compare",
		"lock", "wifi-off", "circle-alert", "wrench",
	}
	tokenSection("双色图标（theme.DuotoneIconTile）", func() {
		for _, tone := range []themeToken[s.Color]{
			{"EmptyAccent", theme.EmptyAccent},
			{"EmptyNeutral", theme.EmptyNeutral},
			{"EmptyAlert", theme.EmptyAlert},
		} {
			ui.Column().Key("duotone:"+tone.name).Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				tokenName(tone.name)
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Wrap(true)).Children(func() {
					for _, name := range duotoneNames {
						ui.Column().Key(tone.name+":"+name).Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
							theme.DuotoneIconTile(name, tone.value)
							tokenValue(name)
						})
					}
				})
			})
		}
	})

	tokenSection("线框图（theme.EmptyWireframe）", func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4), s.Wrap(true)).Children(func() {
			for _, wf := range []struct {
				name string
				kind theme.WireframeKind
			}{
				{"WireframeChat", theme.WireframeChat},
				{"WireframeFiles", theme.WireframeFiles},
				{"WireframeBrowser", theme.WireframeBrowser},
				{"WireframeLocked", theme.WireframeLocked},
			} {
				ui.Column().Key(wf.name).Style(
					s.Padding(theme.Space4),
					s.Gap(theme.Space2),
					s.Align(s.Center),
					s.Radius(theme.RadiusXL),
					s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					theme.EmptyWireframe(wf.kind)
					tokenName(wf.name)
				})
			}
		})
	})
}
