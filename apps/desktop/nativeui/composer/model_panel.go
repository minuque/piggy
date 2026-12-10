package composer

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type providerGroup struct {
	provider string
	models   []gateway.ModelMetadata
}

func viewModelPicker(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(st.HasModelPicker, func() {
		ariaLabel := func() string {
			cur := st.CurrentModelSig.Get()
			title, matched := modelTriggerTitle(hub, cur)
			lbl := title
			if matched {
				lbl = cur.Provider + "/" + cur.ID
			}
			levels := st.ThinkingLevelsSig.Get()
			if lv := st.CurrentThinkingSig.Get(); matched && len(levels) > 0 && lv != "" {
				lbl += " · " + thinkingLevelLabel(lv)
			}
			return lbl
		}

		btn := ui.ButtonBase().Key("model-picker").Label(ariaLabel).Tooltip(locales.ModelPickerTooltip()).
			Style(
				s.Padding(6, 10),
				s.Radius(999),
				s.NoShrink(true),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if st.ModelMenuOpen.Get() {
						return s.Palette.SurfaceHover
					}
					return s.Transparent
				}),
			)
		btn.Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(func() gateway.ModelRef { return st.CurrentModelSig.Get() }, func(cur gateway.ModelRef) {
					theme.ModelLogo(cur.Provider, cur.ID, 16)
				})
				ui.Text(func() string {
					st.ModelRev.Get()
					title, _ := modelTriggerTitle(hub, st.CurrentModelSig.Get())
					return title
				}).Key("model-name-text").
					Style(
						s.FontSize(func() float32 { return ts.FontPx(13) }),
						s.FontWeight(500),
						s.TextColor(func() s.Color {
							st.ModelRev.Get()
							_, matched := modelTriggerTitle(hub, st.CurrentModelSig.Get())
							if matched {
								return s.Palette.Text
							}
							return s.Palette.TextMuted
						}),
						s.MaxLines(1),
					).
					ContentTransition(ui.ContentTransition{Numeric: true})
				ui.Show(func() bool {
					return len(st.ThinkingLevelsSig.Get()) > 0 && st.CurrentThinkingSig.Get() != ""
				}, func() {
					ui.Text(func() string { return thinkingShortLabel(st.CurrentThinkingSig.Get()) }).Key("model-effort-text").
						Style(s.FontSize(func() float32 { return ts.FontPx(12.5) }), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
			})
		})
		btn.OnClick(func() {
			st.ModelMenuOpen.Set(!st.ModelMenuOpen.Peek())
		})

		ui.PopoverBase(btn, st.ModelMenuOpen, func(panel ui.Element) {
			panel.Style(
				s.Width(344),
				s.Radius(12),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Shadow(s.BoxShadow{X: 0, Y: 14, Blur: 36, Spread: 0, Color: s.RGBA(0, 0, 0, 0.34)}),
				s.Overflow(s.Clip),
			)
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				viewModelSearchSlot(ts, st)
				ui.Divider()
				viewModelGroupsList(ts, st, hub)
				ui.Show(func() bool { return len(st.ThinkingLevelsSig.Get()) > 0 }, func() {
					ui.Divider()
					viewEffortSection(ts, st, hub)
				})
			})
		}, ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 8})
	})
}

func viewModelSearchSlot(ts *theme.ThemeState, st *State) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
		theme.Glyph("search", 15, s.Palette.TextMuted)
		ui.TextInput(st.ModelFilter).
			Placeholder(locales.ModelSearchPlaceholder()).
			Key("model-filter").
			Label(locales.ModelSearchLabel()).
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Background(s.Transparent),
				s.Padding(3, 0),
				s.FontSize(func() float32 { return ts.FontPx(13) }),
			)
		ui.Show(func() bool { return strings.TrimSpace(st.ModelFilter.Get()) != "" }, func() {
			clearBtn := ui.ButtonBase().Key("model-filter-clear").Label(locales.CommonClearSearch()).
				Style(
					s.Width(22),
					s.Height(22),
					s.Radius(11),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Hover(s.Background(theme.HoverBg)),
				)
			clearBtn.Children(func() {
				theme.MutedGlyphFor(clearBtn, "x", 13)
			})
			clearBtn.OnClick(func() {
				st.ModelFilter.Set("")
			})
		})
	})
}

func viewModelGroupsList(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.ScrollView().Key("model-picker-scroll").Style(s.MaxHeight(300), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(4), s.Gap(2)).Children(func() {
			ui.Dynamic(func() {
				st.ModelRev.Get()
				models := hub.AvailableModels()
				cur := st.CurrentModelSig.Get()
				q := strings.ToLower(strings.TrimSpace(st.ModelFilter.Get()))

				var favs []gateway.ModelMetadata
				groupIndex := make(map[string]int)
				var groups []providerGroup

				for _, m := range models {
					if !matchesModelQuery(m, q) {
						continue
					}
					if session.IsFavoriteModel(hub.Prefs, m.Provider, m.ID) {
						favs = append(favs, m)
						continue
					}
					idx, exists := groupIndex[m.Provider]
					if !exists {
						idx = len(groups)
						groupIndex[m.Provider] = idx
						groups = append(groups, providerGroup{provider: m.Provider})
					}
					groups[idx].models = append(groups[idx].models, m)
				}

				if len(favs) == 0 && len(groups) == 0 {
					ui.Text(locales.ModelNoMatch()).Style(s.FontSize(func() float32 { return ts.FontPx(12.5) }), s.TextColor(s.Palette.TextMuted), s.Padding(16, 10))
					return
				}
				if len(favs) > 0 {
					ui.Row().Style(s.Width(s.Fill), s.Padding(4, 10, 2, 10), s.Gap(6), s.Align(s.Center)).Children(func() {
						theme.Glyph("star", 12, theme.WarningSolid)
						ui.Text(locales.ModelFavorites()).Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
					})
					for _, m := range favs {
						viewModelRow(ts, st, hub, "f:", m, cur)
					}
				}
				for gi, g := range groups {
					topPad := float32(4)
					if gi > 0 || len(favs) > 0 {
						topPad = 8
					}
					ui.Row().Key("pgrp:"+g.provider).Style(s.Width(s.Fill), s.Padding(topPad, 10, 3, 10), s.Gap(6), s.Align(s.Center)).Children(func() {
						theme.VendorLogo(g.provider, 13)
						ui.Text(theme.VendorDisplayName(g.provider)).Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
					})
					for _, m := range g.models {
						viewModelRow(ts, st, hub, "m:", m, cur)
					}
				}
			})
		})
	})
}

func viewModelRow(ts *theme.ThemeState, st *State, hub *session.Hub, prefix string, m gateway.ModelMetadata, cur gateway.ModelRef) {
	keyID := m.Provider + "/" + m.ID
	active := m.Provider == cur.Provider && m.ID == cur.ID
	fav := session.IsFavoriteModel(hub.Prefs, m.Provider, m.ID)

	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Padding(7, 10),
		s.Radius(8),
		s.Gap(8),
		s.Align(s.Center),
	}
	if active {
		attrs = append(attrs, s.Background(theme.SelectedBg))
	} else {
		attrs = append(attrs, s.Background(s.Transparent), s.Hover(s.Background(theme.HoverBg)))
	}

	row := ui.Row().Key(prefix + keyID).Style(attrs...)
	row.Children(func() {
		pick := ui.Row().Key("pick:"+prefix+keyID).Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label(keyID)
		weight := s.Regular
		if active {
			weight = s.Medium
		}
		pick.Children(func() {
			theme.ModelLogo(m.Provider, m.ID, 16)
			ui.Text(modelDisplayTitle(&m, m.ID)).Style(s.FontSize(func() float32 { return ts.FontPx(13) }), s.FontWeight(weight), s.TextColor(s.Palette.Text), s.MaxLines(1), s.Grow(1))
		})
		pick.OnClick(func() {
			st.ModelMenuOpen.Set(false)
			hub.SetModel(gateway.ModelRef{Provider: m.Provider, ID: m.ID})
		})

		if active {
			theme.Glyph("check", 15, s.Palette.Text)
		}

		favCol := s.Palette.TextMuted.Alpha(0.55)
		favLabel := locales.ModelFavorite()
		if fav {
			favCol = theme.WarningSolid
			favLabel = locales.ModelUnfavorite()
		}
		favBtn := ui.ButtonBase().Key("fav:"+prefix+keyID).Label(favLabel).Tooltip(favLabel).
			Style(
				s.Width(24),
				s.Height(24),
				s.Radius(6),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
				s.Hover(s.Background(theme.HoverBg)),
			)
		favBtn.Children(func() {
			theme.GlyphFor(favBtn, "star", 13, favCol)
		})
		favBtn.OnClick(func() {
			hub.ToggleFavoriteModel(m.Provider, m.ID)
		})
	})
}

func viewEffortSection(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		levels := st.ThinkingLevelsSig.Get()
		if len(levels) == 0 {
			return
		}
		initIdx := max(0, slices.Index(levels, st.CurrentThinkingSig.Peek()))
		selIdx := ui.NewSignal(initIdx)
		ui.Watch(st.CurrentThinkingSig.Get, func(cur, _ string) {
			if idx := slices.Index(levels, cur); idx >= 0 {
				selIdx.Set(idx)
			}
		})

		ui.Column().Key("model-effort-section").Style(s.Width(s.Fill), s.Padding(10, 12, 12, 12), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(locales.ThinkingLevel()).Style(s.FontSize(func() float32 { return ts.FontPx(12.5) }), s.FontWeight(500), s.TextColor(s.Palette.Text))
				ui.Spacer()
				ui.Text(func() string {
					idx := min(max(selIdx.Get(), 0), len(levels)-1)
					return thinkingDescLabel(levels[idx])
				}).Key("effort-desc-text").
					Style(s.FontSize(func() float32 { return ts.FontPx(12) }), s.TextColor(s.Palette.TextMuted)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})

			seg := ui.SegmentedBase(selIdx)
			seg.Group.Key("thinking-segmented").Label(locales.ThinkingLevel()).
				Style(
					s.Width(s.Fill),
					s.Padding(3),
					s.Gap(2),
					s.Radius(10),
					s.Background(s.Palette.Surface),
					s.BorderWidth(1),
					s.BorderColor(theme.BorderSubtle),
				).
				OnChange(func() {
					idx := selIdx.Peek()
					if idx >= 0 && idx < len(levels) {
						hub.SetThinkingLevel(levels[idx])
					}
				})
			seg.Group.Children(func() {
				for i, lvl := range levels {
					idx := i
					level := lvl
					isActive := func() bool { return selIdx.Get() == idx }
					item := seg.Segment().Key("effort:"+level).Label(thinkingLevelLabel(level)).
						Style(
							s.Grow(1),
							s.Padding(6, 4),
							s.Radius(7),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(theme.HoverBg)),
							s.Background(func() s.Color {
								if isActive() {
									return theme.SurfaceCard
								}
								return s.Transparent
							}),
							s.BorderWidth(func() float32 {
								if isActive() {
									return 1
								}
								return 0
							}),
							s.BorderColor(s.Palette.Border),
						)
					item.Children(func() {
						ui.Text(thinkingShortLabel(level)).Style(
							s.FontSize(func() float32 { return ts.FontPx(12) }),
							s.FontWeight(func() s.Weight {
								if isActive() {
									return s.Semibold
								}
								return s.Regular
							}),
							s.TextColor(func() s.Color {
								if isActive() {
									return s.Palette.Text
								}
								return s.Palette.TextMuted
							}),
							s.MaxLines(1),
						)
					})
				}
			})
		})
	})
}

func modelTriggerTitle(hub *session.Hub, cur gateway.ModelRef) (string, bool) {
	meta := findModelMeta(hub.AvailableModels(), cur.Provider, cur.ID)
	if meta == nil {
		return locales.ModelSelectPlaceholder(), false
	}
	return modelDisplayTitle(meta, cur.ID), true
}

func findModelMeta(models []gateway.ModelMetadata, provider, id string) *gateway.ModelMetadata {
	for i := range models {
		if models[i].Provider == provider && models[i].ID == id {
			return &models[i]
		}
	}
	return nil
}

func matchesModelQuery(m gateway.ModelMetadata, q string) bool {
	if q == "" {
		return true
	}
	vendor := strings.ToLower(theme.VendorDisplayName(m.Provider))
	return strings.Contains(strings.ToLower(m.Provider), q) ||
		strings.Contains(vendor, q) ||
		strings.Contains(strings.ToLower(m.ID), q) ||
		strings.Contains(strings.ToLower(m.Name), q)
}

func modelDisplayTitle(meta *gateway.ModelMetadata, fallbackID string) string {
	if meta != nil && strings.TrimSpace(meta.Name) != "" {
		return meta.Name
	}
	return fallbackID
}

func thinkingShortLabel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "off":
		return "Off"
	case "minimal":
		return "Min"
	case "low":
		return "Low"
	case "medium":
		return "Medium"
	case "high":
		return "High"
	case "xhigh":
		return "Xhigh"
	case "max":
		return "Max"
	default:
		return level
	}
}

func thinkingLevelLabel(level string) string {
	return locales.ThinkingLevelValue(thinkingShortLabel(level))
}

func thinkingDescLabel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "off":
		return locales.ThinkingOff()
	case "minimal":
		return locales.ThinkingMinimal()
	case "low":
		return locales.ThinkingLow()
	case "medium":
		return locales.ThinkingMedium()
	case "high":
		return locales.ThinkingHigh()
	case "xhigh":
		return locales.ThinkingXHigh()
	case "max":
		return locales.ThinkingMax()
	default:
		return level
	}
}
