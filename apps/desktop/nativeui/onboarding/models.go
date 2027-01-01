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
	if login := st.login.Get(); login.kind == "oauth" || !interactiveLogin(login, p.ID) {
		providerInputs(st, act, p)
	}

	if st.defaultModel.Get().ID != "" && p.Status.Configured {
		stepFooter(func() {
			kit.PrimaryButton(locales.OnboardingContinue()).Key("ob-models-next").OnClick(func() {
				st.goStep(st.stepIdx.Peek() + 1)
			})
		})
	}
}

func providerGrid(st *State, act Actions, pills []gateway.ProviderItem, activeID string) {
	var tiles []func()
	for _, item := range pills {
		tiles = append(tiles, func() {
			tile := gridTile("ob-prov:"+item.ID, item.Name, item.ID == activeID, func() {
				selectProvider(st, act, item.ID)
			})
			tile.Children(func() {
				providerIcon(item, theme.TextMD)
				ui.Text(item.Name).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				if item.Status.Configured {
					theme.StaticIcon("check", theme.IconMD, s.Palette.Success).Style(theme.TextIcon(theme.TextMD))
				}
			})
		})
	}
	tiles = append(tiles, func() {
		gridTile("ob-providers-more", locales.OnboardingMoreProviders(), false, func() { st.providerPalette.Open.Set(true) }).Children(func() {
			theme.StaticIcon("ellipsis", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
			ui.Text(locales.OnboardingMoreProviders()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
	})
	ui.Column().Key("ob-providers").Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Margin(0, 0, theme.Space1, 0)).Children(func() {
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
		theme.ModelLogo(p.ID, m.ID, theme.IconMD).Style(theme.TextIcon(theme.TextLG))
		ui.Text(modelTitle(m)).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
	})
}

func modelTitle(m gateway.ProviderModelItem) string {
	if m.Name != "" {
		return m.Name
	}
	return m.ID
}

func providerPalette(st *State, act Actions) {
	items := func() []kit.PaletteItem {
		query := strings.ToLower(strings.TrimSpace(st.providerPalette.Query.Get()))
		var out []kit.PaletteItem
		for _, p := range rankedProviders(st.providers.Get()) {
			if !strings.Contains(strings.ToLower(p.Name+" "+p.ID), query) {
				continue
			}
			item := kit.PaletteItem{
				ID:    p.ID,
				Title: p.Name,
				Icon:  func() { providerIcon(p, theme.TextLG) },
			}
			if methods := authMethods(p); methods != "" {
				item.Detail = func() {
					ui.Text(methods).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				}
			}
			if p.Status.Configured {
				item.Trailing = func(ui.ListRow) {
					ui.Text(locales.OnboardingConnected()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Success))
				}
			}
			out = append(out, item)
		}
		return out
	}
	kit.CommandPalette(st.providerPalette, kit.PaletteOptions{
		Label:       locales.ProviderSearch,
		Placeholder: locales.ProviderSearch,
		Empty:       func() string { return locales.ProviderNoMatch(strings.TrimSpace(st.providerPalette.Query.Peek())) },
		TextSize:    func() float32 { return act.ThemeState.FontPx(theme.TextLG) },
	}, items, func(id string) {
		list := st.providers.Peek()
		if i := slices.IndexFunc(list, func(p gateway.ProviderItem) bool { return p.ID == id }); i >= 0 {
			authenticateProvider(st, act, list[i])
		}
	})
}

func authMethods(p gateway.ProviderItem) string {
	var methods []string
	if p.Capabilities.OAuth {
		methods = append(methods, locales.ProviderOauth())
	}
	if p.Capabilities.APIKey {
		methods = append(methods, locales.ProviderApiKey())
	}
	if len(methods) == 0 && p.Capabilities.Ambient {
		methods = append(methods, locales.ProviderAmbient())
	}
	return strings.Join(methods, " · ")
}

func providerIcon(p gateway.ProviderItem, textSize float32) {
	if p.Kind == kindNewCustom || (p.Kind == "custom" && theme.VendorFamily(p.ID) != "ollama") {
		theme.StaticIcon("plug", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(textSize))
		return
	}
	theme.VendorLogo(p.ID, theme.IconMD).Style(theme.TextIcon(textSize))
}

func rankedProviders(list []gateway.ProviderItem) []gateway.ProviderItem {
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

func providerAuth(st *State, act Actions, p gateway.ProviderItem) {
	login := st.login.Get()
	if interactiveLogin(login, p.ID) {
		ui.Column().Key("ob-login").Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() { loginProgress(st, act, login) })
		return
	}
	if p.Status.Configured {
		if src := sourceLabel(p.Status.Source); src != "" {
			ui.Row().Key("ob-detected").Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				theme.StaticIcon("check", theme.IconMD, s.Palette.Success).Style(theme.TextIcon(theme.TextMD))
				ui.Text(locales.OnboardingDetected(src)).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		}
		return
	}
	if p.Capabilities.OAuth {
		kit.PrimaryButton(locales.OnboardingOauthSignIn(p.Name)).Key("ob-oauth-start").Style(s.Width(s.Fill)).OnClick(func() {
			expectConnection(st, p.ID)
			startLogin(st, act, p.ID, "oauth", "")
		})
	}
}

func loginProgress(st *State, act Actions, login loginState) {
	status := ""
	col := theme.Cyan
	switch {
	case login.kind == "oauth":
		status = locales.OnboardingOauthWaiting()
	case login.answered && login.prompt == nil:
		status = locales.ProviderVerifyingKey()
	}
	if login.phase == "error" {
		status = login.errText
		if status == "" {
			status = locales.ProviderLoginInterrupted()
		}
		col = s.Palette.Danger
	}
	if status != "" {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			if login.phase == "running" {
				kit.Spinner(theme.IconMD, theme.Cyan).Label(locales.OnboardingInstallingLabel()).Style(theme.TextIcon(theme.TextMD))
			} else {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(theme.RadiusXS), s.Background(col))
			}
			ui.Text(status).Selectable().Style(theme.Text(theme.TextMD), s.TextColor(col), s.Grow(1), s.MinWidth(0))
			for i, code := range login.deviceCodes {
				text := code
				ui.Row().Key(fmt.Sprintf("ob-oauth-code:%d", i)).Style(s.Padding(theme.Space1, theme.Space2), s.Gap(theme.Space2), s.Radius(theme.RadiusSM), s.Background(theme.SubtleBg), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					ui.Text(text).Style(s.Font(monoFont(act)), theme.Text(theme.TextSM), s.FontWeight(theme.WeightSemibold), s.TextColor(theme.Cyan))
					theme.SmallCopyIconButton(func() {
						if act.CopyText != nil {
							act.CopyText(text)
						}
					})
				})
			}
		})
	}
	if login.instruction != "" {
		ui.Text(login.instruction).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
	}
	if pr := login.prompt; pr != nil {
		ui.Text(pr.Message).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium))
		if pr.Type == "select" && len(pr.Options) > 0 {
			promptSelect(st, pr)
		} else {
			inp := kit.TextInput(st.promptInput).Placeholder(pr.Placeholder).OnSubmit(func() {
				if v := strings.TrimSpace(st.promptInput.Peek()); v != "" {
					respondLogin(st, act, v)
				}
			})
			if pr.Type == "secret" {
				inp.Password(true)
			}
			field := inp.Key("ob-login-prompt:" + pr.ID).Label(pr.Message).Style(s.Width(s.Fill))
			if pr.Type == "secret" {
				field.OnFocus(st.keyFocused.Set)
			}
			field.Focus()
		}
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

func promptSelect(st *State, pr *gateway.LoginPrompt) {
	labels := make([]string, len(pr.Options))
	current := pr.Options[0].Label
	for i, opt := range pr.Options {
		labels[i] = opt.Label
		if opt.ID == st.promptInput.Peek() {
			current = opt.Label
		}
	}
	selected := ui.NewSignal(current)
	kit.Select(selected, labels).Key("ob-login-select:" + pr.ID).Label(pr.Message).Style(s.Width(s.Fill)).OnChange(func() {
		if i := slices.Index(labels, selected.Peek()); i >= 0 {
			st.promptInput.Set(pr.Options[i].ID)
		}
	})
}

func fieldLabel(text string) {
	ui.Text(text).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold))
}

func clearPingError(st *State) {
	if st.ping.Peek().phase == "error" {
		st.ping.Set(pingState{})
	}
}

func missingField(st *State, sig *ui.Signal[string]) bool {
	return st.ping.Get().phase == "error" && strings.TrimSpace(sig.Get()) == ""
}

func monoInput(st *State, act Actions, sig *ui.Signal[string], placeholder, key, label string) ui.Element {
	field := kit.TextInput(sig).Placeholder(placeholder).Key(key).Label(label).Style(
		s.Width(s.Fill),
		s.Height(theme.ControlLG),
		s.Radius(theme.RadiusMD),
		s.Font(monoFont(act)),
		theme.Text(theme.TextSM),
	)
	field.OnChange(func() { clearPingError(st) })
	return field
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
				monoInput(st, act, st.baseURLDraft, placeholder, "ob-baseurl", label).Invalid(func() bool {
					return p.Kind == kindNewCustom && missingField(st, st.baseURLDraft)
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				fieldLabel(locales.OnboardingModelID())
				monoInput(st, act, st.modelDraft, "qwen3-coder", "ob-model-id", locales.OnboardingModelID()).Invalid(func() bool {
					return isNewProvider(p) && missingField(st, st.modelDraft)
				})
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
				ui.DynamicOn(st.ping.Get, func(ping pingState) { pingButton(st, act, p, ping) })
			})
			ui.DynamicOn(st.ping.Get, func(ping pingState) {
				if ping.phase == "error" {
					errorText(ping.text)
				}
			})
		})
	})
}

func keyInput(st *State, act Actions, p gateway.ProviderItem) {
	visible := st.keyVisible.Get()
	placeholder := "sk-…"
	if p.Status.Hint != nil && *p.Status.Hint != "" {
		placeholder = "••••••••••••" + *p.Status.Hint
	}
	invalid := func() bool {
		if st.ping.Get().phase != "error" {
			return false
		}
		return !isNewProvider(p) || strings.TrimSpace(st.modelDraft.Get()) != "" && (p.Kind == kindNewLocal || strings.TrimSpace(st.baseURLDraft.Get()) != "")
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
		s.Hover(s.BorderColor(theme.FieldHover)),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		s.Invalid(s.BorderColor(s.Palette.Danger)),
		s.Align(s.Center),
	).Invalid(invalid).Children(func() {
		field := ui.TextInputBase(st.keyDraft).
			Password(!visible).
			Placeholder(placeholder).
			OnSubmit(func() { connectProvider(st, act, p) }).
			Key("ob-apikey-input").
			Label(locales.ProviderApiKey()).
			Style(s.Grow(1), s.MinWidth(0), s.Height(theme.ControlLG), s.Padding(0, theme.Space2), s.Font(monoFont(act)), theme.Text(theme.TextMD)).
			OnFocus(st.keyFocused.Set)
		field.Invalid(invalid)
		field.OnChange(func() { clearPingError(st) })
		icon := "eye"
		if visible {
			icon = "eye-off"
		}
		theme.SmallIconButton(icon, locales.OnboardingToggleKey()).Key("ob-toggle-key").OnClick(func() {
			st.keyVisible.Set(!st.keyVisible.Peek())
		})
	})
}

func pingButton(st *State, act Actions, p gateway.ProviderItem, ping pingState) {
	label := locales.OnboardingConnect()
	if p.Status.Configured {
		label = locales.OnboardingPing()
	}
	iconCol := theme.AccentInk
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
			kit.Spinner(theme.IconMD, theme.Cyan).Label(locales.OnboardingInstallingLabel()).Style(theme.TextIcon(theme.TextMD))
		} else {
			theme.StaticIcon("zap", theme.IconMD, iconCol).Style(theme.TextIcon(theme.TextMD))
		}
		ui.Text(label).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(textCol))
	})
}
