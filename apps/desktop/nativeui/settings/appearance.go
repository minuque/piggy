package settings

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

const (
	fontDefaultOption   = "系统默认"
	mdFontFollowOption  = "跟随界面字体"
)

var (
	themeModeValues       = []string{"auto", "light", "dark"}
	themeModeLabels       = []string{"跟随系统", "浅色", "深色"}
	uiSizeOptions         = []string{"12px", "13px", "14px", "15px", "16px"}
	markdownSizeOptions   = []string{"12px", "13px", "14px", "15px", "16px", "17px", "18px", "19px", "20px"}
	markdownLHOptions     = []string{"1.2", "1.3", "1.4", "1.5", "1.6", "1.7", "1.8", "1.9", "2.0"}
	codeSizeOptions       = []string{"10px", "11px", "12px", "13px", "14px", "15px", "16px"}
)

func viewAppearance(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	theme.EnsureSystemFontsLoaded(func() {
		hub.RunUI(func() {
			st.FontsRev.Update(func(v uint64) uint64 { return v + 1 })
		})
	})

	modeIdx := ui.NewSignal(max(0, slices.Index(themeModeValues, st.Prefs.Theme)))
	chatWidthSig := ui.NewSignal(float64(session.NormalizeChatWidth(st.Prefs.ChatWidth)))
	uiSizeSel := ui.NewSignal(fmt.Sprintf("%dpx", normalizeSize(st.Prefs.UISize, 12, 16, 14)))
	mdSizeSel := ui.NewSignal(fmt.Sprintf("%dpx", normalizeSize(st.Prefs.MarkdownSize, 12, 20, 14)))
	mdLHSel := ui.NewSignal(formatLineHeight(st.Prefs.MarkdownLineHeight))
	codeSizeSel := ui.NewSignal(fmt.Sprintf("%dpx", normalizeSize(st.Prefs.CodeSize, 10, 16, 13)))
	ui.Watch(st.PrefsRev.Get, func(_, _ uint64) {
		p := st.PrefsSig.Peek()
		if idx := slices.Index(themeModeValues, p.Theme); idx >= 0 {
			modeIdx.Set(idx)
		}
		chatWidthSig.Set(float64(session.NormalizeChatWidth(p.ChatWidth)))
		uiSizeSel.Set(fmt.Sprintf("%dpx", normalizeSize(p.UISize, 12, 16, 14)))
		mdSizeSel.Set(fmt.Sprintf("%dpx", normalizeSize(p.MarkdownSize, 12, 20, 14)))
		mdLHSel.Set(formatLineHeight(p.MarkdownLineHeight))
		codeSizeSel.Set(fmt.Sprintf("%dpx", normalizeSize(p.CodeSize, 10, 16, 13)))
	})

	group("主题与布局", nil, []func(){
		func() {
			row("row-theme", "外观模式", "控制界面浅色、深色或跟随系统", func() {
				ui.Segmented(modeIdx, themeModeLabels...).Key("pref-theme").OnChange(func() {
					idx := modeIdx.Peek()
					if idx >= 0 && idx < len(themeModeValues) {
						next := themeModeValues[idx]
						st.Prefs.Theme = next
						hub.Prefs.Theme = next
						hub.ThemeOverride = session.ThemeOverrideFor(next)
						if act.OnThemePref != nil {
							act.OnThemePref()
						}
						st.PatchPreferences(hub, map[string]any{"theme": next})
					}
				})
			})
		},
		func() {
			commitChatWidth := func(pct int) {
				pct = session.NormalizeChatWidth(pct)
				chatWidthSig.Set(float64(pct))
				if pct == st.Prefs.ChatWidth {
					return
				}
				st.Prefs.ChatWidth = pct
				st.PrefsSig.Set(st.Prefs)
				hub.Prefs.ChatWidth = pct
				if act.OnThemePref != nil {
					act.OnThemePref()
				}
				st.PatchPreferences(hub, map[string]any{"chatWidth": pct})
			}
			rowWithReset("row-chat-width", "正文宽度", "滑块动态调整对话正文与输入区占主内容区的宽度比例",
				func() bool { return session.NormalizeChatWidth(st.PrefsSig.Get().ChatWidth) != 50 },
				func() { commitChatWidth(50) },
				func() {
					ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
						ui.StepSlider(chatWidthSig, 40, 100, 5).Key("pref-chat-width").Label("正文宽度").Style(style.Width(172)).OnChange(func() {
							commitChatWidth(int(math.Round(chatWidthSig.Peek())))
						})
						ui.Text(func() string {
							return fmt.Sprintf("%d%%", int(math.Round(chatWidthSig.Get())))
						}).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Width(38))
					})
				},
			)
		},
	}, "")

	group("字体与字号", nil, []func(){
		func() {
			commitUIFont := func(val string) {
				st.Prefs.UIFont = val
				st.PrefsSig.Set(st.Prefs)
				st.UIFontInput.Set(val)
				hub.Prefs.UIFont = val
				if act.OnThemePref != nil {
					act.OnThemePref()
				}
				st.PatchPreferences(hub, map[string]any{"uiFont": val})
			}
			rowWithReset("row-ui-font", "界面字体", "应用到侧栏、顶栏与设置等界面控件，支持筛选或手填本机字体名",
				func() bool { return st.PrefsSig.Get().UIFont != "" },
				func() { commitUIFont("") },
				func() {
					viewFontCombobox(st, "pref-ui-font", "搜索或输入界面字体", fontDefaultOption, st.UIFontInput,
						func() string { return st.PrefsSig.Get().UIFont },
						false, commitUIFont)
				},
			)
		},
		func() {
			commitUISize := func(px int) {
				if px == st.Prefs.UISize {
					return
				}
				st.Prefs.UISize = px
				st.PrefsSig.Set(st.Prefs)
				hub.Prefs.UISize = px
				if act.OnThemePref != nil {
					act.OnThemePref()
				}
				st.PatchPreferences(hub, map[string]any{"uiSize": px})
			}
			rowWithReset("row-ui-size", "界面字号", "调整侧栏、顶栏与控件基准字号",
				func() bool { return normalizeSize(st.PrefsSig.Get().UISize, 12, 16, 14) != 14 },
				func() { commitUISize(14) },
				func() {
					ui.Select(uiSizeSel, uiSizeOptions).Key("pref-ui-size").Style(style.Width(220)).OnChange(func() {
						commitUISize(parsePx(uiSizeSel.Peek(), 14))
					})
				},
			)
		},
		func() {
			commitMarkdownFont := func(val string) {
				st.Prefs.MarkdownFont = val
				st.PrefsSig.Set(st.Prefs)
				st.MarkdownFontInput.Set(val)
				hub.Prefs.MarkdownFont = val
				if act.OnThemePref != nil {
					act.OnThemePref()
				}
				st.PatchPreferences(hub, map[string]any{"markdownFont": val})
			}
			rowWithReset("row-md-font", "Markdown 正文字体", "单独设置对话 Markdown 正文字体，留空则跟随界面字体",
				func() bool { return st.PrefsSig.Get().MarkdownFont != "" },
				func() { commitMarkdownFont("") },
				func() {
					viewFontCombobox(st, "pref-md-font", "搜索或输入正文字体", mdFontFollowOption, st.MarkdownFontInput,
						func() string { return st.PrefsSig.Get().MarkdownFont },
						false, commitMarkdownFont)
				},
			)
		},
		func() {
			commitMarkdownSize := func(px int) {
				if px == st.Prefs.MarkdownSize {
					return
				}
				st.Prefs.MarkdownSize = px
				st.PrefsSig.Set(st.Prefs)
				hub.Prefs.MarkdownSize = px
				if act.OnThemePref != nil {
					act.OnThemePref()
				}
				st.PatchPreferences(hub, map[string]any{"markdownSize": px})
			}
			rowWithReset("row-md-size", "Markdown 正文字号", "独立调整对话 Markdown 正文的阅读字号",
				func() bool { return normalizeSize(st.PrefsSig.Get().MarkdownSize, 12, 20, 14) != 14 },
				func() { commitMarkdownSize(14) },
				func() {
					ui.Select(mdSizeSel, markdownSizeOptions).Key("pref-md-size").Style(style.Width(220)).OnChange(func() {
						commitMarkdownSize(parsePx(mdSizeSel.Peek(), 14))
					})
				},
			)
		},
		func() {
			commitMarkdownLH := func(lh float64) {
				lh = session.NormalizeMarkdownLineHeight(lh)
				if lh == st.Prefs.MarkdownLineHeight {
					return
				}
				st.Prefs.MarkdownLineHeight = lh
				st.PrefsSig.Set(st.Prefs)
				hub.Prefs.MarkdownLineHeight = lh
				if act.OnThemePref != nil {
					act.OnThemePref()
				}
				st.PatchPreferences(hub, map[string]any{"markdownLineHeight": lh})
			}
			rowWithReset("row-md-line-height", "Markdown 正文行高", "调整对话 Markdown 正文段落行距倍数",
				func() bool { return session.NormalizeMarkdownLineHeight(st.PrefsSig.Get().MarkdownLineHeight) != 1.5 },
				func() { commitMarkdownLH(1.5) },
				func() {
					ui.Select(mdLHSel, markdownLHOptions).Key("pref-md-line-height").Style(style.Width(220)).OnChange(func() {
						commitMarkdownLH(parseFloat(mdLHSel.Peek(), 1.5))
					})
				},
			)
		},
		func() {
			commitCodeFont := func(val string) {
				st.Prefs.CodeFont = val
				st.PrefsSig.Set(st.Prefs)
				st.CodeFontInput.Set(val)
				hub.Prefs.CodeFont = val
				if act.OnThemePref != nil {
					act.OnThemePref()
				}
				st.PatchPreferences(hub, map[string]any{"codeFont": val})
			}
			rowWithReset("row-code-font", "代码字体", "用于工具汇总与调用行、Markdown 正文代码块",
				func() bool { return st.PrefsSig.Get().CodeFont != "" },
				func() { commitCodeFont("") },
				func() {
					viewFontCombobox(st, "pref-code-font", "搜索或输入等宽字体", fontDefaultOption, st.CodeFontInput,
						func() string { return st.PrefsSig.Get().CodeFont },
						true, commitCodeFont)
				},
			)
		},
		func() {
			commitCodeSize := func(px int) {
				if px == st.Prefs.CodeSize {
					return
				}
				st.Prefs.CodeSize = px
				st.PrefsSig.Set(st.Prefs)
				hub.Prefs.CodeSize = px
				if act.OnThemePref != nil {
					act.OnThemePref()
				}
				st.PatchPreferences(hub, map[string]any{"codeSize": px})
			}
			rowWithReset("row-code-size", "代码字号", "调整工具汇总与调用行、Markdown 代码块的字号",
				func() bool { return normalizeSize(st.PrefsSig.Get().CodeSize, 10, 16, 13) != 13 },
				func() { commitCodeSize(13) },
				func() {
					ui.Select(codeSizeSel, codeSizeOptions).Key("pref-code-size").Style(style.Width(220)).OnChange(func() {
						commitCodeSize(parsePx(codeSizeSel.Peek(), 13))
					})
				},
			)
		},
	}, "")

	viewAppearancePreview(ts, st)
}

func viewFontCombobox(
	st *State,
	key string,
	placeholder string,
	defaultLabel string,
	input *ui.Signal[string],
	currentFn func() string,
	preferMono bool,
	onCommit func(string),
) {
	c := ui.Current()
	ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
		cb := ui.ComboboxBase(input)
		cb.Input.
			Placeholder(placeholder).
			OnSubmit(func() {
				q := strings.TrimSpace(input.Peek())
				if q != currentFn() {
					onCommit(q)
				}
				cb.Close()
			}).
			Key(key).
			Label(placeholder).
			Style(
				style.Width(220),
				style.Padding(6, 10),
				style.Radius(func() float32 { return c.Theme().Radius }),
				style.Background(style.Palette.Surface),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Font(currentFn),
			)

		cb.Popup(func(panel ui.Element) {
			panel.Style(
				style.Width(240),
				style.Padding(4),
				style.Radius(10),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: style.RGBA(0, 0, 0, 0.24)}),
				style.Overflow(style.Clip),
			)
			ui.ScrollView().Style(style.MaxHeight(250), style.Width(style.Fill)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
					ui.Dynamic(func() {
						st.FontsRev.Get()
						allFonts, monoFonts, ready := theme.SystemFonts()
						query := strings.TrimSpace(cb.Filter())
						filtering := cb.Filtering() && query != ""
						pool := allFonts
						if preferMono && !filtering {
							pool = monoFonts
						}
						matches := filterFonts(pool, query, filtering)
						cur := currentFn()

						if !filtering {
							def := cb.Item(defaultLabel).Style(
								style.Width(style.Fill),
								style.Padding(6, 10),
								style.Radius(6),
								style.Align(style.Center),
								style.Checked(style.Background(theme.SelectedBg)),
								style.Hover(style.Background(theme.HoverBg)),
							).OnClick(func() {
								onCommit("")
							})
							def.Children(func() {
								ui.Text(defaultLabel).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted), style.Grow(1))
								if cur == "" {
									theme.Glyph("check", 14, style.Palette.Accent)
								}
							})
						}
						for _, name := range matches {
							n := name
							item := cb.Item(n).Style(
								style.Width(style.Fill),
								style.Padding(6, 10),
								style.Radius(6),
								style.Align(style.Center),
								style.Checked(style.Background(theme.SelectedBg)),
								style.Hover(style.Background(theme.HoverBg)),
							).OnClick(func() {
								onCommit(n)
							})
							item.Children(func() {
								ui.Text(n).Style(style.Font(n), style.FontSize(13), style.MaxLines(1), style.Grow(1))
								if n == cur {
									theme.Glyph("check", 14, style.Palette.Accent)
								}
							})
						}
						if len(matches) == 0 {
							msg := "正在读取本机字体…"
							if ready {
								msg = "无匹配项，按 Enter 直接使用该名称"
							}
							ui.Text(msg).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Padding(8, 10))
						}
					})
				})
			})
		})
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

func viewAppearancePreview(ts *theme.ThemeState, st *State) {
	ui.Column().Key("appearance-preview-section").Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinHeight(26), style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Text("效果预览").Style(style.FontSize(13), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
			ui.Spacer()
			ui.Text(func() string {
				p := st.PrefsSig.Get()
				mdFontName := p.MarkdownFont
				if mdFontName == "" {
					mdFontName = mdFontFollowOption
				}
				codeFontName := p.CodeFont
				if codeFontName == "" {
					codeFontName = fontDefaultOption
				}
				mdPx := normalizeSize(p.MarkdownSize, 12, 20, 14)
				mdLH := formatLineHeight(p.MarkdownLineHeight)
				codePx := normalizeSize(p.CodeSize, 10, 16, 13)
				widthPct := session.NormalizeChatWidth(p.ChatWidth)
				return fmt.Sprintf("正文 %s %dpx/%s · 代码 %s %dpx · 宽度 %d%%", mdFontName, mdPx, mdLH, codeFontName, codePx, widthPct)
			}).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
		})
		ui.Column().Key("appearance-preview-card").Style(
			style.Width(style.Fill),
			style.Padding(18),
			style.Gap(14),
			style.Radius(10),
			style.Background(theme.SurfaceCard),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
		).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10)).Children(func() {
				ui.Text("对话排版与界面文字预览").Style(
					style.Font(ts.UIFont),
					style.FontSize(func() float32 { return ts.UISize.Get() + 1.5 }),
					style.FontWeight(600),
				)
				ui.Spacer()
				ui.Box().Style(style.Padding(2, 8), style.Radius(999), style.Background(theme.SelectedBg)).Children(func() {
					ui.Text("实时生效").Style(
						style.Font(ts.UIFont),
						style.FontSize(func() float32 { return max(11, ts.UISize.Get()-2) }),
						style.FontWeight(500),
						style.TextColor(style.Palette.Accent),
					)
				})
			})
			ui.Text("The quick brown fox jumps over 0123456789. 调整上方 Markdown 正文字体、字号与行高，此处即时反映实际阅读观感与中英文混排密度。").
				Style(style.Font(ts.BodyFont), style.FontSize(ts.MarkdownSize), style.LineHeight(ts.MarkdownLineHeight), style.TextColor(style.Palette.Text))
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Text("运行 2 条命令，编辑 1 个文件").Style(style.Font(ts.MonoFont), style.FontSize(ts.CodeSize), style.TextColor(style.Palette.TextMuted))
				ui.Box().Style(style.Padding(1, 5), style.Radius(4), style.Background(theme.SuccessSubtle)).Children(func() {
					ui.Text("+12").Style(style.Font(ts.MonoFont), style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1.5) }), style.FontWeight(500), style.TextColor(style.Palette.Success))
				})
				ui.Box().Style(style.Padding(1, 5), style.Radius(4), style.Background(theme.DangerSubtle)).Children(func() {
					ui.Text("-4").Style(style.Font(ts.MonoFont), style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1.5) }), style.FontWeight(500), style.TextColor(theme.DangerSolid))
				})
				ui.Text("3s").Style(style.Font(ts.MonoFont), style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-0.5) }), style.TextColor(style.Palette.TextMuted))
			})

			ui.Column().Style(
				style.Width(style.Fill),
				style.Padding(12, 14),
				style.Gap(4),
				style.Radius(8),
				style.Background(theme.CodeSurfaceBg),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Text("func applyTheme(uiPx, codePx int) *ui.Theme {").Style(style.Font(ts.MonoFont), style.FontSize(ts.CodeSize), style.TextColor(style.Palette.Text))
				ui.Text("    return BuildTheme(dark, FontPrefs{UISize: uiPx, CodeSize: codePx})").Style(style.Font(ts.MonoFont), style.FontSize(ts.CodeSize), style.TextColor(theme.Cyan))
				ui.Text("}").Style(style.Font(ts.MonoFont), style.FontSize(ts.CodeSize), style.TextColor(style.Palette.Text))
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

func formatLineHeight(v float64) string {
	return fmt.Sprintf("%.1f", session.NormalizeMarkdownLineHeight(v))
}

func parseFloat(s string, fallback float64) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return fallback
	}
	return session.NormalizeMarkdownLineHeight(v)
}
