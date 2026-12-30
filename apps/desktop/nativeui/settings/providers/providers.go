package providers

import (
	"fmt"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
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
	ui.Watch(shared.Revealed, func(key, _ string) { routeReveal(st, hub, key) })
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Stretch)).Children(func() {
		ui.Show(func() bool {
			st.DataRev.Get()
			return len(st.Providers) > 0 || pui.Creating.Get()
		}, func() {
			viewProviderRail(st, hub)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			animate := false
			ui.Show(func() bool {
				_, _, ok := paramsTarget(st)
				return ok
			}, func() {
				animate = true
				shared.DrillPage("provider-params-page", 1, true, func() {
					ui.Dynamic(func() {
						if prov, model, ok := paramsTarget(st); ok {
							viewProviderScroll(func() { viewModelParamsPage(ts, st, hub, prov, model) })
						}
					})
				})
			}, func() {
				shared.DrillPage("provider-main-page", -1, animate, func() { viewProviderMain(ts, st, hub, act) })
			})
		})
	})
}

func paramsTarget(st *State) (gateway.ProviderItem, gateway.ProviderModelItem, bool) {
	pui := st.UI
	st.DataRev.Get()
	paramsID := pui.ParamsModelID.Get()
	editID := pui.EditingID.Get()
	sel := findProviderByID(st.Providers, pui.SelectedID.Get())
	if sel == nil && len(st.Providers) > 0 {
		sel = &st.Providers[0]
	}
	if pui.Creating.Get() || paramsID == "" || sel == nil || !sel.Status.Configured || sel.Kind == "custom" && editID == sel.ID {
		return gateway.ProviderItem{}, gateway.ProviderModelItem{}, false
	}
	for _, m := range sel.Models {
		if m.ID == paramsID {
			return *sel, m, true
		}
	}
	return gateway.ProviderItem{}, gateway.ProviderModelItem{}, false
}

func viewProviderMain(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	pui := st.UI
	ui.Dynamic(func() {
		st.DataRev.Get()
		creating := pui.Creating.Get()
		editID := pui.EditingID.Get()
		selID := pui.SelectedID.Get()
		if creating {
			if pui.CustomDraft == nil || pui.CustomDraft.EditID != "" {
				pui.CustomDraft = newCustomDraft(nil)
			}
			viewProviderScroll(func() { viewCustomProviderForm(ts, st, hub) })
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
				Figure:      hairline.Plug,
				Title:       locales.EmptyProvidersTitle(),
				Description: locales.EmptyProvidersDesc(),
				Primary: &kit.EmptyAction{
					Label:   locales.ProviderAdd(),
					Key:     "providers-empty-add",
					OnClick: func() { startCreating(st, hub) },
				},
			})
			return
		}
		if sel.Kind == "custom" && editID == sel.ID {
			if pui.CustomDraft == nil || pui.CustomDraft.EditID != sel.ID {
				pui.CustomDraft = newCustomDraft(sel)
			}
			viewProviderScroll(func() { viewCustomProviderForm(ts, st, hub) })
			return
		}
		viewProviderDetail(ts, st, hub, act, *sel)
	})
}

func viewProviderScroll(children func()) {
	ui.ScrollView().Key("provider-inspector-scroll").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), shared.SplitPanePadding(), s.Gap(theme.Space4)).Children(children)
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
			s.Padding(theme.Space1, theme.Space2),
			s.Radius(theme.RadiusSM),
			s.Hover(s.Background(theme.HoverBg)),
			s.Background(func() s.Color {
				if pui.DefaultMenuOpen.Get() {
					return theme.HoverBg
				}
				return s.Transparent
			}),
		},
		TitleSize:   theme.TextXL,
		TitleWeight: theme.WeightSemibold,
	})
}

func viewProviderRail(st *State, hub *session.Hub) {
	pui := st.UI
	shared.RailColumn("provider-rail", locales.SettingsTabModels()).Children(func() {
		kit.SearchField(pui.Search, locales.ProviderSearch(), "provider-search").Style(s.Width(s.Fill))
		ui.Show(func() bool {
			st.DataRev.Get()
			return len(st.Providers) > 0 && len(groupProviders(st.Providers, pui.Search.Get())) == 0
		}, func() {
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					kit.EmptyState(kit.EmptyStateSpec{
						Key:   "provider-rail-no-match",
						Size:  kit.EmptyRow,
						Kind:  kit.EmptyNoResults,
						Title: locales.ProviderNoMatch(strings.TrimSpace(pui.Search.Get())),
					})
				})
			})
		}, func() {
			ui.ScrollView().Key("provider-rail-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(theme.SpaceHalf, 0, theme.Space2, 0), s.Gap(theme.SpaceHalf)).Children(func() {
					ui.Dynamic(func() {
						st.DataRev.Get()
						query := pui.Search.Get()
						groups := groupProviders(st.Providers, query)
						for gi, g := range groups {
							topPad := float32(theme.Space1)
							if gi > 0 {
								topPad = theme.Space2
							}
							ui.Text(g.Title).Style(
								theme.Text(theme.TextSM),
								s.FontWeight(theme.WeightSemibold),
								s.TextColor(s.Palette.TextMuted),
								s.Padding(topPad, theme.Space2, theme.Space1, theme.Space2),
							)
							for _, item := range g.Providers {
								prov := item
								viewProviderRailRow(st, hub, prov)
							}
						}
					})
				})
			})
		})
		shared.RailFooter(func() {
			addBtn := ui.ButtonBase().Key("provider-add").Label(locales.ProviderAdd()).Style(
				s.Width(s.Fill),
				s.Height(theme.ControlLG),
				s.Radius(theme.RadiusSM),
				s.Gap(theme.Space1),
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
			).OnClick(func() { startCreating(st, hub) })
			addBtn.Children(func() {
				theme.StaticIcon("plus", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
				ui.Text(locales.ProviderAdd()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text))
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
		s.Padding(theme.Space2, theme.Space2),
		s.Radius(theme.RadiusSM),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.Background(func() s.Color {
			if isActive() {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
	).OnClick(func() {
		if pui.SelectedID.Peek() == prov.ID && !pui.Creating.Peek() && pui.EditingID.Peek() == "" && pui.ParamsModelID.Peek() == "" {
			return
		}
		shared.ClearReveal()
		pui.leaveParams(func() { selectProvider(st, hub, prov.ID) })
	})
	btn.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.VendorLogo(prov.ID, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
			kit.CutTip(ui.Text(prov.Name).Style(
				s.Grow(1),
				s.MinWidth(0),
				theme.Text(theme.TextMD),
				s.SingleLine(true),
				s.FontWeight(func() s.Weight {
					if isActive() {
						return theme.WeightMedium
					}
					return theme.WeightRegular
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
					countCol = s.Palette.Warning
				}
				ui.Text(countText).Style(
					theme.Text(theme.TextSM),
					s.TextColor(countCol),
					s.NoShrink(true),
				)
			}
		})
	})
}

func selectProvider(st *State, hub *session.Hub, id string) {
	pui := st.UI
	resetProviderLogin(st, hub)
	pui.Creating.Set(false)
	pui.EditingID.Set("")
	pui.EditingKey.Set(false)
	pui.APIKeyDraft.Set("")
	pui.ModelSearch.Set("")
	pui.ModelFilter.Set(0)
	pui.SelectedID.Set(id)
}

func openCreateForm(st *State, hub *session.Hub) {
	pui := st.UI
	resetProviderLogin(st, hub)
	pui.EditingID.Set("")
	pui.CustomDraft = newCustomDraft(nil)
	pui.DefaultInHeader.Set(false)
	pui.Creating.Set(true)
}

func startCreating(st *State, hub *session.Hub) {
	st.UI.leaveParams(func() { openCreateForm(st, hub) })
}

func ViewConfirms(st *State, hub *session.Hub) {
	pui := st.UI
	kit.DangerConfirm(
		pui.DiscardConfirm,
		locales.ProviderDiscardTitle,
		locales.ProviderDiscardBody(),
		locales.ProviderDiscardKeep(), nil,
		locales.ProviderDiscard(),
		pui.discardParams,
	)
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
