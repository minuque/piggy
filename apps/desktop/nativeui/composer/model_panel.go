package composer

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const modelNameMaxWidth = 200

type modelRow struct {
	key      string
	header   bool
	provider string
	model    gateway.ModelMetadata
	active   bool
	fav      bool
}

type ModelPickerSpec struct {
	KeyPrefix    string
	Current      func() gateway.ModelRef
	Thinking     func() string
	Levels       func() []string
	Rev          func()
	Open         *ui.Signal[bool]
	Filter       *ui.Signal[string]
	OnPick       func(gateway.ModelRef)
	OnThinking   func(string)
	OnReset      func()
	OnConfigure  func()
	IsDefault    func() bool
	QuotaWarning func(provider string) (string, bool)
	HideEffort   func() bool
	Placement    ui.Placement
	Trigger      []s.Attr
	TitleSize    float32
	TitleWeight  s.Weight
	Chevron      bool
	Field        bool
}

func viewModelPicker(ts *theme.ThemeState, st *State, hub *session.Hub, openProviders func(), quotaWarning func(provider string) (string, bool), hideEffort func() bool) {
	ui.Show(st.HasModelPicker.Get, func() {
		ModelPicker(ts, hub, ModelPickerSpec{
			Current:     st.CurrentModelSig.Get,
			Thinking:    st.CurrentThinkingSig.Get,
			Levels:      st.ThinkingLevelsSig.Get,
			Rev:         func() { st.ModelRev.Get() },
			Open:        st.ModelMenuOpen,
			Filter:      st.ModelFilter,
			OnPick:      hub.SetModel,
			OnThinking:  hub.SetThinkingLevel,
			OnReset:     hub.ResetModelToDefault,
			OnConfigure: openProviders,
			IsDefault: func() bool {
				st.ModelRev.Get()
				return hub.IsDefaultModel(st.CurrentModelSig.Get(), st.CurrentThinkingSig.Get())
			},
			QuotaWarning: quotaWarning,
			HideEffort:   hideEffort,
			Placement:    ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 8},
			Trigger: []s.Attr{
				s.Height(theme.ControlSM),
				s.Padding(0, theme.Space2),
				s.Radius(theme.RadiusMD),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if st.ModelMenuOpen.Get() {
						return theme.HoverBg
					}
					return s.Transparent
				}),
			},
			TitleSize:   theme.TextMD,
			TitleWeight: theme.WeightMedium,
		})
	})
}

func ModelPicker(ts *theme.ThemeState, hub *session.Hub, sp ModelPickerSpec) {
	k := sp.KeyPrefix
	hasEffort := func() bool {
		if sp.HideEffort != nil && sp.HideEffort() {
			return false
		}
		return len(sp.Levels()) > 0 && sp.Thinking() != ""
	}
	ariaLabel := func() string {
		cur := sp.Current()
		title, matched := modelTriggerTitle(hub, cur)
		lbl := title
		if matched {
			lbl = cur.Provider + "/" + cur.ID
		}
		if lv := sp.Thinking(); matched && len(sp.Levels()) > 0 && lv != "" {
			lbl += " · " + thinkingLevelLabel(lv)
		}
		return lbl
	}

	btn := ui.ButtonBase().Key(k + "model-picker").Label(ariaLabel).Tooltip(locales.ModelPickerTooltip()).
		Style(append([]s.Attr{s.NoShrink(true), s.Cursor(s.CursorPointer)}, sp.Trigger...)...)
	if sp.Field {
		btn.Style(kit.SelectLook())
	}
	btn.Children(func() {
		row := ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.MinWidth(0))
		if sp.Field {
			row.Style(s.Grow(1), s.Gap(theme.Space2))
		}
		row.Children(func() {
			ui.DynamicOn(sp.Current, func(cur gateway.ModelRef) {
				theme.ModelLogo(cur.Provider, cur.ID, theme.IconMD).Style(theme.TextIcon(sp.TitleSize))
			})
			name := kit.CutTip(ui.Text(func() string {
				sp.Rev()
				title, _ := modelTriggerTitle(hub, sp.Current())
				return title
			}).Key(k+"model-name-text")).
				Style(
					s.FontSize(func() float32 { return ts.FontPx(sp.TitleSize) }),
					s.FontWeight(sp.TitleWeight),
					s.TextColor(func() s.Color {
						sp.Rev()
						_, matched := modelTriggerTitle(hub, sp.Current())
						if matched {
							return s.Palette.Text
						}
						return s.Palette.TextMuted
					}),
					s.SingleLine(true),
					s.MaxWidth(modelNameMaxWidth),
					s.MinWidth(0),
				).
				ContentTransition(ui.ContentTransition{Numeric: true})
			if sp.Field {
				name.Style(s.Grow(1))
			}
			ui.Show(hasEffort, func() {
				ui.Text(func() string { return thinkingShortLabel(sp.Thinking()) }).Key(k+"model-effort-text").
					Style(s.FontSize(func() float32 { return ts.FontPx(sp.TitleSize) }), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
			if sp.Field {
				kit.SelectChevron()
			}
			if sp.Chevron {
				theme.StaticIconFor(btn, "chevron-down", theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.TextIcon(sp.TitleSize))
			}
		})
	})
	btn.OnClick(func() {
		sp.Open.Set(!sp.Open.Peek())
	})
	if sp.QuotaWarning != nil {
		ui.DynamicOn(func() string {
			msg, ok := sp.QuotaWarning(sp.Current().Provider)
			if !ok {
				return ""
			}
			return msg
		}, func(msg string) {
			if msg == "" {
				return
			}
			ui.ButtonBase().Key(k+"model-quota-warning").Label(msg).Tooltip(msg).Style(
				s.Padding(theme.Space1),
				s.Radius(theme.RadiusFull),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				sp.Open.Set(!sp.Open.Peek())
			}).Children(func() {
				theme.StaticIcon("triangle-alert", theme.IconMD, s.Palette.Warning)
			})
		})
	}

	scope := ui.NewSignal(favoritesScope)
	ui.Watch(sp.Open.Get, func(open, _ bool) {
		if open {
			scope.Set(initialModelScope(hub, sp.Current()))
		}
	})

	ui.PopoverBase(btn, sp.Open, func(panel ui.Element) {
		panel.Style(
			s.Width(344),
			theme.PopoverSurface(),
			kit.PopoverMotion(sp.Placement.Side),
			s.Overflow(s.Clip),
		)
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			viewModelSearchSlot(ts, sp)
			ui.Divider()
			viewModelScopeBar(hub, sp, scope)
			ui.Divider()
			viewModelGroupsList(ts, hub, sp, scope)
			ui.Show(func() bool { return len(sp.Levels()) > 0 }, func() {
				ui.Divider()
				viewEffortSection(ts, sp)
			})
		})
	}, sp.Placement)
}

const favoritesScope = ""

func modelProviders(models []gateway.ModelMetadata) []string {
	var ids []string
	for _, m := range models {
		if !slices.Contains(ids, m.Provider) {
			ids = append(ids, m.Provider)
		}
	}
	return ids
}

func initialModelScope(hub *session.Hub, cur gateway.ModelRef) string {
	models := hub.AvailableModels()
	if slices.ContainsFunc(models, func(m gateway.ModelMetadata) bool {
		return session.IsFavoriteModel(hub.Prefs, m.Provider, m.ID)
	}) {
		return favoritesScope
	}
	providers := modelProviders(models)
	if slices.Contains(providers, cur.Provider) {
		return cur.Provider
	}
	if len(providers) > 0 {
		return providers[0]
	}
	return favoritesScope
}

func viewModelScopeBar(hub *session.Hub, sp ModelPickerSpec, scope *ui.Signal[string]) {
	k := sp.KeyPrefix
	ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space2), s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
		kit.ScrollFadeX(theme.SurfaceCard, func() {
			ui.DynamicOn(func() string {
				sp.Rev()
				return strings.Join(modelProviders(hub.AvailableModels()), "\x00")
			}, func(joined string) {
				ids := []string{favoritesScope}
				if joined != "" {
					ids = append(ids, strings.Split(joined, "\x00")...)
				}
				sel := ui.NewSignal(max(0, slices.Index(ids, scope.Peek())))
				ui.Watch(scope.Get, func(v, _ string) {
					if i := slices.Index(ids, v); i >= 0 {
						sel.Set(i)
					}
				})
				tabs := ui.TabsBase(sel)
				tabs.List.Key(k+"model-scope-tabs").Label(locales.ModelScope()).
					Style(s.Direction(s.Horizontal), s.Gap(theme.SpaceHalf), s.Align(s.Center)).
					OnChange(func() {
						if i := sel.Peek(); i >= 0 && i < len(ids) {
							scope.Set(ids[i])
							sp.Filter.Set("")
						}
					})
				tabs.List.Children(func() {
					for i, id := range ids {
						idx := i
						label := locales.ModelFavorites()
						if id != favoritesScope {
							label = theme.VendorDisplayName(id)
						}
						active := func() bool { return sel.Get() == idx }
						tab := tabs.Tab().Key(k+"model-scope:"+id).Label(label).Tooltip(label).
							Style(
								s.Width(theme.ControlMD),
								s.Height(theme.ControlMD),
								s.Radius(theme.RadiusSM),
								s.NoShrink(true),
								s.Justify(s.Center),
								s.Align(s.Center),
								s.Cursor(s.CursorPointer),
								s.Hover(s.Background(theme.HoverBg)),
								s.Background(func() s.Color {
									if active() {
										return theme.SelectedBg
									}
									return s.Transparent
								}),
							)
						tab.Children(func() {
							if id == favoritesScope {
								ui.DynamicOn(active, func(on bool) {
									col := s.Palette.TextMuted
									if on {
										col = s.Palette.Warning
									}
									theme.Glyph("star", theme.IconLG, col)
								})
								return
							}
							theme.VendorLogo(id, theme.IconLG)
						})
					}
				})
			})
		})
		if sp.OnReset != nil {
			theme.SmallIconButton("undo-2", locales.ModelResetDefault()).Key(k + "model-reset").
				Style(s.NoShrink(true)).
				Disabled(sp.IsDefault).
				OnClick(sp.OnReset)
		}
	})
}

func viewModelSearchSlot(ts *theme.ThemeState, sp ModelPickerSpec) {
	k := sp.KeyPrefix
	ui.Row().Style(s.Width(s.Fill), s.Height(theme.ControlXL), s.Padding(0, theme.Space3), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		theme.StaticIcon("search", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		kit.TextInput(sp.Filter).
			Placeholder(locales.ModelSearchPlaceholder()).
			Key(k+"model-filter").
			Label(locales.ModelSearchLabel()).
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Background(s.Transparent),
				s.Padding(theme.Space1, 0),
				theme.Text(theme.TextMD),
			)
		ui.Show(func() bool { return strings.TrimSpace(sp.Filter.Get()) != "" }, func() {
			clearBtn := ui.ButtonBase().Key(k+"model-filter-clear").Label(locales.CommonClearSearch()).
				Style(
					s.Width(theme.ControlSM),
					s.Height(theme.ControlSM),
					s.Radius(theme.RadiusFull),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Hover(s.Background(theme.HoverBg)),
				)
			clearBtn.Children(func() {
				theme.MutedGlyphFor(clearBtn, "x", theme.IconLG)
			})
			clearBtn.OnClick(func() {
				sp.Filter.Set("")
			})
		})
	})
}

func modelRows(models []gateway.ModelMetadata, query, scope string, cur gateway.ModelRef, favorite func(gateway.ModelMetadata) bool) []modelRow {
	var rows, favs []modelRow
	var providers []string
	groups := make(map[string][]modelRow)
	for _, m := range models {
		if !matchesModelQuery(m, query) {
			continue
		}
		id := m.Provider + "/" + m.ID
		row := modelRow{provider: m.Provider, model: m, active: m.Provider == cur.Provider && m.ID == cur.ID, fav: favorite(m)}
		switch {
		case query == "":
			if (scope == favoritesScope && row.fav) || (scope != favoritesScope && m.Provider == scope) {
				row.key = "s:" + id
				rows = append(rows, row)
			}
		case row.fav:
			row.key = "f:" + id
			favs = append(favs, row)
		default:
			row.key = "m:" + id
			if _, ok := groups[m.Provider]; !ok {
				providers = append(providers, m.Provider)
			}
			groups[m.Provider] = append(groups[m.Provider], row)
		}
	}
	if len(favs) > 0 {
		rows = append(rows, modelRow{key: "pgrp:", header: true, provider: favoritesScope})
		rows = append(rows, favs...)
	}
	for _, id := range providers {
		rows = append(rows, modelRow{key: "pgrp:" + id, header: true, provider: id})
		rows = append(rows, groups[id]...)
	}
	return rows
}

func viewModelGroupsList(ts *theme.ThemeState, hub *session.Hub, sp ModelPickerSpec, scope *ui.Signal[string]) {
	query := func() string { return strings.ToLower(strings.TrimSpace(sp.Filter.Get())) }
	rows := ui.NewMemoFunc(func() []modelRow {
		sp.Rev()
		return modelRows(hub.AvailableModels(), query(), scope.Get(), sp.Current(), func(m gateway.ModelMetadata) bool {
			return session.IsFavoriteModel(hub.Prefs, m.Provider, m.ID)
		})
	}, nil)
	ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
		list := ui.List(rows, func(r modelRow) string { return r.key }, func(r modelRow, _ ui.ListRow) {
			if r.header {
				viewModelGroupHeader(sp, r.provider)
				return
			}
			viewModelRow(ts, hub, sp, r)
		}).
			EstimatedRowHeight(theme.ControlXL).
			Label(locales.ModelPickerTooltip())
		list.Key(sp.KeyPrefix + "model-picker-scroll")
		list.Style(s.Width(s.Fill), s.Height(s.Auto), s.MaxHeight(300), s.Padding(theme.Space1), s.Gap(theme.SpaceHalf))
		ui.Watch(func() string { return scope.Get() + "\x00" + query() }, func(_, _ string) {
			if len(rows.Peek()) > 0 {
				list.ScrollTo(0, s.Start)
			}
		})
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space1)).Children(func() {
			ui.Dynamic(func() {
				sp.Rev()
				viewModelListEmpty(hub.AvailableModels(), sp, scope)
			})
		})
	})
}

func viewModelGroupHeader(sp ModelPickerSpec, provider string) {
	ui.Row().Key(sp.KeyPrefix+"pgrp:"+provider).Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space3, theme.Space1, theme.Space3), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		label := locales.ModelFavorites()
		if provider == favoritesScope {
			theme.Glyph("star", theme.IconMD, s.Palette.Warning).Style(theme.TextIcon(theme.TextSM))
		} else {
			theme.VendorLogo(provider, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
			label = theme.VendorDisplayName(provider)
		}
		ui.Text(label).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.TextMuted))
	})
}

func viewModelListEmpty(models []gateway.ModelMetadata, sp ModelPickerSpec, scope *ui.Signal[string]) {
	rawQ := strings.TrimSpace(sp.Filter.Get())
	scoped, sc := rawQ == "", scope.Get()
	if len(models) == 0 && scoped {
		var act *kit.EmptyAction
		if sp.OnConfigure != nil {
			act = &kit.EmptyAction{
				Label: locales.EmptyModelConfigure(),
				Key:   sp.KeyPrefix + "model-configure",
				OnClick: func() {
					sp.Open.Set(false)
					sp.OnConfigure()
				},
			}
		}
		ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space2)).Children(func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:    kit.EmptyCard,
				Kind:    kit.EmptyFirstUse,
				Icon:    "cpu",
				Title:   locales.EmptyModelNone(),
				Primary: act,
			})
		})
		return
	}
	if scoped && sc == favoritesScope {
		providers := modelProviders(models)
		var viewAll *kit.EmptyAction
		if len(providers) > 0 {
			first := providers[0]
			viewAll = &kit.EmptyAction{
				Label:   locales.EmptyViewAll(),
				Key:     sp.KeyPrefix + "model-fav-all",
				OnClick: func() { scope.Set(first) },
			}
		}
		kit.EmptyState(kit.EmptyStateSpec{
			Size:    kit.EmptyRow,
			Kind:    kit.EmptyFirstUse,
			Title:   locales.ModelNoFavorites(),
			Primary: viewAll,
		})
		return
	}
	msg := locales.ModelNoMatch()
	if rawQ != "" {
		msg = locales.EmptyModelNoMatchQuery(rawQ)
	}
	kit.EmptyState(kit.EmptyStateSpec{
		Size:  kit.EmptyMenu,
		Kind:  kit.EmptyNoResults,
		Title: msg,
	})
}

func viewModelRow(ts *theme.ThemeState, hub *session.Hub, sp ModelPickerSpec, r modelRow) {
	m, active, fav := r.model, r.active, r.fav
	rowKey := sp.KeyPrefix + r.key

	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space3),
		s.Radius(theme.RadiusMD),
		s.Gap(theme.Space2),
		s.Align(s.Center),
	}
	if active {
		attrs = append(attrs, s.Background(theme.SelectedBg))
	} else {
		attrs = append(attrs, s.Background(s.Transparent), s.Hover(s.Background(theme.HoverBg)))
	}

	row := ui.Row().Key(rowKey).Style(attrs...)
	row.Children(func() {
		pick := ui.Row().Key("pick:"+rowKey).Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label(m.Provider + "/" + m.ID)
		weight := theme.WeightRegular
		if active {
			weight = theme.WeightMedium
		}
		pick.Children(func() {
			theme.ModelLogo(m.Provider, m.ID, theme.IconMD).Style(theme.ListIcon())
			title := modelDisplayTitle(&m, m.ID)
			kit.MiddleText(title, kit.IDTail(title, 12), func() s.Attr { return s.Of(s.FontSize(ts.FontPx(theme.TextMD)), s.FontWeight(weight)) }, s.TextColor(s.Palette.Text))
		})
		pick.OnClick(func() {
			sp.Open.Set(false)
			sp.OnPick(gateway.ModelRef{Provider: m.Provider, ID: m.ID})
		})

		if active {
			theme.StaticIcon("check", theme.IconMD, s.Palette.Text).Style(theme.TextIcon(theme.TextMD))
		}

		favCol := theme.TextDim
		favLabel := locales.ModelFavorite()
		if fav {
			favCol = s.Palette.Warning
			favLabel = locales.ModelUnfavorite()
		}
		favBtn := kit.SquareButton(favLabel, theme.ControlSM).Key("fav:" + rowKey)
		favBtn.Children(func() {
			theme.GlyphFor(favBtn, "star", theme.IconLG, favCol)
		})
		favBtn.OnClick(func() {
			hub.ToggleFavoriteModel(m.Provider, m.ID)
		})
	})
}

func modelTriggerTitle(hub *session.Hub, cur gateway.ModelRef) (string, bool) {
	meta := findModelMeta(hub.Models, cur)
	if meta == nil {
		return locales.ModelSelectPlaceholder(), false
	}
	return modelDisplayTitle(meta, cur.ID), true
}

func findModelMeta(models []gateway.ModelMetadata, ref gateway.ModelRef) *gateway.ModelMetadata {
	var found *gateway.ModelMetadata
	authenticated := false
	for i := range models {
		m := &models[i]
		if m.Provider == ref.Provider && m.ID == ref.ID && (found == nil || m.Authenticated && !found.Authenticated) {
			found = m
		}
		authenticated = authenticated || m.Authenticated
	}
	if found != nil && authenticated && !found.Authenticated {
		return nil
	}
	return found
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
