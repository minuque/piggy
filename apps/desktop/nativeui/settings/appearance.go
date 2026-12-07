package settings

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

const fontDefaultOption = "系统默认"

var (
	themeModeValues = []string{"auto", "light", "dark"}
	themeModeLabels = []string{"跟随系统", "浅色", "深色"}
	uiSizeOptions   = []string{"12px", "13px", "14px", "15px", "16px"}
	codeSizeOptions = []string{"10px", "11px", "12px", "13px", "14px", "15px", "16px"}
)

func viewAppearance(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	theme.EnsureSystemFontsLoaded(func() {
		hub.RunUI(func() {})
	})
	allFonts, monoFonts, ready := theme.SystemFonts()

	modeIdx := 0
	for i, v := range themeModeValues {
		if v == st.Prefs.Theme {
			modeIdx = i
			break
		}
	}

	group(c, pal, "主题", nil, []func(){
		func() {
			row(c, "row-theme", "外观模式", "控制界面浅色、深色或跟随系统", func() {
				idx := modeIdx
				c.Key("pref-theme")
				if ui.Segmented(c, &idx, themeModeLabels...).Changed() {
					next := themeModeValues[idx]
					st.Prefs.Theme = next
					hub.ThemeOverride = session.ThemeOverrideFor(next)
					st.PatchPreferences(hub, map[string]any{"theme": next})
				}
			})
		},
	}, "")

	uiSize := normalizeSize(st.Prefs.UISize, 12, 16, 14)
	codeSize := normalizeSize(st.Prefs.CodeSize, 10, 16, 13)
	uiSizeLabel := fmt.Sprintf("%dpx", uiSize)
	codeSizeLabel := fmt.Sprintf("%dpx", codeSize)

	group(c, pal, "字体与字号", nil, []func(){
		func() {
			commitUIFont := func(val string) {
				st.Prefs.UIFont = val
				st.UIFontInput = val
				hub.Prefs.UIFont = val
				st.PatchPreferences(hub, map[string]any{"uiFont": val})
			}
			rowWithReset(c, pal, "row-ui-font", "界面字体", "应用到侧栏、对话正文与设置控件，支持筛选或手填本机字体名", st.Prefs.UIFont != "", func() {
				commitUIFont("")
			}, func() {
				viewFontCombobox(c, pal, "pref-ui-font", "搜索或输入界面字体", &st.UIFontInput, st.Prefs.UIFont, allFonts, allFonts, ready, commitUIFont)
			})
		},
		func() {
			commitUISize := func(px int) {
				if px == st.Prefs.UISize {
					return
				}
				st.Prefs.UISize = px
				hub.Prefs.UISize = px
				st.PatchPreferences(hub, map[string]any{"uiSize": px})
			}
			rowWithReset(c, pal, "row-ui-size", "界面字号", "调整界面基准字号与正文阅读大小", uiSize != 14, func() {
				commitUISize(14)
			}, func() {
				sel := uiSizeLabel
				c.Key("pref-ui-size")
				if ui.Select(c, &sel, uiSizeOptions).Width(220).Changed() {
					commitUISize(parsePx(sel, 14))
				}
			})
		},
		func() {
			commitCodeFont := func(val string) {
				st.Prefs.CodeFont = val
				st.CodeFontInput = val
				hub.Prefs.CodeFont = val
				st.PatchPreferences(hub, map[string]any{"codeFont": val})
			}
			rowWithReset(c, pal, "row-code-font", "代码字体", "用于 Markdown 代码块、行内代码与工具输出", st.Prefs.CodeFont != "", func() {
				commitCodeFont("")
			}, func() {
				viewFontCombobox(c, pal, "pref-code-font", "搜索或输入等宽字体", &st.CodeFontInput, st.Prefs.CodeFont, monoFonts, allFonts, ready, commitCodeFont)
			})
		},
		func() {
			commitCodeSize := func(px int) {
				if px == st.Prefs.CodeSize {
					return
				}
				st.Prefs.CodeSize = px
				hub.Prefs.CodeSize = px
				st.PatchPreferences(hub, map[string]any{"codeSize": px})
			}
			rowWithReset(c, pal, "row-code-size", "代码字号", "调整代码块与命令输出的字号", codeSize != 13, func() {
				commitCodeSize(13)
			}, func() {
				sel := codeSizeLabel
				c.Key("pref-code-size")
				if ui.Select(c, &sel, codeSizeOptions).Width(220).Changed() {
					commitCodeSize(parsePx(sel, 13))
				}
			})
		},
	}, "")

	viewAppearancePreview(c, pal, st)
}

func viewFontCombobox(
	c *ui.Context,
	pal theme.Palette,
	key string,
	placeholder string,
	input *string,
	current string,
	primary []string,
	fallback []string,
	ready bool,
	onCommit func(string),
) {
	t := c.Theme()
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		c.Key(key)
		cb := ui.ComboboxBase(c, input)
		cb.Input.Width(220).Padding(6, 10).Radius(t.Radius).
			Background(t.Surface).Border(1, t.Border).
			Placeholder(placeholder).Label(placeholder)
		if current != "" {
			cb.Input.Font(current)
		}

		query := strings.TrimSpace(*input)
		filtering := cb.Filtering() && query != ""
		pool := primary
		if filtering && len(fallback) > 0 {
			pool = fallback
		}
		matches := filterFonts(pool, query, filtering)

		cb.Popup(func(panel ui.Element) {
			panel.Width(240).Padding(4).Radius(10).
				Background(pal.SurfaceCard).Border(1, t.Border).
				Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.24)).Clip()
			ui.Scroll(c).MaxHeight(250).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					if !filtering {
						def := cb.Item(fontDefaultOption).FillWidth().Padding(6, 10).Radius(6).AlignItems(ui.Center)
						if def.Highlighted() {
							def.Background(pal.SelectedBg)
						}
						def.Children(func() {
							ui.Text(c, fontDefaultOption).FontSize(13).TextColor(t.TextMuted).Grow(1)
							if current == "" {
								theme.Glyph(c, "check", 14, t.Accent)
							}
						})
					}
					for _, name := range matches {
						item := cb.Item(name).FillWidth().Padding(6, 10).Radius(6).AlignItems(ui.Center)
						if item.Highlighted() {
							item.Background(pal.SelectedBg)
						}
						item.Children(func() {
							ui.Text(c, name).Font(name).FontSize(13).MaxLines(1).Grow(1)
							if name == current {
								theme.Glyph(c, "check", 14, t.Accent)
							}
						})
					}
					if len(matches) == 0 {
						msg := "正在读取本机字体…"
						if ready {
							msg = "无匹配项，按 Enter 直接使用该名称"
						}
						ui.Text(c, msg).FontSize(12).TextColor(t.TextMuted).Padding(8, 10)
					}
				})
			})
		})

		if chosen, ok := cb.Chosen(); ok {
			if chosen == fontDefaultOption {
				onCommit("")
			} else {
				onCommit(chosen)
			}
		} else if cb.Input.Submitted() {
			if query != current {
				onCommit(query)
			}
			cb.SetOpen(false)
		}
	})
}

func filterFonts(list []string, query string, filtering bool) []string {
	if !filtering || query == "" {
		if len(list) > 80 {
			return list[:80]
		}
		return list
	}
	q := strings.ToLower(query)
	var starts, contains []string
	for _, f := range list {
		lf := strings.ToLower(f)
		if strings.HasPrefix(lf, q) {
			starts = append(starts, f)
		} else if strings.Contains(lf, q) {
			contains = append(contains, f)
		}
		if len(starts)+len(contains) >= 80 {
			break
		}
	}
	return append(starts, contains...)
}

func viewAppearancePreview(c *ui.Context, pal theme.Palette, st *State) {
	t := c.Theme()
	uiFontName := st.Prefs.UIFont
	if uiFontName == "" {
		uiFontName = fontDefaultOption
	}
	codeFontName := st.Prefs.CodeFont
	if codeFontName == "" {
		codeFontName = fontDefaultOption
	}
	uiPx := float32(normalizeSize(st.Prefs.UISize, 12, 16, 14))
	codePx := float32(normalizeSize(st.Prefs.CodeSize, 10, 16, 13))

	ui.Column(c).Key("appearance-preview-section").FillWidth().Gap(10).Children(func() {
		ui.Row(c).FillWidth().MinHeight(26).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "效果预览").FontSize(13).FontWeight(500).TextColor(t.TextMuted)
			ui.Spacer(c)
			ui.Text(c, fmt.Sprintf("界面 %s %dpx · 代码 %s %dpx", uiFontName, int(uiPx), codeFontName, int(codePx))).
				FontSize(11.5).TextColor(t.TextMuted)
		})
		ui.Column(c).Key("appearance-preview-card").FillWidth().Padding(18).Gap(14).Radius(10).
			Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, "对话排版与界面文字预览").Font(pal.UIFont).FontSize(uiPx + 1.5).FontWeight(600)
				ui.Spacer(c)
				ui.Box(c).Padding(2, 8).Radius(999).Background(pal.SelectedBg).Children(func() {
					ui.Text(c, "实时生效").Font(pal.UIFont).FontSize(max(11, uiPx-2)).FontWeight(500).TextColor(t.Accent)
				})
			})
			ui.Text(c, "The quick brown fox jumps over 0123456789. 调整上方主题、界面字体与字号，此处即时反映实际阅读观感与中英文混排密度。").
				Font(pal.UIFont).FontSize(uiPx).TextColor(t.Text)
			ui.Text(c, "次要说明文字与时间戳样式 · Updated 2m ago").
				Font(pal.UIFont).FontSize(max(11, uiPx-1.5)).TextColor(t.TextMuted)

			ui.Column(c).FillWidth().Padding(12, 14).Gap(4).Radius(8).
				Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Children(func() {
				ui.Text(c, "func applyTheme(uiPx, codePx int) Palette {").Font(pal.MonoFont()).FontSize(codePx).TextColor(t.Text)
				ui.Text(c, "    return BuildPalette(dark, FontPrefs{UISize: uiPx, CodeSize: codePx})").Font(pal.MonoFont()).FontSize(codePx).TextColor(pal.Cyan)
				ui.Text(c, "}").Font(pal.MonoFont()).FontSize(codePx).TextColor(t.Text)
			})
		})
	})
}

func normalizeSize(v, minV, maxV, fallback int) int {
	if v < minV || v > maxV {
		return fallback
	}
	return v
}

func parsePx(s string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(s), "px"))
	if err != nil {
		return fallback
	}
	return n
}
