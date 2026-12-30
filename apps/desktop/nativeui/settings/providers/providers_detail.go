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

func viewProviderDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, prov gateway.ProviderItem) {
	pui := st.UI
	ui.Column().Key("provider-detail:"+prov.ID).Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		shared.SplitPanePadding(),
		s.Gap(theme.Space3),
	).Children(func() {
		viewProviderHeader(ts, st, prov)
		viewProviderConnection(ts, st, hub, act, prov)
		ui.Dynamic(func() {
			pui.LoginRev.Get()
			if pui.Login.Phase != "idle" && pui.Login.ProviderID == prov.ID {
				viewProviderLoginPanel(ts, st, hub, act, pui.Login)
			}
		})
		if prov.Status.Configured {
			viewProviderModelsSection(ts, st, hub, prov)
		} else if len(prov.Models) > 0 {
			viewProviderModelsPreview(ts, prov)
		}
	})
}

func logoBox(logo func()) {
	ui.Box().Style(
		s.Width(theme.ControlXL),
		s.Height(theme.ControlXL),
		s.Radius(theme.RadiusMD),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(logo)
}

func textButton(key, icon, label string, onClick func()) {
	btn := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(theme.ControlMD), s.Padding(0, theme.Space2), s.Radius(theme.RadiusSM), s.Gap(theme.Space1), s.Align(s.Center),
		s.Cursor(s.CursorPointer), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick)
	btn.Children(func() {
		if icon != "" {
			theme.StaticIcon(icon, theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
		}
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
	})
}

func viewProviderHeader(ts *theme.ThemeState, st *State, prov gateway.ProviderItem) {
	pui := st.UI
	ui.Row().Key("phead:"+prov.ID).Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		logoBox(func() { theme.VendorLogo(prov.ID, theme.IconXL) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				kit.CutTip(ui.Text(prov.Name).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.SingleLine(true), s.MinWidth(0)))
				ui.Dynamic(func() {
					pui.LoginRev.Get()
					switch {
					case pui.Login.Phase == "running" && pui.Login.ProviderID == prov.ID:
						kit.Tag(locales.ProviderStatusAuthorizing(), theme.Cyan, theme.CyanSubtle)
					case prov.Status.Configured:
						kit.Tag(locales.ProviderStatusConnected(), s.Palette.Success, theme.SuccessSubtle)
					default:
						kit.Tag(locales.ProviderStatusDisconnected(), s.Palette.TextMuted, s.Palette.SurfaceHover)
					}
				})
				if prov.Kind == "custom" {
					kit.Tag(locales.ProviderGroupCustom(), s.Palette.TextMuted, s.Palette.SurfaceHover)
				}
			})
			if prov.BaseURL != "" && prov.Kind == "custom" {
				kit.MiddleText(prov.BaseURL, kit.PathTail(prov.BaseURL), func() s.Attr { return s.Of(s.Font(ts.MonoFont()), theme.TextNow(theme.TextSM)) }, s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}

func viewProviderActions(st *State, hub *session.Hub, prov gateway.ProviderItem) {
	pui := st.UI
	ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		if prov.Status.Configured {
			testing := pui.TestingProvider[prov.ID]
			testLabel := locales.ProviderTest()
			if testing {
				testLabel = locales.ProviderTesting()
			}
			testBtn := ui.ButtonBase().Key("test:"+prov.ID).Label(testLabel).Disabled(len(prov.Models) == 0 || testing).Style(
				s.Height(theme.ControlMD),
				s.Padding(0, theme.Space3),
				s.Radius(theme.RadiusSM),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.NoShrink(true),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				testProviderConnection(st, hub, prov.ID, "", "")
			})
			testBtn.Children(func() {
				if testing {
					kit.Spinner(theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextSM))
				} else {
					theme.StaticIcon("zap", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextSM))
				}
				ui.Text(testLabel).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium))
			})
		}
		canLogout := canLogoutProvider(prov)
		if !canLogout && prov.Kind != "custom" {
			return
		}
		loginRunning := pui.Login.Phase == "running" && pui.Login.ProviderID == prov.ID
		shared.MoreMenuButton("pmore:"+prov.ID, func(m *ui.Menu) {
			if prov.Kind == "custom" {
				kit.MenuItem(m, locales.ProviderEdit(), "pencil", func() {
					pui.CustomDraft = newCustomDraft(&prov)
					pui.EditingID.Set(prov.ID)
				})
			}
			if canLogout {
				kit.DangerItem(m, locales.ProviderLogout(), "log-out", func() {
					pui.LogoutConfirm.Set(true)
				}).Disabled(loginRunning)
			}
			if prov.Kind == "custom" {
				kit.DangerItem(m, locales.ProviderDelete(), "trash", func() {
					pui.CustomDraft = newCustomDraft(&prov)
					pui.DeleteConfirm.Set(true)
				})
			}
		})
	})
}

func viewProviderConnection(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, prov gateway.ProviderItem) {
	pui := st.UI
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.NoShrink(true)).Children(func() {
		ui.Text(locales.ProviderConnection()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.TextMuted))
		ui.Dynamic(func() {
			pui.LoginRev.Get()
			editing := pui.EditingKey.Get()
			method := effectiveAuthMethod(pui, prov)
			canSwitch := prov.Kind != "custom" && prov.Capabilities.APIKey && prov.Capabilities.OAuth
			hasHint := prov.Status.Hint != nil && *prov.Status.Hint != ""
			showStoredKey := method == "apiKey" && hasHint && !editing
			showEnvKey := prov.Kind != "custom" && method == "apiKey" && usesEnvironmentKey(prov) && !editing
			showKeyInput := prov.Kind != "custom" && method == "apiKey" && prov.Capabilities.APIKey && !showStoredKey && !showEnvKey
			showSignIn := prov.Kind != "custom" && method == "oauth" && !prov.Status.Configured
			loginRunning := pui.Login.Phase == "running" && pui.Login.ProviderID == prov.ID

			switchBtn := func() {
				if !canSwitch {
					return
				}
				iconName := "user"
				lbl := locales.ProviderUseOauth()
				if method == "oauth" {
					iconName = "key-round"
					lbl = locales.ProviderUseApiKey()
				}
				textButton("pswitch:"+prov.ID, iconName, lbl, func() {
					if method == "apiKey" {
						pui.PreferredMethod[prov.ID] = "oauth"
					} else {
						pui.PreferredMethod[prov.ID] = "apiKey"
					}
					pui.APIKeyDraft.Set("")
					pui.EditingKey.Set(false)
					resetProviderLogin(st, hub)
					st.BumpData()
				})
			}

			ui.Column().Style(
				s.Width(s.Fill),
				s.Radius(theme.RadiusLG),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Overflow(s.Clip),
			).Children(func() {
				if prov.Kind == "custom" {
					shared.Revealable(kvRow(locales.ProviderBaseUrl(), prov.BaseURL, ts.MonoFont(), func() { viewProviderActions(st, hub, prov) }), rowBaseURL)
					if prov.API != "" {
						ui.Divider()
						kvRow(locales.ProviderApiType(), prov.API, ts.MonoFont(), nil)
					}
					return
				}
				keyRow := ui.Row().Style(s.Width(s.Fill), s.MinHeight(50), s.Padding(theme.Space2, theme.Space3, theme.Space2, theme.Space4), s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
					switch {
					case showEnvKey:
						ui.Text(locales.ProviderApiKey()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
						ui.Row().Style(s.Grow(1), s.MinWidth(240), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
							ui.Text(locales.ProviderUsingEnv()).Style(theme.Text(theme.TextMD), s.NoShrink(true))
							if prov.Status.Label != "" {
								kit.CutTip(ui.Text(prov.Status.Label).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MinWidth(0), s.SingleLine(true)))
							}
						})
						if prov.Capabilities.APIKey {
							textButton("pownkey:"+prov.ID, "", locales.ProviderUseOwnKey(), func() {
								pui.APIKeyDraft.Set("")
								pui.EditingKey.Set(true)
							})
						}
						switchBtn()
					case showStoredKey:
						ui.Text(locales.ProviderApiKey()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
						kit.CutTip(ui.Text("••••••••••••"+*prov.Status.Hint).Style(s.Font(ts.MonoFont), theme.Text(theme.TextMD), s.TextColor(s.Palette.Text), s.MinWidth(0), s.SingleLine(true)))
						editBtn := kit.SquareButton(locales.ProviderEditKey(), theme.ControlMD).Key("peditkey:" + prov.ID).OnClick(func() {
							pui.APIKeyDraft.Set("")
							pui.EditingKey.Set(true)
						})
						editBtn.Children(func() { theme.StaticIcon("pen", theme.IconMD, s.Palette.TextMuted) })
						if act.CopyText != nil {
							copyBtn := kit.SquareButton(locales.ProviderCopyKey(), theme.ControlMD).Key("pcopykey:" + prov.ID).OnClick(func() {
								copyProviderKey(st, hub, act, prov.ID)
							})
							copyBtn.Children(func() { theme.StaticIcon("copy", theme.IconMD, s.Palette.TextMuted) })
						}
						ui.Spacer()
						switchBtn()
					case showKeyInput:
						ui.Text(locales.ProviderApiKey()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
						kit.TextInput(pui.APIKeyDraft).
							Password(true).
							Placeholder(locales.ProviderPasteKey()).
							OnSubmit(func() {
								if k := strings.TrimSpace(pui.APIKeyDraft.Peek()); k != "" {
									startProviderLogin(st, hub, act, prov.ID, "api_key", k)
								}
							}).
							Key("pkeyinput:"+prov.ID).
							Label(locales.ProviderApiKey()).
							Style(s.Grow(1), s.MinWidth(0))
						if page := providerKeyPages[prov.ID]; page != "" && act.OpenExternal != nil {
							viewGetKeyLink(act, prov.ID, page)
						}
						switchBtn()
					case method == "ambient" && prov.Capabilities.Ambient:
						ui.Text(locales.ProviderSourceLabel()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
						ui.Text(locales.ProviderSourceEnv()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.Grow(1))
					default:
						ui.Text(locales.ProviderAuthMethod()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
						lbl := locales.ProviderOauth()
						if method == "apiKey" {
							lbl = locales.ProviderApiKey()
						} else if method == "ambient" {
							lbl = locales.ProviderAmbient()
						}
						ui.Text(lbl).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.Text), s.Grow(1))
						switchBtn()
					}
					viewProviderActions(st, hub, prov)
				})
				if showEnvKey || showStoredKey || showKeyInput {
					shared.Revealable(keyRow, rowAPIKey)
				}
				saveKey := func() bool { return showKeyInput && strings.TrimSpace(pui.APIKeyDraft.Get()) != "" }
				ui.Show(func() bool { return editing || showSignIn || saveKey() }, func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(0, theme.Space3, theme.Space3, theme.Space4), s.Gap(theme.Space2), s.Justify(s.End)).Children(func() {
						if editing {
							kit.SecondaryButton(locales.CommonCancel()).Key("pcancelkey:" + prov.ID).OnClick(func() {
								pui.EditingKey.Set(false)
								pui.APIKeyDraft.Set("")
							})
						}
						if showSignIn {
							kit.PrimaryButton(locales.ProviderSignIn()).Key("psignin:" + prov.ID).Disabled(loginRunning).OnClick(func() {
								startProviderLogin(st, hub, act, prov.ID, "oauth", "")
							})
							return
						}
						ui.Show(saveKey, func() {
							saveLbl := locales.ProviderSaveAndConnect()
							if prov.Status.Configured {
								saveLbl = locales.ProviderSaveKey()
							}
							kit.PrimaryButton(saveLbl).Key("psavekey:" + prov.ID).Disabled(loginRunning).OnClick(func() {
								if k := strings.TrimSpace(pui.APIKeyDraft.Peek()); k != "" {
									startProviderLogin(st, hub, act, prov.ID, "api_key", k)
								}
							})
						})
					})
				})
			})
		})
	})
}

func viewGetKeyLink(act Actions, providerID, page string) {
	btn := ui.ButtonBase().Key("pgetkey:"+providerID).Label(locales.ProviderGetKey()).Style(
		s.Height(theme.ControlMD), s.Padding(0, theme.Space2), s.Radius(theme.RadiusSM), s.Gap(theme.Space1), s.Align(s.Center),
		s.Cursor(s.CursorPointer), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)),
	).OnClick(func() { act.OpenExternal(page) })
	btn.Children(func() {
		ui.Text(locales.ProviderGetKey()).Style(theme.Text(theme.TextSM), s.TextColor(theme.AccentInk))
		theme.StaticIcon("external-link", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextSM))
	})
}

func kvRow(label, value, monoFont string, trailing func()) ui.Element {
	row := ui.Row().Style(s.Width(s.Fill), s.MinHeight(46), s.Padding(theme.Space2, theme.Space3, theme.Space2, theme.Space4), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
		val := value
		if val == "" {
			val = "—"
		}
		kit.CutTip(ui.Text(val).Style(s.Font(monoFont), theme.Text(theme.TextMD), s.TextColor(s.Palette.Text), s.Grow(1), s.SingleLine(true)))
		if trailing != nil {
			trailing()
		}
	})
	return row
}

func viewProviderLoginPanel(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, login *ProviderLoginState) {
	statusText := locales.ProviderVerifyingKey()
	statusCol := theme.Cyan
	statusIcon := "circle-dashed"
	if login.Kind == "oauth" {
		statusText = locales.ProviderWaitingAuth()
	}
	if login.Phase == "error" {
		statusText = login.Error
		if statusText == "" {
			statusText = locales.ProviderLoginInterrupted()
		}
		statusCol = s.Palette.Danger
		statusIcon = "circle-alert"
	} else if login.Phase == "done" {
		statusText = locales.ProviderAuthorized()
		statusCol = s.Palette.Success
		statusIcon = "circle-check"
	}
	ui.Column().Key("plogin-panel").Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.NoShrink(true),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			if statusIcon == "circle-dashed" {
				kit.Spinner(theme.IconMD, statusCol).Style(theme.TextIcon(theme.TextMD))
			} else {
				theme.StaticIcon(statusIcon, theme.IconMD, statusCol).Style(theme.TextIcon(theme.TextMD))
			}
			ui.Text(statusText).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(statusCol), s.Grow(1))
		})
		if login.Instruction != "" {
			ui.Text(login.Instruction).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
		}
		if login.Progress != "" {
			ui.Text(login.Progress).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		}
		for i, link := range login.Links {
			u := link
			btn := ui.ButtonBase().Key(fmt.Sprintf("plogin-link:%d", i)).Label(locales.ProviderOpenAuthPage()).Style(
				s.Padding(theme.Space1, theme.Space3),
				s.Radius(theme.RadiusSM),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Background(theme.CyanSubtle),
				s.Cursor(s.CursorPointer),
			).OnClick(func() {
				if act.OpenExternal != nil {
					act.OpenExternal(u)
				}
			})
			btn.Children(func() {
				ui.Text(locales.ProviderOpenAuthPage()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(theme.Cyan))
				theme.StaticIcon("external-link", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
			})
		}
		for i, code := range login.DeviceCodes {
			dc := code
			ui.Row().Key(fmt.Sprintf("plogin-dc:%d", i)).Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Padding(theme.Space2, theme.Space3), s.Radius(theme.RadiusMD), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(theme.BorderSubtle)).Children(func() {
				ui.Text(dc.UserCode).Style(s.Font(ts.MonoFont), theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold), s.NoShrink(true))
				if act.CopyText != nil {
					theme.SmallCopyIconButton(func() {
						act.CopyText(dc.UserCode)
					}).Key(fmt.Sprintf("plogin-dccopy:%d", i))
				}
				if dc.VerificationURI != "" && act.OpenExternal != nil {
					uriBtn := ui.ButtonBase().Key(fmt.Sprintf("plogin-dcuri:%d", i)).Label(dc.VerificationURI).Style(
						s.Grow(1), s.MinWidth(0), s.Padding(theme.SpaceHalf, theme.Space1), s.Cursor(s.CursorPointer),
					).OnClick(func() {
						act.OpenExternal(dc.VerificationURI)
					})
					uriBtn.Children(func() {
						kit.MiddleText(dc.VerificationURI, kit.PathTail(dc.VerificationURI), func() s.Attr { return theme.TextNow(theme.TextSM) }, s.TextColor(theme.Cyan))
					})
				}
			})
		}
		if login.Prompt != nil {
			pr := login.Prompt
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				ui.Text(pr.Message).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium))
				if pr.Type == "select" && len(pr.Options) > 0 {
					opts := make([]string, 0, len(pr.Options))
					labelToID := make(map[string]string, len(pr.Options))
					curLabel := pr.Options[0].Label
					for _, opt := range pr.Options {
						opts = append(opts, opt.Label)
						labelToID[opt.Label] = opt.ID
						if opt.ID == login.PromptInput.Peek() {
							curLabel = opt.Label
						}
					}
					selSig := ui.NewSignal(curLabel)
					kit.Select(selSig, opts).Key("plogin-select:" + pr.ID).Label(pr.Message).Style(s.Width(s.Fill)).OnChange(func() {
						if id, ok := labelToID[selSig.Peek()]; ok {
							login.PromptInput.Set(id)
						}
					})
				} else {
					inp := kit.TextInput(login.PromptInput).
						Placeholder(pr.Placeholder).
						OnSubmit(func() {
							if v := strings.TrimSpace(login.PromptInput.Peek()); v != "" {
								respondProviderLogin(st, hub, v)
							}
						})
					if pr.Type == "secret" {
						inp.Password(true)
					}
					inp.Key("plogin-prompt:" + pr.ID).Label(pr.Message).Style(s.Width(s.Fill))
				}
				if pr.Type == "manual_code" {
					ui.Text(locales.ProviderPasteHint()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Justify(s.End)).Children(func() {
				kit.SecondaryButton(locales.CommonCancel()).Key("plogin-cancel").OnClick(func() {
					resetProviderLogin(st, hub)
				})
				kit.PrimaryButton(locales.ProviderProceed()).Key("plogin-submit").Disabled(func() bool {
					return strings.TrimSpace(login.PromptInput.Get()) == ""
				}).OnClick(func() {
					if v := strings.TrimSpace(login.PromptInput.Peek()); v != "" {
						respondProviderLogin(st, hub, v)
					}
				})
			})
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			kit.SecondaryButton(locales.CommonCancel()).Key("plogin-cancel").OnClick(func() {
				resetProviderLogin(st, hub)
			})
		})
	})
}
