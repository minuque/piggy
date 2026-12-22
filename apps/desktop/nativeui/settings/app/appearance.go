package app

import (
	"fmt"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	themeModeValues     = []string{"auto", "light", "dark"}
	sidebarModeValues   = []string{"folders", "inbox"}
	uiSizeOptions       = []string{"12px", "13px", "14px", "15px", "16px"}
	markdownSizeOptions = []string{"12px", "13px", "14px", "15px", "16px", "17px", "18px", "19px", "20px"}
	markdownLHOptions   = []string{"1.2", "1.3", "1.4", "1.5", "1.6", "1.7", "1.8", "1.9", "2.0"}
	codeSizeOptions     = []string{"10px", "11px", "12px", "13px", "14px", "15px", "16px"}
)

func viewAppearance(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	theme.EnsureSystemFontsLoaded(func() {
		hub.RunUI(func() {
			st.FontsRev.Update(func(v uint64) uint64 { return v + 1 })
		})
	})

	def := session.DefaultPreferences()
	modeIdx := ui.NewSignal(max(0, slices.Index(themeModeValues, st.Prefs.Theme)))
	chatWidthSig := ui.NewSignal(chatMaxWidthSlider(st.Prefs.ChatMaxWidth))
	uiSizeSel := ui.NewSignal(fmt.Sprintf("%dpx", normalizeSize(st.Prefs.UISize, 12, 16, def.UISize)))
	mdSizeSel := ui.NewSignal(fmt.Sprintf("%dpx", normalizeSize(st.Prefs.MarkdownSize, 12, 20, def.MarkdownSize)))
	mdLHSel := ui.NewSignal(formatLineHeight(st.Prefs.MarkdownLineHeight))
	codeSizeSel := ui.NewSignal(fmt.Sprintf("%dpx", normalizeSize(st.Prefs.CodeSize, 10, 16, def.CodeSize)))
	glass := ui.NewSignal(st.Prefs.Glass)
	richText := ui.NewSignal(st.Prefs.ComposerRichText)
	sidebarModeIdx := ui.NewSignal(max(0, slices.Index(sidebarModeValues, st.Prefs.SidebarMode)))
	sidebarWorkingSig := ui.NewSignal(st.Prefs.SidebarWorkingShelf)
	ui.Watch(st.PrefsRev.Get, func(_, _ uint64) {
		p := st.PrefsSig.Peek()
		if idx := slices.Index(themeModeValues, p.Theme); idx >= 0 {
			modeIdx.Set(idx)
		}
		chatWidthSig.Set(chatMaxWidthSlider(p.ChatMaxWidth))
		uiSizeSel.Set(fmt.Sprintf("%dpx", normalizeSize(p.UISize, 12, 16, def.UISize)))
		mdSizeSel.Set(fmt.Sprintf("%dpx", normalizeSize(p.MarkdownSize, 12, 20, def.MarkdownSize)))
		mdLHSel.Set(formatLineHeight(p.MarkdownLineHeight))
		codeSizeSel.Set(fmt.Sprintf("%dpx", normalizeSize(p.CodeSize, 10, 16, def.CodeSize)))
		glass.Set(p.Glass)
		richText.Set(p.ComposerRichText)
		if idx := slices.Index(sidebarModeValues, p.SidebarMode); idx >= 0 {
			sidebarModeIdx.Set(idx)
		}
		sidebarWorkingSig.Set(p.SidebarWorkingShelf)
	})

	shared.Group(locales.AppearanceThemeLayout(), nil, []func(){
		func() {
			shared.Row("row-theme", locales.AppearanceMode(), locales.AppearanceModeDesc(), func() {
				ui.Segmented(modeIdx, locales.ThemeSystem(), locales.ThemeLight(), locales.ThemeDark()).Key("pref-theme").OnChange(func() {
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
			shared.Row("row-glass", locales.AppearanceGlass(), locales.AppearanceGlassDesc(), func() {
				ui.Switch(glass, "").Key("pref-glass").Label(locales.AppearanceGlass()).OnChange(func() {
					v := glass.Peek()
					st.Prefs.Glass = v
					st.PrefsSig.Set(st.Prefs)
					hub.Prefs.Glass = v
					if act.OnThemePref != nil {
						act.OnThemePref()
					}
					st.PatchPreferences(hub, map[string]any{"glass": v})
				})
			})
		},
	}, "")

	shared.Group(locales.WorkspaceChat(), nil, []func(){
		func() {
			shared.Row("row-sidebar-mode", locales.AppearanceSidebarMode(), locales.AppearanceSidebarModeDesc(), func() {
				ui.Segmented(sidebarModeIdx, locales.SidebarModeFolders(), locales.SidebarModeInbox()).Key("pref-sidebar-mode").OnChange(func() {
					idx := sidebarModeIdx.Peek()
					if idx >= 0 && idx < len(sidebarModeValues) {
						next := sidebarModeValues[idx]
						st.Prefs.SidebarMode = next
						st.PrefsSig.Set(st.Prefs)
						hub.Prefs.SidebarMode = next
						if act.OnSidebarPref != nil {
							act.OnSidebarPref()
						}
						st.PatchPreferences(hub, map[string]any{"sidebarMode": next})
					}
				})
			})
		},
		func() {
			shared.Row("row-sidebar-working", locales.AppearanceSidebarWorking(), locales.AppearanceSidebarWorkingDesc(), func() {
				ui.Switch(sidebarWorkingSig, "").
					Key("pref-sidebar-working").
					Label(locales.AppearanceSidebarWorking()).
					Disabled(func() bool { return st.PrefsSig.Get().SidebarMode != "inbox" }).
					OnChange(func() {
						v := sidebarWorkingSig.Peek()
						st.Prefs.SidebarWorkingShelf = v
						st.PrefsSig.Set(st.Prefs)
						hub.Prefs.SidebarWorkingShelf = v
						if act.OnSidebarPref != nil {
							act.OnSidebarPref()
						}
						st.PatchPreferences(hub, map[string]any{"sidebarWorkingShelf": v})
					})
			})
		},
		func() {
			shared.Row("row-composer-rich-text", locales.GeneralComposerRichText(), locales.GeneralComposerRichTextDesc(), func() {
				ui.Switch(richText, "").Key("pref-composer-rich-text").Label(locales.GeneralComposerRichText()).OnChange(func() {
					v := richText.Peek()
					st.Prefs.ComposerRichText = v
					st.PatchPreferences(hub, map[string]any{"composerRichText": v})
				})
			})
		},
		func() {
			commitChatWidth := func(width int) {
				width = session.NormalizeChatMaxWidth(width)
				chatWidthSig.Set(chatMaxWidthSlider(width))
				if width == st.Prefs.ChatMaxWidth {
					return
				}
				st.Prefs.ChatMaxWidth = width
				st.PrefsSig.Set(st.Prefs)
				hub.Prefs.ChatMaxWidth = width
				if act.OnThemePref != nil {
					act.OnThemePref()
				}
				st.PatchPreferences(hub, map[string]any{"chatMaxWidth": width})
			}
			shared.RowWithReset("row-chat-width", locales.AppearanceChatWidth(), locales.AppearanceChatWidthDesc(),
				func() bool { return session.NormalizeChatMaxWidth(st.PrefsSig.Get().ChatMaxWidth) != def.ChatMaxWidth },
				func() { commitChatWidth(def.ChatMaxWidth) },
				func() {
					ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
						ui.StepSlider(chatWidthSig, session.ChatMaxWidthMin, session.ChatMaxWidthMax+session.ChatMaxWidthStep, session.ChatMaxWidthStep).Key("pref-chat-width").Label(locales.AppearanceChatWidth()).Style(style.Width(172)).OnChange(func() {
							commitChatWidth(chatMaxWidthOfSlider(chatWidthSig.Peek()))
						})
						ui.Text(func() string {
							if w := chatMaxWidthOfSlider(chatWidthSig.Get()); w > 0 {
								return fmt.Sprintf("%dpx", w)
							}
							return locales.AppearanceChatWidthUnlimited()
						}).Style(theme.Text(theme.TextMD), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.Width(52))
					})
				},
			)
		},
	}, "")

	shared.Group(locales.AppearanceFonts(), nil, []func(){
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
			shared.RowWithReset("row-ui-font", locales.AppearanceUIFont(), locales.AppearanceUIFontDesc(),
				func() bool { return st.PrefsSig.Get().UIFont != def.UIFont },
				func() { commitUIFont(def.UIFont) },
				func() {
					viewFontCombobox(st, "pref-ui-font", locales.AppearanceUIFontSearch(), locales.FontSystemDefault(), st.UIFontInput,
						func() string { return st.PrefsSig.Get().UIFont },
						commitUIFont)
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
			shared.RowWithReset("row-ui-size", locales.AppearanceUISize(), locales.AppearanceUISizeDesc(),
				func() bool { return normalizeSize(st.PrefsSig.Get().UISize, 12, 16, def.UISize) != def.UISize },
				func() { commitUISize(def.UISize) },
				func() {
					ui.Select(uiSizeSel, uiSizeOptions).Key("pref-ui-size").Style(style.Width(220)).OnChange(func() {
						commitUISize(parsePx(uiSizeSel.Peek(), def.UISize))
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
			shared.RowWithReset("row-md-font", locales.AppearanceMdFont(), locales.AppearanceMdFontDesc(),
				func() bool { return st.PrefsSig.Get().MarkdownFont != def.MarkdownFont },
				func() { commitMarkdownFont(def.MarkdownFont) },
				func() {
					viewFontCombobox(st, "pref-md-font", locales.AppearanceMdFontSearch(), locales.FontFollowUI(), st.MarkdownFontInput,
						func() string { return st.PrefsSig.Get().MarkdownFont },
						commitMarkdownFont)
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
			shared.RowWithReset("row-md-size", locales.AppearanceMdSize(), locales.AppearanceMdSizeDesc(),
				func() bool {
					return normalizeSize(st.PrefsSig.Get().MarkdownSize, 12, 20, def.MarkdownSize) != def.MarkdownSize
				},
				func() { commitMarkdownSize(def.MarkdownSize) },
				func() {
					ui.Select(mdSizeSel, markdownSizeOptions).Key("pref-md-size").Style(style.Width(220)).OnChange(func() {
						commitMarkdownSize(parsePx(mdSizeSel.Peek(), def.MarkdownSize))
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
			shared.RowWithReset("row-md-line-height", locales.AppearanceMdLineHeight(), locales.AppearanceMdLineHeightDesc(),
				func() bool {
					return session.NormalizeMarkdownLineHeight(st.PrefsSig.Get().MarkdownLineHeight) != def.MarkdownLineHeight
				},
				func() { commitMarkdownLH(def.MarkdownLineHeight) },
				func() {
					ui.Select(mdLHSel, markdownLHOptions).Key("pref-md-line-height").Style(style.Width(220)).OnChange(func() {
						commitMarkdownLH(parseFloat(mdLHSel.Peek(), def.MarkdownLineHeight))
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
			shared.RowWithReset("row-code-font", locales.AppearanceCodeFont(), locales.AppearanceCodeFontDesc(),
				func() bool { return st.PrefsSig.Get().CodeFont != def.CodeFont },
				func() { commitCodeFont(def.CodeFont) },
				func() {
					viewFontCombobox(st, "pref-code-font", locales.AppearanceCodeFontSearch(), locales.FontSystemDefault(), st.CodeFontInput,
						func() string { return st.PrefsSig.Get().CodeFont },
						commitCodeFont)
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
			shared.RowWithReset("row-code-size", locales.AppearanceCodeSize(), locales.AppearanceCodeSizeDesc(),
				func() bool { return normalizeSize(st.PrefsSig.Get().CodeSize, 10, 16, def.CodeSize) != def.CodeSize },
				func() { commitCodeSize(def.CodeSize) },
				func() {
					ui.Select(codeSizeSel, codeSizeOptions).Key("pref-code-size").Style(style.Width(220)).OnChange(func() {
						commitCodeSize(parsePx(codeSizeSel.Peek(), def.CodeSize))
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
	onCommit func(string),
) {
	c := ui.Current()
	ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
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
				style.Padding(theme.Space2, theme.Space3),
				style.Radius(func() float32 { return c.Theme().Radius }),
				style.Background(style.Palette.Surface),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Font(currentFn),
			)

		cb.Popup(func(panel ui.Element) {
			panel.Style(
				style.Width(240),
				style.Padding(theme.Space1),
				theme.PopoverSurface(),
				style.Overflow(style.Clip),
			)
			ui.ScrollView().Style(style.MaxHeight(250), style.Width(style.Fill)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceHalf)).Children(func() {
					ui.Dynamic(func() {
						st.FontsRev.Get()
						allFonts, ready := theme.SystemFonts()
						query := strings.TrimSpace(cb.Filter())
						filtering := cb.Filtering() && query != ""
						matches := filterFonts(allFonts, query, filtering)
						cur := currentFn()

						if !filtering {
							def := cb.Item(defaultLabel).Style(
								style.Width(style.Fill),
								style.Padding(theme.Space2, theme.Space3),
								style.Radius(theme.RadiusSM),
								style.Align(style.Center),
								style.Checked(style.Background(theme.SelectedBg)),
								style.Hover(style.Background(theme.HoverBg)),
							).OnClick(func() {
								onCommit("")
							})
							def.Children(func() {
								ui.Text(defaultLabel).Style(theme.Text(theme.TextMD), style.TextColor(style.Palette.TextMuted), style.Grow(1))
								if cur == "" {
									theme.Glyph("check", 14, style.Palette.Accent)
								}
							})
						}
						for _, name := range matches {
							n := name
							item := cb.Item(n).Style(
								style.Width(style.Fill),
								style.Padding(theme.Space2, theme.Space3),
								style.Radius(theme.RadiusSM),
								style.Align(style.Center),
								style.Checked(style.Background(theme.SelectedBg)),
								style.Hover(style.Background(theme.HoverBg)),
							).OnClick(func() {
								onCommit(n)
							})
							item.Children(func() {
								kit.CutTip(ui.Text(n).Style(style.Font(n), theme.Text(theme.TextMD), style.MaxLines(1), style.Grow(1)))
								if n == cur {
									theme.Glyph("check", 14, style.Palette.Accent)
								}
							})
						}
						if len(matches) == 0 {
							msg := locales.FontsLoading()
							if ready {
								if query != "" {
									msg = locales.EmptyFontsNoMatchQuery(query)
								} else {
									msg = locales.FontsNoMatch()
								}
							}
							kit.EmptyState(kit.EmptyStateSpec{
								Size:  kit.EmptyMenu,
								Kind:  kit.EmptyNoResults,
								Title: msg,
							})
						}
					})
				})
			})
		})
	})
}

func filterFonts(list []string, query string, filtering bool) []string {
	if !filtering || query == "" {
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
	}
	return append(starts, contains...)
}

func viewAppearancePreview(ts *theme.ThemeState, st *State) {
	ui.Column().Key("appearance-preview-section").Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinHeight(theme.ControlMD), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
			ui.Text(locales.AppearancePreview()).Style(theme.Text(theme.TextMD), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
		})
		ui.Column().Key("appearance-preview-card").Style(
			style.Width(style.Fill),
			style.Padding(theme.Space4),
			style.Gap(theme.Space3),
			style.Radius(theme.RadiusLG),
			style.Background(theme.SurfaceCard),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
		).Children(func() {
			ui.Text(locales.AppearancePreviewHeading()).Style(
				style.Font(ts.UIFont),
				style.FontSize(func() float32 { return ts.UISize.Get() + 1.5 }),
				style.FontWeight(600),
			)
			ui.Text(locales.AppearancePreviewBody()).
				Style(style.Font(ts.BodyFont), style.FontSize(ts.MarkdownSize), style.LineHeight(ts.MarkdownLineHeight), style.TextColor(style.Palette.Text))
			ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space2)).Children(func() {
				ui.Text(locales.AppearancePreviewTools()).Style(style.Font(ts.BodyFont), style.FontSize(ts.CodeSize), style.TextColor(style.Palette.TextMuted))
				ui.Box().Style(style.Padding(theme.SpaceHalf, theme.Space1), style.Radius(theme.RadiusXS), style.Background(theme.SuccessSubtle)).Children(func() {
					ui.Text("+12").Style(style.Font(ts.BodyFont), style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1.5) }), style.FontWeight(500), style.TextColor(style.Palette.Success))
				})
				ui.Box().Style(style.Padding(theme.SpaceHalf, theme.Space1), style.Radius(theme.RadiusXS), style.Background(theme.DangerSubtle)).Children(func() {
					ui.Text("-4").Style(style.Font(ts.BodyFont), style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1.5) }), style.FontWeight(500), style.TextColor(theme.DangerSolid))
				})
				ui.Text("3s").Style(style.Font(ts.BodyFont), style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-0.5) }), style.TextColor(style.Palette.TextMuted))
			})

			ui.Column().Style(
				style.Width(style.Fill),
				style.Padding(theme.Space3, theme.Space4),
				style.Gap(theme.Space1),
				style.Radius(theme.RadiusMD),
				style.Background(theme.CodeSurfaceBg),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Text("func applyTheme(uiPx, codePx int) *ui.Theme {").Style(style.Font(ts.MonoFont), style.FontSize(ts.CodeSize), style.LineHeight(theme.CodeLineHeight), style.TextColor(style.Palette.Text))
				ui.Text("    return BuildTheme(dark, FontPrefs{UISize: uiPx, CodeSize: codePx})").Style(style.Font(ts.MonoFont), style.FontSize(ts.CodeSize), style.LineHeight(theme.CodeLineHeight), style.TextColor(theme.Cyan))
				ui.Text("}").Style(style.Font(ts.MonoFont), style.FontSize(ts.CodeSize), style.LineHeight(theme.CodeLineHeight), style.TextColor(style.Palette.Text))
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

func chatMaxWidthSlider(width int) float64 {
	if width = session.NormalizeChatMaxWidth(width); width == 0 {
		return session.ChatMaxWidthMax + session.ChatMaxWidthStep
	}
	return float64(width)
}

func chatMaxWidthOfSlider(v float64) int {
	w := int(math.Round(v))
	if w > session.ChatMaxWidthMax {
		return 0
	}
	return w
}
