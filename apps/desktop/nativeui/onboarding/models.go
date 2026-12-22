package onboarding

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func modelsStep(st *State, act Actions) {
	stepTitle(st, locales.OnboardingModelsTitle(), 152)

	ui.Dynamic(func() {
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
		p, ok := activePill(st)
		providerPillBar(st, act, providerPills(list), st.activeProvider.Get())
		if !ok {
			return
		}
		providerBanner(st, act, p)
		providerInputs(st, act, p)
	})

	stepFooter(st, func() {
		ui.Dynamic(func() {
			if st.defaultModel.Get().ID == "" {
				ghostButton("ob-models-later", locales.OnboardingLater(), func() { st.goStep(st.stepIdx.Peek() + 1) })
			}
			kit.PrimaryButton(locales.OnboardingContinue()).Key("ob-models-next").OnClick(func() {
				st.goStep(st.stepIdx.Peek() + 1)
			})
		})
	})
}

func providerPillBar(st *State, act Actions, pills []gateway.ProviderItem, activeID string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Wrap(true), s.Align(s.Center)).Children(func() {
		for _, prov := range pills {
			item := prov
			active := item.ID == activeID
			bg := theme.SurfaceCard
			border := s.Palette.Border
			bw := float32(1)
			fg := s.Palette.TextMuted
			wt := s.Weight(500)
			if active {
				bg = theme.SelectedBg
				border = s.Palette.Accent
				bw = 1.5
				fg = s.Palette.Text
				wt = s.Weight(600)
			}
			ui.ButtonBase().Key("ob-prov:"+item.ID).Label(item.Name).Style(
				s.Height(theme.ControlLG),
				s.Padding(0, theme.Space3),
				s.Gap(theme.Space2),
				s.Radius(theme.RadiusLG),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Background(bg),
				s.BorderWidth(bw),
				s.BorderColor(border),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() { selectProvider(st, act, item.ID) }).Children(func() {
				if item.Kind == kindNewCustom || (item.Kind == "custom" && theme.VendorFamily(item.ID) != "ollama") {
					theme.StaticIcon("plug", 14, fg)
				} else {
					theme.VendorLogo(item.ID, 14)
				}
				ui.Text(item.Name).Style(theme.Text(theme.TextMD), s.FontWeight(wt), s.TextColor(fg))
				if item.Status.Configured {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(theme.RadiusFull), s.Background(s.Palette.Success))
				}
			})
		}
	})
}

func bannerBox(children func()) {
	ui.Column().Key("ob-banner").Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SelectedBg.Alpha(0.65)),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Accent.Alpha(0.32)),
	).Children(children)
}

func providerBanner(st *State, act Actions, p gateway.ProviderItem) {
	login := st.login.Get()
	if login.providerID == p.ID && login.kind == "oauth" && login.phase != "idle" {
		bannerBox(func() { oauthProgress(st, act, login) })
		return
	}
	if p.Status.Configured {
		src := sourceLabel(p.Status.Source)
		if src == "" {
			return
		}
		bannerBox(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				theme.StaticIcon("key-round", 16, s.Palette.Accent)
				ui.Text(locales.OnboardingDetected(src)).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				ui.Row().Style(s.Gap(theme.Space1), s.Padding(theme.Space1, theme.Space2), s.Radius(theme.RadiusSM), s.Background(theme.SuccessSubtle), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					theme.StaticIcon("check", 12, s.Palette.Success)
					ui.Text(locales.OnboardingConnected()).Style(theme.Text(theme.TextSM), s.FontWeight(600), s.TextColor(s.Palette.Success))
				})
			})
		})
		return
	}
	if !p.Capabilities.OAuth {
		return
	}
	bannerBox(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("key-round", 16, s.Palette.Accent)
			ui.Text(locales.OnboardingOauthHint(p.Name)).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.PrimaryButton(locales.OnboardingOauthStart()).Key("ob-oauth-start").OnClick(func() {
				startLogin(st, act, p.ID, "oauth", "")
			})
		})
	})
}

func oauthProgress(st *State, act Actions, login loginState) {
	status := locales.OnboardingOauthWaiting()
	col := theme.Cyan
	if login.phase == "error" {
		status = login.errText
		if status == "" {
			status = locales.ProviderLoginInterrupted()
		}
		col = theme.DangerSolid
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
			Style(s.Grow(1), s.MinWidth(0), s.Height(theme.ControlLG), s.Font(monoFont(act)), theme.Text(theme.TextMD), s.Background(s.Transparent), s.BorderWidth(0))
		icon := "eye"
		if visible {
			icon = "eye-off"
		}
		miniIconButton("ob-toggle-key", icon, locales.OnboardingToggleKey(), false, func() {
			st.keyVisible.Set(!st.keyVisible.Peek())
		})
	})
}

func pingButton(st *State, act Actions, p gateway.ProviderItem) {
	ping := st.ping.Get()
	label := locales.OnboardingPing()
	iconCol := s.Palette.Accent
	textCol := s.Palette.Text
	switch ping.phase {
	case "running":
		label, iconCol, textCol = ping.text, theme.Cyan, theme.Cyan
	case "ok":
		label, iconCol, textCol = ping.text, s.Palette.Success, s.Palette.Success
	}
	ui.ButtonBase().Key("ob-ping").Label(locales.OnboardingPing()).Disabled(ping.phase == "running").Style(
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
