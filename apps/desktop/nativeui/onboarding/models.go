package onboarding

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func modelsStep(st *State, act Actions) {
	list := st.providers.Get()
	if len(list) == 0 {
		if st.providersErr.Get() != "" {
			kit.EmptyState(kit.EmptyStateSpec{
				Key:   "ob-providers-failed",
				Size:  kit.EmptyCard,
				Kind:  kit.EmptyFailed,
				Icon:  "circle-alert",
				Title: locales.EmptyOnboardingProvidersFailed(),
				Primary: &kit.EmptyAction{
					Label:   locales.CommonRetry(),
					Key:     "ob-providers-retry",
					Retry:   true,
					Busy:    st.providersLoading.Get,
					OnClick: func() { loadProviders(st, act, "") },
				},
			})
			return
		}
		kit.Skeleton(kit.SkeletonPills)
		return
	}
	active := st.activeProvider.Get()
	providerGrid(st, act, providerPills(list, active), active)
	p, ok := activePill(st)
	if !ok {
		return
	}
	if m, ok := chosenModel(st, p.ID); ok {
		chosenModelRow(p, m)
	}
	providerAuth(st, act, p)
	providerInputs(st, act, p)

	if st.defaultModel.Get().ID != "" && p.Status.Configured {
		stepFooter(func() {
			kit.PrimaryButton(locales.OnboardingContinue()).Key("ob-models-next").OnClick(func() {
				st.goStep(st.stepIdx.Peek() + 1)
			})
		})
	}
}

func providerGrid(st *State, act Actions, pills []gateway.ProviderItem, activeID string) {
	var known, others []func()
	for _, item := range pills {
		tile := func() {
			tile := gridTile("ob-prov:"+item.ID, item.Name, item.ID == activeID, func() {
				st.wantedModel.Set(gateway.DefaultModelView{})
				selectProvider(st, act, item.ID)
			})
			tile.Children(func() {
				if item.Kind == kindNewCustom || (item.Kind == "custom" && theme.VendorFamily(item.ID) != "ollama") {
					theme.StaticIcon("plug", 16, s.Palette.TextMuted)
				} else {
					theme.VendorLogo(item.ID, 16)
				}
				ui.Text(item.Name).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				if item.Status.Configured {
					theme.StaticIcon("check", 14, s.Palette.Success)
				}
			})
		}
		if item.Kind == kindNewCustom {
			others = append(others, tile)
		} else {
			known = append(known, tile)
		}
	}
	others = append(others, func() {
		gridTile("ob-models-more", locales.OnboardingMoreModels(), false, func() { st.modelPalette.Open.Set(true) }).Children(func() {
			theme.StaticIcon("ellipsis", 16, s.Palette.TextMuted)
			ui.Text(locales.OnboardingMoreModels()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
	})
	ui.Column().Key("ob-providers").Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		tileGroup(known)
		tileGroup(others)
	})
}

func tileGroup(tiles []func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		for pair := range slices.Chunk(tiles, 2) {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				for _, tile := range pair {
					tile()
				}
				if len(pair) == 1 {
					ui.Box().Style(s.Grow(1), s.Basis(0), s.Padding(0, theme.Space3), s.BorderWidth(1), s.BorderColor(s.Transparent))
				}
			})
		}
	})
}

func gridTile(key, label string, active bool, onClick func()) ui.Element {
	bg, border := s.Transparent, s.Palette.Border
	if active {
		bg, border = theme.SelectedBg, s.Palette.Accent
	}
	return ui.ButtonBase().Key(key).Label(label).Style(
		s.Grow(1),
		s.Basis(0),
		s.MinWidth(0),
		s.Height(theme.ControlXL),
		s.Padding(0, theme.Space3),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusLG),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick)
}

func chosenModelRow(p gateway.ProviderItem, m gateway.ProviderModelItem) {
	ui.Row().Key("ob-chosen-model").Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		theme.ModelLogo(p.ID, m.ID, 16)
		ui.Text(modelTitle(m)).Style(theme.Text(theme.TextLG), s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
	})
}

func modelTitle(m gateway.ProviderModelItem) string {
	if m.Name != "" {
		return m.Name
	}
	return m.ID
}

func modelPalette(st *State, act Actions) {
	refs := map[string]gateway.DefaultModelView{}
	items := func() []kit.PaletteItem {
		clear(refs)
		query := strings.ToLower(strings.TrimSpace(st.modelPalette.Query.Get()))
		current := st.wantedModel.Get()
		if current.ID == "" {
			current = st.defaultModel.Get()
		}
		var out []kit.PaletteItem
		for _, p := range modelProviders(st.providers.Get()) {
			for _, m := range p.Models {
				title := modelTitle(m)
				if !m.Enabled || !matchesModel(query, p, m) {
					continue
				}
				ref := gateway.DefaultModelView{Provider: p.ID, ID: m.ID}
				id := p.ID + "/" + m.ID
				refs[id] = ref
				item := kit.PaletteItem{
					ID:    id,
					Title: title,
					Icon:  func() { theme.ModelLogo(p.ID, m.ID, 18) },
					Detail: func() {
						ui.Text(p.Name).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					},
				}
				switch {
				case ref.Provider == current.Provider && ref.ID == current.ID:
					item.Trailing = func(ui.ListRow) { theme.StaticIcon("check", 16, s.Palette.Accent) }
				case p.Status.Configured:
					item.Trailing = func(ui.ListRow) {
						ui.Text(locales.OnboardingConnected()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Success))
					}
				}
				out = append(out, item)
			}
		}
		return out
	}
	kit.CommandPalette(st.modelPalette, kit.PaletteOptions{
		Label:       locales.ModelSearchLabel,
		Placeholder: locales.ModelSearchPlaceholder,
		Empty: func() string {
			if query := strings.TrimSpace(st.modelPalette.Query.Peek()); query != "" {
				return locales.EmptyModelNoMatchQuery(query)
			}
			return locales.EmptyModelNone()
		},
		TextSize: func() float32 { return act.ThemeState.FontPx(theme.TextLG) },
	}, items, func(id string) {
		if ref, ok := refs[id]; ok {
			pickModel(st, act, ref)
		}
	})
}

func modelProviders(list []gateway.ProviderItem) []gateway.ProviderItem {
	rank := func(p gateway.ProviderItem) int {
		if p.Status.Configured {
			return -1
		}
		family := theme.VendorFamily(p.ID)
		if i := slices.IndexFunc(providerPriority, func(id string) bool { return theme.VendorFamily(id) == family }); i >= 0 {
			return i
		}
		return len(providerPriority)
	}
	return slices.SortedStableFunc(slices.Values(list), func(a, b gateway.ProviderItem) int { return rank(a) - rank(b) })
}

func matchesModel(query string, p gateway.ProviderItem, m gateway.ProviderModelItem) bool {
	text := strings.ToLower(p.Name + " " + p.ID + " " + m.Name + " " + m.ID)
	for _, word := range strings.Fields(query) {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

func providerAuth(st *State, act Actions, p gateway.ProviderItem) {
	login := st.login.Get()
	if login.providerID == p.ID && login.kind == "oauth" && login.phase != "idle" {
		ui.Column().Key("ob-oauth").Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() { oauthProgress(st, act, login) })
		return
	}
	if p.Status.Configured {
		if src := sourceLabel(p.Status.Source); src != "" {
			ui.Row().Key("ob-detected").Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				theme.StaticIcon("check", 16, s.Palette.Success)
				ui.Text(locales.OnboardingDetected(src)).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		}
		return
	}
	if p.Capabilities.OAuth {
		kit.PrimaryButton(locales.OnboardingOauthSignIn(p.Name)).Key("ob-oauth-start").Style(s.Width(s.Fill)).OnClick(func() {
			st.advanceOnOK = true
			startLogin(st, act, p.ID, "oauth", "")
		})
	}
}

func oauthProgress(st *State, act Actions, login loginState) {
	status := locales.OnboardingOauthWaiting()
	col := theme.Cyan
	if login.phase == "error" {
		status = login.errText
		if status == "" {
			status = locales.ProviderLoginInterrupted()
		}
		col = s.Palette.Danger
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		if login.phase == "running" {
			ringSpinner(13, theme.Cyan)
		} else {
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(theme.RadiusXS), s.Background(col))
		}
		ui.Text(status).Selectable().Style(theme.Text(theme.TextMD), s.TextColor(col), s.Grow(1), s.MinWidth(0))
		for i, code := range login.deviceCodes {
			text := code
			ui.Row().Key(fmt.Sprintf("ob-oauth-code:%d", i)).Style(s.Padding(theme.Space1, theme.Space2), s.Gap(theme.Space2), s.Radius(theme.RadiusSM), s.Background(theme.CodeSurfaceBg), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Text(text).Style(s.Font(monoFont(act)), theme.Text(theme.TextSM), s.FontWeight(600), s.TextColor(theme.Cyan))
				theme.SmallCopyIconButton(func() {
					if act.CopyText != nil {
						act.CopyText(text)
					}
				})
			})
		}
	})
	if login.instruction != "" {
		ui.Text(login.instruction).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
	}
	if pr := login.prompt; pr != nil {
		ui.Text(pr.Message).Style(theme.Text(theme.TextMD), s.FontWeight(500))
		inp := ui.TextInput(st.promptInput).Placeholder(pr.Placeholder).OnSubmit(func() {
			if v := strings.TrimSpace(st.promptInput.Peek()); v != "" {
				respondLogin(st, act, v)
			}
		})
		if pr.Type == "secret" {
			inp.Password(true)
		}
		inp.Key("ob-login-prompt").Label(pr.Message).Style(s.Width(s.Fill))
		if pr.Type == "manual_code" {
			ui.Text(locales.ProviderPasteHint()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Justify(s.End)).Children(func() {
		if len(login.links) > 0 && act.OpenExternal != nil {
			link := login.links[len(login.links)-1]
			kit.SecondaryButton(locales.ProviderOpenAuthPage()).Key("ob-oauth-open").OnClick(func() { act.OpenExternal(link) })
		}
		kit.SecondaryButton(locales.CommonCancel()).Key("ob-oauth-cancel").OnClick(func() { cancelLogin(st, act) })
		if login.prompt != nil {
			kit.PrimaryButton(locales.ProviderProceed()).Key("ob-login-submit").Disabled(func() bool {
				return strings.TrimSpace(st.promptInput.Get()) == ""
			}).OnClick(func() {
				if v := strings.TrimSpace(st.promptInput.Peek()); v != "" {
					respondLogin(st, act, v)
				}
			})
		}
	})
}

func fieldLabel(text string) {
	ui.Text(text).Style(theme.Text(theme.TextMD), s.FontWeight(600))
}

func monoInput(act Actions, sig *ui.Signal[string], placeholder, key, label string) {
	ui.TextInput(sig).Placeholder(placeholder).Key(key).Label(label).Style(
		s.Width(s.Fill),
		s.Height(theme.ControlLG),
		s.Radius(theme.RadiusMD),
		s.Font(monoFont(act)),
		theme.Text(theme.TextSM),
	)
}

func providerInputs(st *State, act Actions, p gateway.ProviderItem) {
	local := p.Kind == kindNewLocal || (p.Kind == "custom" && theme.VendorFamily(p.ID) == "ollama")
	custom := isNewProvider(p) || p.Kind == "custom"
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		if custom {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				label := locales.ProviderBaseUrl()
				if local {
					label = locales.OnboardingServiceURL()
				}
				fieldLabel(label)
				placeholder := "https://api.example.com/v1"
				if local {
					placeholder = localDefault
				}
				monoInput(act, st.baseURLDraft, placeholder, "ob-baseurl", label)
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				fieldLabel(locales.OnboardingModelID())
				monoInput(act, st.modelDraft, "qwen3-coder", "ob-model-id", locales.OnboardingModelID())
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			showKey := !local && (custom || p.Capabilities.APIKey)
			if showKey {
				fieldLabel(locales.ProviderApiKey())
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				if showKey {
					keyInput(st, act, p)
				} else {
					ui.Spacer()
				}
				pingButton(st, act, p)
			})
			if ping := st.ping.Get(); ping.phase == "error" {
				errorText(ping.text)
			}
		})
	})
}

func keyInput(st *State, act Actions, p gateway.ProviderItem) {
	visible := st.keyVisible.Get()
	placeholder := "sk-…"
	if p.Status.Hint != nil && *p.Status.Hint != "" {
		placeholder = "••••••••••••" + *p.Status.Hint
	}
	ui.Row().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(theme.ControlXL),
		s.Padding(0, theme.Space2, 0, theme.SpaceHalf),
		s.Radius(theme.RadiusMD),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Align(s.Center),
	).Children(func() {
		ui.TextInput(st.keyDraft).
			Password(!visible).
			Placeholder(placeholder).
			OnSubmit(func() { connectProvider(st, act, p) }).
			Key("ob-apikey-input").
			Label(locales.ProviderApiKey()).
			Style(s.Grow(1), s.MinWidth(0), s.Height(theme.ControlLG), s.Font(monoFont(act)), theme.Text(theme.TextMD), s.Background(s.Transparent), s.BorderWidth(0)).
			OnFocus(st.keyFocused.Set)
		icon := "eye"
		if visible {
			icon = "eye-off"
		}
		theme.SmallIconButton(icon, locales.OnboardingToggleKey()).Key("ob-toggle-key").OnClick(func() {
			st.keyVisible.Set(!st.keyVisible.Peek())
		})
	})
}

func pingButton(st *State, act Actions, p gateway.ProviderItem) {
	ping := st.ping.Get()
	label := locales.OnboardingConnect()
	if p.Status.Configured {
		label = locales.OnboardingPing()
	}
	iconCol := s.Palette.Accent
	textCol := s.Palette.Text
	switch ping.phase {
	case "running":
		label, iconCol, textCol = ping.text, theme.Cyan, theme.Cyan
	case "ok":
		label, iconCol, textCol = ping.text, s.Palette.Success, s.Palette.Success
	}
	ui.ButtonBase().Key("ob-ping").Label(label).Disabled(ping.phase == "running").Style(
		s.Height(theme.ControlXL),
		s.Padding(0, theme.Space3),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusMD),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(theme.HoverBg)),
		s.NoShrink(true),
	).OnClick(func() { connectProvider(st, act, p) }).Children(func() {
		if ping.phase == "running" {
			ringSpinner(13, theme.Cyan)
		} else {
			theme.StaticIcon("zap", 14, iconCol)
		}
		ui.Text(label).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(textCol))
	})
}
