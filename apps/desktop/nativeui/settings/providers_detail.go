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

func viewProviderDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, prov gateway.ProviderItem) {
	pui := st.ProvidersUI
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
}

func viewProviderHeader(ts *theme.ThemeState, st *State, prov gateway.ProviderItem) {
	pui := st.ProvidersUI
	ui.Row().Key("phead:"+prov.ID).Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Box().Style(
			s.Width(38),
			s.Height(38),
			s.Radius(9),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.NoShrink(true),
		).Children(func() {
			theme.VendorLogo(prov.ID, 20)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(prov.Name).Style(s.FontSize(15), s.FontWeight(600), s.SingleLine(true), s.MinWidth(0))
				ui.Dynamic(func() {
					pui.LoginRev.Get()
					authorizing := pui.Login.Phase == "running" && pui.Login.ProviderID == prov.ID
					badgeText := locales.ProviderStatusDisconnected()
					badgeBg := s.Palette.SurfaceHover
					badgeFg := s.Palette.TextMuted
					dot := s.Palette.TextMuted.Alpha(0.55)
					if authorizing {
						badgeText, badgeBg, badgeFg, dot = locales.ProviderStatusAuthorizing(), theme.CyanSubtle, theme.Cyan, theme.Cyan
					} else if prov.Status.Configured {
						badgeText, badgeBg, badgeFg, dot = locales.ProviderStatusConnected(), theme.SuccessSubtle, s.Palette.Success, s.Palette.Success
						if src := providerSourceLabel(prov.Status.Source); src != "" && src != locales.ProviderSourceApp() {
							badgeText += " · " + src
						}
					}
					ui.Row().Style(s.Gap(5), s.Align(s.Center), s.Padding(2, 8), s.Radius(999), s.Background(badgeBg), s.NoShrink(true)).Children(func() {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dot))
						ui.Text(badgeText).Style(s.FontSize(11.5), s.FontWeight(500), s.TextColor(badgeFg))
					})
				})
				if prov.Kind == "custom" {
					mcpTag(locales.ProviderGroupCustom(), s.Palette.TextMuted, s.Palette.SurfaceHover)
				}
			})
			if prov.BaseURL != "" {
				ui.Text(prov.BaseURL).Style(s.Font(ts.MonoFont), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
		})
	})
}

func viewProviderActions(st *State, hub *session.Hub, prov gateway.ProviderItem) {
	pui := st.ProvidersUI
	ui.Row().Style(s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		if prov.Kind == "custom" {
			ui.Button(locales.ProviderEdit()).Key("pedithead:"+prov.ID).Style(s.Padding(3, 10), s.FontSize(12)).OnClick(func() {
				pui.CustomDraft = newCustomDraft(&prov)
				pui.EditingID.Set(prov.ID)
			})
		}
		if prov.Status.Configured {
			testing := pui.TestingProvider[prov.ID]
			testLabel := locales.ProviderTest()
			if testing {
				testLabel = locales.ProviderTesting()
			}
			testBtn := ui.ButtonBase().Key("test:"+prov.ID).Label(testLabel).Disabled(len(prov.Models) == 0 || testing).Style(
				s.Height(28),
				s.Padding(0, 10),
				s.Radius(7),
				s.Gap(6),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Background(s.Palette.SurfaceHover),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				testProviderConnection(st, hub, prov.ID, "", "")
			})
			testBtn.Children(func() {
				col := s.Palette.Accent
				if testing {
					col = theme.Cyan
				}
				theme.GlyphFor(testBtn, "link", 14, col)
				ui.Text(testLabel).Style(s.FontSize(12), s.FontWeight(500))
			})
		}
		canLogout := canLogoutProvider(prov)
		if !prov.Status.Configured && !canLogout && prov.Kind != "custom" {
			return
		}
		loginRunning := pui.Login.Phase == "running" && pui.Login.ProviderID == prov.ID
		moreMenuButton("pmore:"+prov.ID, func(m *ui.Menu) {
			if prov.Status.Configured {
				m.Item(locales.ProviderRefreshModels()).Icon(theme.MenuIcon("rotate-cw")).Disabled(pui.RefreshingModels).OnClick(func() {
					refreshProviderCatalog(st, hub)
				})
			}
			if canLogout || prov.Kind == "custom" {
				if prov.Status.Configured {
					m.Separator()
				}
				if canLogout {
					m.Item(locales.ProviderLogout()).Icon(theme.MenuIcon("log-out")).Danger().Disabled(loginRunning).OnClick(func() {
						pui.LogoutConfirm.Set(true)
					})
				}
				if prov.Kind == "custom" {
					m.Item(locales.ProviderDelete()).Icon(theme.MenuIcon("trash-2")).Danger().OnClick(func() {
						pui.CustomDraft = newCustomDraft(&prov)
						pui.DeleteConfirm.Set(true)
					})
				}
			}
		})
	})
}

func viewProviderConnection(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, prov gateway.ProviderItem) {
	pui := st.ProvidersUI
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Text(locales.ProviderConnection()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
		ui.Dynamic(func() {
			pui.LoginRev.Get()
			editing := pui.EditingKey.Get()
			method := effectiveAuthMethod(pui, prov)
			canSwitch := prov.Kind != "custom" && prov.Capabilities.APIKey && prov.Capabilities.OAuth
			hasHint := prov.Status.Hint != nil && *prov.Status.Hint != ""
			showStoredKey := method == "apiKey" && hasHint && !editing
			showKeyInput := prov.Kind != "custom" && method == "apiKey" && prov.Capabilities.APIKey && !showStoredKey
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
				btn := ui.ButtonBase().Key("pswitch:"+prov.ID).Label(lbl).Style(
					s.Padding(5, 8),
					s.Radius(6),
					s.Gap(5),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.NoShrink(true),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(func() {
					if method == "apiKey" {
						pui.PreferredMethod[prov.ID] = "oauth"
					} else {
						pui.PreferredMethod[prov.ID] = "apiKey"
					}
					pui.APIKeyDraft.Set("")
					pui.EditingKey.Set(false)
					resetProviderLogin(st, hub)
					st.bumpData()
				})
				btn.Children(func() {
					theme.StaticIcon(iconName, 13, s.Palette.TextMuted)
					ui.Text(lbl).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			}

			ui.Column().Style(
				s.Width(s.Fill),
				s.Radius(10),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Overflow(s.Clip),
			).Children(func() {
				if prov.Kind == "custom" {
					kvRow(locales.ProviderBaseUrl(), prov.BaseURL, ts.MonoFont(), func() { viewProviderActions(st, hub, prov) })
					if prov.API != "" {
						ui.Box().Style(s.Width(s.Fill), s.Padding(0, 16)).Children(func() { ui.Divider() })
						kvRow(locales.ProviderApiType(), prov.API, ts.MonoFont(), nil)
					}
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.MinHeight(50), s.Padding(10, 12, 10, 16), s.Gap(8), s.Align(s.Center)).Children(func() {
					switch {
					case showStoredKey:
						ui.Text(locales.ProviderApiKey()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
						ui.Text("••••••••••••"+*prov.Status.Hint).Style(s.Font(ts.MonoFont), s.FontSize(12.5), s.TextColor(s.Palette.Text), s.MinWidth(0), s.SingleLine(true))
						editBtn := ui.ButtonBase().Key("peditkey:"+prov.ID).Label(locales.ProviderEditKey()).Tooltip(locales.ProviderEditKey()).Style(
							s.Width(26), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.HoverBg)),
						).OnClick(func() {
							pui.APIKeyDraft.Set("")
							pui.EditingKey.Set(true)
						})
						editBtn.Children(func() { theme.StaticIcon("pen", 13.5, s.Palette.TextMuted) })
						if act.CopyText != nil {
							copyBtn := ui.ButtonBase().Key("pcopykey:"+prov.ID).Label(locales.ProviderCopyKey()).Tooltip(locales.ProviderCopyKey()).Style(
								s.Width(26), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.HoverBg)),
							).OnClick(func() {
								copyProviderKey(st, hub, act, prov.ID)
							})
							copyBtn.Children(func() { theme.StaticIcon("copy", 13.5, s.Palette.TextMuted) })
						}
						ui.Spacer()
						switchBtn()
					case showKeyInput:
						ui.Text(locales.ProviderApiKey()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
						ui.TextInput(pui.APIKeyDraft).
							Password(true).
							Placeholder("sk-…").
							OnSubmit(func() {
								if k := strings.TrimSpace(pui.APIKeyDraft.Peek()); k != "" {
									startProviderLogin(st, hub, act, prov.ID, "api_key", k)
								}
							}).
							Key("pkeyinput:"+prov.ID).
							Label(locales.ProviderApiKey()).
							Style(s.Grow(1), s.MinWidth(0))
						switchBtn()
					case method == "ambient" && prov.Capabilities.Ambient:
						ui.Text(locales.ProviderSourceLabel()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
						ui.Text(locales.ProviderSourceEnv()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.Grow(1))
					default:
						ui.Text(locales.ProviderAuthMethod()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
						lbl := locales.ProviderOauth()
						if method == "apiKey" {
							lbl = locales.ProviderApiKey()
						} else if method == "ambient" {
							lbl = locales.ProviderAmbient()
						}
						ui.Text(lbl).Style(s.FontSize(12.5), s.TextColor(s.Palette.Text), s.Grow(1))
						switchBtn()
					}
					viewProviderActions(st, hub, prov)
				})
			})

			if !editing && !showKeyInput && (method != "oauth" || prov.Status.Configured) {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Spacer()
				if editing {
					ui.Button(locales.CommonCancel()).Key("pcancelkey:" + prov.ID).OnClick(func() {
						pui.EditingKey.Set(false)
						pui.APIKeyDraft.Set("")
					})
				}
				if showKeyInput {
					saveLbl := locales.ProviderSaveAndConnect()
					if editing {
						saveLbl = locales.ProviderSaveKey()
					}
					ui.PrimaryButton(saveLbl).Key("psavekey:" + prov.ID).Disabled(func() bool {
						return loginRunning || strings.TrimSpace(pui.APIKeyDraft.Get()) == ""
					}).OnClick(func() {
						if k := strings.TrimSpace(pui.APIKeyDraft.Peek()); k != "" {
							startProviderLogin(st, hub, act, prov.ID, "api_key", k)
						}
					})
				} else if method == "oauth" && !prov.Status.Configured {
					ui.PrimaryButton(locales.ProviderSignIn()).Key("psignin:" + prov.ID).Disabled(loginRunning).OnClick(func() {
						startProviderLogin(st, hub, act, prov.ID, "oauth", "")
					})
				}
			})
		})
	})
}

func kvRow(label, value, monoFont string, trailing func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(46), s.Padding(8, 12, 8, 16), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.MinWidth(76), s.NoShrink(true))
		val := value
		if val == "" {
			val = "—"
		}
		ui.Text(val).Style(s.Font(monoFont), s.FontSize(12.5), s.TextColor(s.Palette.Text), s.Grow(1), s.SingleLine(true))
		if trailing != nil {
			trailing()
		}
	})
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
		statusCol = theme.DangerSolid
		statusIcon = "circle-alert"
	} else if login.Phase == "done" {
		statusText = locales.ProviderAuthorized()
		statusCol = s.Palette.Success
		statusIcon = "circle-check"
	}
	ui.Column().Key("plogin-panel").Style(
		s.Width(s.Fill),
		s.Padding(14, 16),
		s.Gap(10),
		s.Radius(10),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			theme.StaticIcon(statusIcon, 15, statusCol)
			ui.Text(statusText).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(statusCol), s.Grow(1))
		})
		if login.Instruction != "" {
			ui.Text(login.Instruction).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
		}
		if login.Progress != "" {
			ui.Text(login.Progress).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
		for i, link := range login.Links {
			u := link
			btn := ui.ButtonBase().Key(fmt.Sprintf("plogin-link:%d", i)).Label(locales.ProviderOpenAuthPage()).Style(
				s.Padding(5, 10),
				s.Radius(6),
				s.Gap(6),
				s.Align(s.Center),
				s.Background(theme.CyanSubtle),
				s.Cursor(s.CursorPointer),
			).OnClick(func() {
				if act.OpenExternal != nil {
					act.OpenExternal(u)
				}
			})
			btn.Children(func() {
				ui.Text(locales.ProviderOpenAuthPage()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(theme.Cyan))
				theme.StaticIcon("external-link", 13, theme.Cyan)
			})
		}
		for i, code := range login.DeviceCodes {
			dc := code
			ui.Row().Key(fmt.Sprintf("plogin-dc:%d", i)).Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Padding(6, 10), s.Radius(8), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(theme.BorderSubtle)).Children(func() {
				ui.Text(dc.UserCode).Style(s.Font(ts.MonoFont), s.FontSize(13.5), s.FontWeight(600), s.NoShrink(true))
				if act.CopyText != nil {
					theme.SmallCopyIconButton(func() {
						act.CopyText(dc.UserCode)
					}).Key(fmt.Sprintf("plogin-dccopy:%d", i))
				}
				if dc.VerificationURI != "" && act.OpenExternal != nil {
					uriBtn := ui.ButtonBase().Key(fmt.Sprintf("plogin-dcuri:%d", i)).Label(dc.VerificationURI).Style(
						s.Grow(1), s.MinWidth(0), s.Padding(2, 4), s.Cursor(s.CursorPointer),
					).OnClick(func() {
						act.OpenExternal(dc.VerificationURI)
					})
					uriBtn.Children(func() {
						ui.Text(dc.VerificationURI).Style(s.FontSize(12), s.TextColor(theme.Cyan), s.SingleLine(true))
					})
				}
			})
		}
		if login.Prompt != nil {
			pr := login.Prompt
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Text(pr.Message).Style(s.FontSize(12.5), s.FontWeight(500))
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
					ui.Select(selSig, opts).Key("plogin-select:" + pr.ID).Label(pr.Message).Style(s.Width(s.Fill)).OnChange(func() {
						if id, ok := labelToID[selSig.Peek()]; ok {
							login.PromptInput.Set(id)
						}
					})
				} else {
					inp := ui.TextInput(login.PromptInput).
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
					ui.Text(locales.ProviderPasteHint()).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Justify(s.End)).Children(func() {
				ui.Button(locales.CommonCancel()).Key("plogin-cancel").OnClick(func() {
					resetProviderLogin(st, hub)
				})
				ui.PrimaryButton(locales.ProviderProceed()).Key("plogin-submit").Disabled(func() bool {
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
			ui.Button(locales.CommonCancel()).Key("plogin-cancel").OnClick(func() {
				resetProviderLogin(st, hub)
			})
		})
	})
}

func labeledInput(label string, sig *ui.Signal[string], placeholder, key string, password, disabled bool) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		inp := ui.TextInput(sig).Placeholder(placeholder)
		if password {
			inp.Password(true)
		}
		inp.Key(key).Label(label).Disabled(disabled).Style(s.Width(s.Fill))
	})
}
