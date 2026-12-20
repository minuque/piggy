package providers

import (
	"fmt"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewProviders(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	pui := st.UI
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Gap(14), s.Align(s.Stretch)).Children(func() {
		viewProviderRail(st, hub)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				st.DataRev.Get()
				creating := pui.Creating.Get()
				editID := pui.EditingID.Get()
				selID := pui.SelectedID.Get()
				if creating {
					if pui.CustomDraft == nil || pui.CustomDraft.EditID != "" {
						pui.CustomDraft = newCustomDraft(nil)
					}
					viewProviderScroll(func() { viewCustomProviderForm(st, hub) })
					return
				}
				sel := findProviderByID(st.Providers, selID)
				if sel == nil && len(st.Providers) > 0 {
					sel = &st.Providers[0]
				}
				if sel == nil {
					kit.EmptyState(kit.EmptyStateSpec{
						Key:         "providers-empty",
						Size:        kit.EmptyPage,
						Kind:        kit.EmptyFirstUse,
						Icon:        "cpu",
						Title:       locales.EmptyProvidersTitle(),
						Description: locales.EmptyProvidersDesc(),
						Primary: &kit.EmptyAction{
							Label: locales.ProviderAdd(),
							Key:   "providers-empty-add",
							OnClick: func() {
								resetProviderLogin(st, hub)
								pui.EditingID.Set("")
								pui.CustomDraft = newCustomDraft(nil)
								pui.Creating.Set(true)
							},
						},
					})
					return
				}
				if sel.Kind == "custom" && editID == sel.ID {
					if pui.CustomDraft == nil || pui.CustomDraft.EditID != sel.ID {
						pui.CustomDraft = newCustomDraft(sel)
					}
					viewProviderScroll(func() { viewCustomProviderForm(st, hub) })
					return
				}
				viewProviderDetail(ts, st, hub, act, *sel)
			})
		})
	})
}

func viewProviderScroll(children func()) {
	ui.ScrollView().Key("provider-inspector-scroll").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(18, 24, 40, 2), s.Gap(16)).Children(children)
	})
}

func viewDefaultModelPicker(st *State, hub *session.Hub, act Actions) {
	if act.ModelPicker == nil {
		return
	}
	pui := st.UI
	current := func() gateway.ModelRef {
		st.DataRev.Get()
		if st.DefaultModel == nil {
			return gateway.ModelRef{}
		}
		return gateway.ModelRef{Provider: st.DefaultModel.Provider, ID: st.DefaultModel.ID}
	}
	act.ModelPicker(ModelPickerBinding{
		KeyPrefix: "default-",
		Current:   current,
		Thinking: func() string {
			st.DataRev.Get()
			if st.DefaultModel == nil {
				return ""
			}
			return st.DefaultModel.ThinkingLevel
		},
		Levels: func() []string {
			cur := current()
			if cur.ID == "" {
				return nil
			}
			for _, m := range hub.AvailableModels() {
				if m.Provider == cur.Provider && m.ID == cur.ID && len(m.SupportedThinkingLevels) > 0 {
					return m.SupportedThinkingLevels
				}
			}
			return thinkingLevels
		},
		Rev: func() {
			st.DataRev.Get()
			st.PrefsRev.Get()
		},
		Open:   pui.DefaultMenuOpen,
		Filter: pui.DefaultSearch,
		OnPick: func(m gateway.ModelRef) {
			setDefaultModel(st, hub, map[string]string{"provider": m.Provider, "modelId": m.ID})
		},
		OnThinking: func(level string) {
			setDefaultModel(st, hub, map[string]string{"thinkingLevel": level})
		},
		Placement: ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6},
		Trigger: []s.Attr{
			s.Padding(3, 8),
			s.Radius(7),
			s.Hover(s.Background(theme.HoverBg)),
			s.Background(func() s.Color {
				if pui.DefaultMenuOpen.Get() {
					return theme.HoverBg
				}
				return s.Transparent
			}),
		},
		TitleSize:   15,
		TitleWeight: s.Semibold,
	})
}

func viewProviderRail(st *State, hub *session.Hub) {
	pui := st.UI
	shared.RailColumn("provider-rail", locales.SettingsTabModels()).Children(func() {
		shared.RailSearchField(pui.Search, locales.ProviderSearch(), "provider-search")
		ui.ScrollView().Key("provider-rail-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(2, 0, 6, 0), s.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					st.DataRev.Get()
					query := pui.Search.Get()
					groups := groupProviders(st.Providers, query)
					if len(st.Providers) > 0 && len(groups) == 0 {
						kit.EmptyState(kit.EmptyStateSpec{
							Size:         kit.EmptyRow,
							Kind:         kit.EmptyNoResults,
							Title:        locales.ProviderNoMatch(strings.TrimSpace(query)),
							LiveAnnounce: true,
							Primary: &kit.EmptyAction{
								Label:   locales.CommonClear(),
								Key:     "provider-search-clear",
								OnClick: func() { pui.Search.Set("") },
							},
						})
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
		shared.RailFooter(func() {
			addBtn := ui.ButtonBase().Key("provider-add").Label(locales.ProviderAdd()).Style(
				s.Width(s.Fill),
				s.Height(30),
				s.Radius(7),
				s.Gap(5),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if pui.Creating.Get() {
						return theme.SelectedBg
					}
					return theme.SurfaceCard
				}),
			).OnClick(func() {
				resetProviderLogin(st, hub)
				pui.EditingID.Set("")
				pui.CustomDraft = newCustomDraft(nil)
				pui.Creating.Set(true)
			})
			addBtn.Children(func() {
				theme.StaticIcon("plus", 14, s.Palette.Accent)
				ui.Text(locales.ProviderAdd()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.Text))
			})
		})
	})
}

func viewProviderRailRow(st *State, hub *session.Hub, prov gateway.ProviderItem) {
	pui := st.UI
	isActive := func() bool {
		return !pui.Creating.Get() && pui.SelectedID.Get() == prov.ID
	}
	btn := ui.ButtonBase().Key("prail:"+prov.ID).Label(prov.Name).Style(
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
			kit.CutTip(ui.Text(prov.Name).Style(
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
			))
			if prov.Status.Configured {
				enabled := countEnabledModels(prov.Models)
				countText := fmt.Sprintf("%d", len(prov.Models))
				if enabled != len(prov.Models) {
					countText = fmt.Sprintf("%d/%d", enabled, len(prov.Models))
				}
				countCol := s.Palette.TextMuted
				if enabled == 0 && len(prov.Models) > 0 {
					countCol = theme.WarningSolid
				}
				ui.Text(countText).Style(
					s.FontSize(11.5),
					s.TextColor(countCol),
					s.NoShrink(true),
				)
			}
		})
	})
}

func ViewConfirms(st *State, hub *session.Hub) {
	pui := st.UI
	kit.DangerConfirm(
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
		locales.CommonCancel(), nil,
		locales.ProviderLogout(),
		func() {
			pid := pui.SelectedID.Peek()
			name := pid
			if p := findProviderByID(st.Providers, pid); p != nil {
				name = p.Name
			}
			logoutProvider(st, hub, pid, name)
		},
	)
	kit.DangerConfirm(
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
		locales.CommonCancel(), nil,
		locales.ProviderDelete(),
		func() {
			if pui.CustomDraft != nil && pui.CustomDraft.EditID != "" {
				deleteCustomProvider(st, hub, pui.CustomDraft.EditID)
			}
		},
	)
}
