package settings

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewProviders(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	pui := st.ProvidersUI
	viewDefaultModelBar(st, hub)
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Gap(14), s.Align(s.Stretch)).Children(func() {
		viewProviderRail(st, hub)
		ui.ScrollView().Key("provider-inspector-scroll").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(2, 4, 24, 2), s.Gap(16)).Children(func() {
				ui.Dynamic(func() {
					st.DataRev.Get()
					creating := pui.Creating.Get()
					editID := pui.EditingID.Get()
					selID := pui.SelectedID.Get()
					if creating {
						if pui.CustomDraft == nil || pui.CustomDraft.EditID != "" {
							pui.CustomDraft = newCustomDraft(nil)
						}
						viewCustomProviderForm(st, hub)
						return
					}
					sel := findProviderByID(st.Providers, selID)
					if sel == nil && len(st.Providers) > 0 {
						sel = &st.Providers[0]
					}
					if sel == nil {
						ui.Text(locales.ProvidersEmpty()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Padding(16))
						return
					}
					if sel.Kind == "custom" && editID == sel.ID {
						if pui.CustomDraft == nil || pui.CustomDraft.EditID != sel.ID {
							pui.CustomDraft = newCustomDraft(sel)
						}
						viewCustomProviderForm(st, hub)
						return
					}
					viewProviderDetail(ts, st, hub, act, *sel)
				})
			})
		})
	})
}

func viewDefaultModelBar(st *State, hub *session.Hub) {
	pui := st.ProvidersUI
	var trigger ui.Element
	ui.Row().Key("default-model-bar").Style(
		s.Width(s.Fill),
		s.Padding(10, 14),
		s.Gap(14),
		s.Align(s.Center),
		s.Radius(10),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.NoShrink(true),
	).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(locales.DefaultModelTitle()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			trigger = ui.ButtonBase().Key("default-model").Label(locales.DefaultModelTitle()).Style(
				s.Grow(1),
				s.MinWidth(160),
				s.MaxWidth(340),
				s.Padding(6, 10),
				s.Radius(8),
				s.Gap(7),
				s.Align(s.Center),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				pui.DefaultSearch.Set("")
				pui.DefaultMenuOpen.Set(!pui.DefaultMenuOpen.Peek())
			})
			trigger.Children(func() {
				ui.Dynamic(func() {
					st.DataRev.Get()
					var cur gateway.DefaultModelView
					if st.DefaultModel != nil {
						cur = *st.DefaultModel
					}
					modelLabel, provLabel := resolveDefaultModelLabels(st.Providers, cur)
					if cur.Provider != "" || cur.ID != "" {
						theme.ModelLogo(cur.Provider, cur.ID, 16)
					}
					ui.Text(modelLabel).Style(s.FontSize(13), s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if provLabel != "" {
						ui.Text(provLabel).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					}
					theme.StaticIcon("chevron-down", 13, s.Palette.TextMuted)
				})
			})
		})
		ui.Dynamic(func() {
			st.DataRev.Get()
			var current gateway.DefaultModelView
			if st.DefaultModel != nil {
				current = *st.DefaultModel
			}
			levels := thinkingLevels
			for _, m := range hub.AvailableModels() {
				if m.Provider == current.Provider && m.ID == current.ID && len(m.SupportedThinkingLevels) > 0 {
					levels = m.SupportedThinkingLevels
					break
				}
			}
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Text(locales.DefaultThinking()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				sel := ui.NewSignal(current.ThinkingLevel)
				ui.Select(sel, levels).Key("default-thinking").Label(locales.DefaultThinking()).Style(s.Width(120)).OnChange(func() {
					setDefaultModel(st, hub, map[string]string{"thinkingLevel": sel.Peek()})
				})
			})
		})
	})

	ui.PopoverBase(trigger, pui.DefaultMenuOpen, func(panel ui.Element) {
		panel.Style(
			s.Width(360),
			s.MaxHeight(380),
			s.Radius(12),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 28, Spread: 0, Color: s.RGBA(0, 0, 0, 0.28)}),
			s.Overflow(s.Clip),
		)
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.SearchField(pui.DefaultSearch).
				Placeholder(locales.ProviderSearchDefaultModel()).
				Label(locales.DefaultModelTitle()).
				Key("default-model-search").
				Style(
					s.Width(s.Fill),
					s.MinHeight(38),
					s.Padding(9, 28, 9, 30),
					s.Radius(0),
					s.Background(s.Transparent),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(s.Palette.Border),
					s.Hover(s.BorderColor(s.Palette.Border)),
					s.Focused(s.BorderColor(s.Palette.Accent)),
					s.FontSize(13),
				).AutoFocus()
			ui.ScrollView().Style(s.MaxHeight(320), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(4), s.Gap(2)).Children(func() {
					ui.Dynamic(func() {
						st.DataRev.Get()
						st.PrefsRev.Get()
						prefs := st.PrefsSig.Peek()
						q := strings.ToLower(strings.TrimSpace(pui.DefaultSearch.Get()))
						var cur gateway.DefaultModelView
						if st.DefaultModel != nil {
							cur = *st.DefaultModel
						}
						shown := 0
						for _, p := range st.Providers {
							if !p.Status.Configured {
								continue
							}
							var matched []gateway.ProviderModelItem
							for _, m := range p.Models {
								if !m.Enabled {
									continue
								}
								if q != "" && !strings.Contains(strings.ToLower(m.Name), q) && !strings.Contains(strings.ToLower(m.ID), q) && !strings.Contains(strings.ToLower(p.Name), q) {
									continue
								}
								matched = append(matched, m)
							}
							if len(matched) == 0 {
								continue
							}
							topPad := float32(4)
							if shown > 0 {
								topPad = 8
							}
							ui.Row().Style(s.Width(s.Fill), s.Padding(topPad, 8, 3, 8), s.Gap(6), s.Align(s.Center)).Children(func() {
								theme.VendorLogo(p.ID, 13)
								ui.Text(p.Name).Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
							})
							for _, item := range matched {
								provID, m := p.ID, item
								shown++
								active := cur.Provider == provID && cur.ID == m.ID
								fav := session.IsFavoriteModel(prefs, provID, m.ID)
								name := m.Name
								if name == "" {
									name = m.ID
								}
								opt := ui.ButtonBase().Key("defopt:" + provID + ":" + m.ID).Label(name).Style(
									s.Width(s.Fill),
									s.Padding(7, 8),
									s.Radius(8),
									s.Gap(8),
									s.Align(s.Center),
									s.Cursor(s.CursorPointer),
									s.Hover(s.Background(theme.HoverBg)),
									s.Background(func() s.Color {
										if active {
											return theme.SelectedBg
										}
										return s.Transparent
									}),
								).OnClick(func() {
									pui.DefaultMenuOpen.Set(false)
									setDefaultModel(st, hub, map[string]string{"provider": provID, "modelId": m.ID})
								})
								opt.Children(func() {
									theme.ModelLogo(provID, m.ID, 15)
									ui.Text(name).Style(s.FontSize(12.5), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
									if fav {
										theme.Glyph("star", 12, theme.WarningSolid)
									}
									if cw := formatModelContext(m.ContextWindow); cw != "" {
										ui.Text(cw).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
									}
									if active {
										theme.StaticIcon("check", 13, s.Palette.Accent)
									}
								})
							}
						}
						if shown == 0 {
							ui.Text(locales.ModelNoMatch()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.Padding(14, 10))
						}
					})
				})
			})
		})
	})
}

func resolveDefaultModelLabels(providers []gateway.ProviderItem, cur gateway.DefaultModelView) (string, string) {
	if cur.ID == "" {
		return "—", ""
	}
	for _, p := range providers {
		if p.ID != cur.Provider {
			continue
		}
		for _, m := range p.Models {
			if m.ID == cur.ID {
				name := m.Name
				if name == "" {
					name = m.ID
				}
				return name, p.Name
			}
		}
		return cur.ID, p.Name
	}
	return cur.ID, cur.Provider
}

func viewProviderRail(st *State, hub *session.Hub) {
	pui := st.ProvidersUI
	ui.Column().Key("provider-rail").Style(
		s.Width(220),
		s.Height(s.Fill),
		s.Radius(10),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
		s.NoShrink(true),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 10), s.Gap(6), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("search", 13.5, s.Palette.TextMuted)
			ui.TextInput(pui.Search).
				Placeholder(locales.ProviderSearch()).
				Key("provider-search").
				Label(locales.ProviderSearch()).
				Style(
					s.Grow(1),
					s.MinWidth(0),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Background(s.Transparent),
					s.Padding(2, 0),
					s.FontSize(12.5),
				)
			ui.Show(func() bool { return strings.TrimSpace(pui.Search.Get()) != "" }, func() {
				clearBtn := ui.ButtonBase().Key("provider-search-clear").Label(locales.CommonClearSearch()).Style(
					s.Width(20),
					s.Height(20),
					s.Radius(10),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(func() {
					pui.Search.Set("")
				})
				clearBtn.Children(func() {
					theme.StaticIcon("x", 12, s.Palette.TextMuted)
				})
			})
		})
		ui.Divider()
		ui.ScrollView().Key("provider-rail-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(6), s.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					st.DataRev.Get()
					query := pui.Search.Get()
					groups := groupProviders(st.Providers, query)
					if len(st.Providers) > 0 && len(groups) == 0 {
						ui.Text(locales.ProviderNoMatch(strings.TrimSpace(query))).Style(
							s.FontSize(12),
							s.TextColor(s.Palette.TextMuted),
							s.Padding(10, 8),
						)
						return
					}
					for gi, g := range groups {
						topPad := float32(4)
						if gi > 0 {
							topPad = 10
						}
						ui.Text(g.Title).Style(
							s.FontSize(11.5),
							s.FontWeight(600),
							s.TextColor(s.Palette.TextMuted),
							s.Padding(topPad, 8, 4, 8),
						)
						for _, item := range g.Providers {
							prov := item
							viewProviderRailRow(st, hub, prov)
						}
					}
				})
			})
		})
		ui.Divider()
		ui.Box().Style(s.Width(s.Fill), s.Padding(6)).Children(func() {
			addBtn := ui.ButtonBase().Key("provider-add").Label(locales.ProviderAdd()).Style(
				s.Width(s.Fill),
				s.Padding(7, 10),
				s.Radius(6),
				s.Gap(6),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if pui.Creating.Get() {
						return theme.SelectedBg
					}
					return s.Transparent
				}),
			).OnClick(func() {
				resetProviderLogin(st, hub)
				pui.EditingID.Set("")
				pui.CustomDraft = newCustomDraft(nil)
				pui.Creating.Set(true)
			})
			addBtn.Children(func() {
				theme.StaticIcon("plus", 13.5, s.Palette.Text)
				ui.Text(locales.ProviderAdd()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.Text))
			})
		})
	})
}

func viewProviderRailRow(st *State, hub *session.Hub, prov gateway.ProviderItem) {
	pui := st.ProvidersUI
	isActive := func() bool {
		return !pui.Creating.Get() && pui.SelectedID.Get() == prov.ID
	}
	btn := ui.ButtonBase().Key("prail:" + prov.ID).Label(prov.Name).Style(
		s.Width(s.Fill),
		s.Padding(7, 8),
		s.Radius(6),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.Background(func() s.Color {
			if isActive() {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
	).OnClick(func() {
		if pui.SelectedID.Peek() != prov.ID || pui.Creating.Peek() || pui.EditingID.Peek() != "" {
			resetProviderLogin(st, hub)
			pui.Creating.Set(false)
			pui.EditingID.Set("")
			pui.EditingKey.Set(false)
			pui.APIKeyDraft.Set("")
			pui.ModelSearch.Set("")
			pui.ModelFilter.Set(0)
			pui.ExpandedModelID.Set("")
			pui.ParamsDraft = nil
			pui.SelectedID.Set(prov.ID)
		}
	})
	btn.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			theme.VendorLogo(prov.ID, 16)
			ui.Text(prov.Name).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontSize(13),
				s.SingleLine(true),
				s.FontWeight(func() s.Weight {
					if isActive() {
						return s.Medium
					}
					return s.Regular
				}),
				s.TextColor(func() s.Color {
					if isActive() {
						return s.Palette.Text
					}
					return s.Palette.TextMuted
				}),
			)
			if prov.Status.Configured {
				enabled := countEnabledModels(prov.Models)
				countText := fmt.Sprintf("%d", len(prov.Models))
				if enabled != len(prov.Models) {
					countText = fmt.Sprintf("%d/%d", enabled, len(prov.Models))
				}
				ui.Text(countText).Style(
					s.FontSize(11.5),
					s.TextColor(s.Palette.TextMuted),
					s.NoShrink(true),
				)
				ui.Box().Style(
					s.Width(6),
					s.Height(6),
					s.Radius(3),
					s.Background(s.Palette.Success),
					s.NoShrink(true),
				)
			}
		})
	})
}

func viewProviderConfirms(st *State, hub *session.Hub) {
	pui := st.ProvidersUI
	ui.AlertDialog(
		pui.LogoutConfirm,
		func() string {
			p := findProviderByID(st.Providers, pui.SelectedID.Get())
			name := pui.SelectedID.Get()
			if p != nil {
				name = p.Name
			}
			return locales.ProviderLogoutTitle(name)
		},
		locales.ProviderLogoutBody(),
		ui.AlertButton{Label: locales.CommonCancel()},
		ui.AlertButton{
			Label:       locales.ProviderLogout(),
			Destructive: true,
			OnClick: func() {
				pid := pui.SelectedID.Peek()
				name := pid
				if p := findProviderByID(st.Providers, pid); p != nil {
					name = p.Name
				}
				logoutProvider(st, hub, pid, name)
			},
		},
	)
	ui.AlertDialog(
		pui.DeleteConfirm,
		func() string {
			name := pui.EditingID.Get()
			if pui.CustomDraft != nil {
				if n := strings.TrimSpace(pui.CustomDraft.Name.Peek()); n != "" {
					name = n
				} else if id := strings.TrimSpace(pui.CustomDraft.ID.Peek()); id != "" {
					name = id
				}
			}
			return locales.ProviderDeleteTitle(name)
		},
		locales.ProviderDeleteBody(),
		ui.AlertButton{Label: locales.CommonCancel()},
		ui.AlertButton{
			Label:       locales.ProviderDelete(),
			Destructive: true,
			OnClick: func() {
				if pui.CustomDraft != nil && pui.CustomDraft.EditID != "" {
					deleteCustomProvider(st, hub, pui.CustomDraft.EditID)
				}
			},
		},
	)
}
