package extensions

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewExtOverviewWalkthrough(ov *extOverviewState, extPath string, inter *gateway.ExtensionOverviewInteractive) {
	ui.Column().Key("ext-walk:"+extPath).Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		if inter.Sandbox != nil {
			viewOverviewSandbox(ov, extPath, inter.Sandbox)
			return
		}
		viewOverviewStepPills(ov, extPath, inter.Steps, nil, nil)
		ui.Dynamic(func() {
			stepIdx := ov.ActiveStep.Get()
			if len(inter.Steps) == 0 {
				return
			}
			if stepIdx < 0 || stepIdx >= len(inter.Steps) {
				stepIdx = 0
			}
			viewOverviewStepPreview(&inter.Steps[stepIdx])
		})
	})
}

func viewOverviewSandbox(ov *extOverviewState, extPath string, sb *gateway.ExtensionOverviewSandbox) {
	ui.Column().Key("ext-sandbox:"+extPath).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space4),
		s.Gap(theme.Space3),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		title := sb.Prompt
		if strings.TrimSpace(title) == "" {
			title = locales.ExtOverviewTryIt()
		}
		ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold))
		ui.Dynamic(func() {
			isActions := strings.EqualFold(sb.Kind, "actions")
			selectedID := ov.SandboxSelected.Get()
			if isActions {
				selectedID = ov.SandboxActionID.Get()
				viewSandboxActions(ov, extPath, sb)
			} else {
				viewSandboxChoices(ov, extPath, sb)
			}
			customText := strings.TrimSpace(ov.SandboxCustom.Get())
			submitted := ov.SandboxSubmitted.Get()
			if !isActions && submitted && customText != "" {
				viewSandboxFeedback(locales.ExtOverviewCustomSubmitted(), customText, "accent")
				return
			}
			for _, opt := range sb.Options {
				if opt.ID == selectedID && (isActions || submitted) {
					viewSandboxFeedback(opt.ResultTitle, opt.ResultText, opt.ResultTone)
				}
			}
		})
	})
}

func viewSandboxChoices(ov *extOverviewState, extPath string, sb *gateway.ExtensionOverviewSandbox) {
	selectedID := ov.SandboxSelected.Get()
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		for _, opt := range sb.Options {
			o := opt
			isSel := selectedID == o.ID
			ui.ButtonBase().Key("ext-sb-opt:"+extPath+":"+o.ID).Label(o.Label).Style(
				s.Width(s.Fill),
				s.Padding(theme.Space2, theme.Space3),
				s.Radius(theme.RadiusMD),
				s.BorderWidth(1),
				s.Background(func() s.Color {
					if isSel {
						return theme.SelectedBg
					}
					return s.Palette.Background
				}),
				s.BorderColor(func() s.Color {
					if isSel {
						return theme.Line(theme.AccentInk)
					}
					return s.Palette.Border
				}),
				s.Hover(s.Background(theme.HoverBg)),
				s.Pressed(s.Background(s.Palette.SurfacePressed)),
				s.Cursor(s.CursorPointer),
				s.Justify(s.Start),
				ui.Animate(kit.FadeTx),
			).OnClick(func() {
				ov.SandboxSelected.Set(o.ID)
				ov.SandboxCustom.Set("")
				ov.SandboxSubmitted.Set(false)
			}).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					ui.Box().Style(
						s.Width(14),
						s.Height(14),
						s.Radius(theme.RadiusFull),
						s.BorderWidth(func() float32 {
							if isSel {
								return 4
							}
							return 1
						}),
						s.BorderColor(func() s.Color {
							if isSel {
								return s.Palette.Accent
							}
							return s.Palette.Border
						}),
						s.NoShrink(true),
						ui.Animate(kit.FadeTx),
					)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
						ui.Text(o.Label).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text))
						if strings.TrimSpace(o.Description) != "" {
							ui.Text(o.Description).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
						}
					})
				})
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			if sb.AllowCustom {
				kit.TextInput(ov.SandboxCustom).
					Placeholder(sb.CustomPlaceholder).
					OnChange(func() {
						if strings.TrimSpace(ov.SandboxCustom.Peek()) != "" {
							ov.SandboxSelected.Set("")
							ov.SandboxSubmitted.Set(false)
						}
					}).
					OnSubmit(func() {
						if strings.TrimSpace(ov.SandboxCustom.Peek()) != "" {
							ov.SandboxSelected.Set("")
							ov.SandboxSubmitted.Set(true)
						}
					}).
					Key("ext-sb-custom:"+extPath).
					Style(s.Grow(1), s.MinWidth(0), theme.Text(theme.TextSM))
			} else {
				ui.Spacer()
			}
			canSubmit := selectedID != "" || strings.TrimSpace(ov.SandboxCustom.Get()) != ""
			kit.PrimaryButton(locales.ExtOverviewSubmit()).
				Key("ext-sb-submit:" + extPath).
				Disabled(!canSubmit).
				OnClick(func() {
					if selectedID == "" && strings.TrimSpace(ov.SandboxCustom.Peek()) == "" {
						return
					}
					ov.SandboxSubmitted.Set(true)
				})
		})
	})
}

func viewSandboxActions(ov *extOverviewState, extPath string, sb *gateway.ExtensionOverviewSandbox) {
	activeID := ov.SandboxActionID.Get()
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		for _, opt := range sb.Options {
			o := opt
			isSel := activeID == o.ID
			fg, bg, border := overviewToneColors(o.ResultTone)
			ui.ButtonBase().Key("ext-sb-act:"+extPath+":"+o.ID).Label(o.Label).Style(
				s.Width(s.Fill),
				s.Padding(theme.Space2, theme.Space3),
				s.Radius(theme.RadiusMD),
				s.BorderWidth(1),
				s.Background(func() s.Color {
					if isSel {
						return bg
					}
					return s.Palette.Background
				}),
				s.BorderColor(func() s.Color {
					if isSel {
						return border
					}
					return s.Palette.Border
				}),
				s.Hover(s.Background(theme.HoverBg)),
				s.Pressed(s.Background(s.Palette.SurfacePressed)),
				s.Cursor(s.CursorPointer),
				s.Justify(s.Start),
				ui.Animate(kit.FadeTx),
			).OnClick(func() {
				ov.SandboxActionID.Set(o.ID)
			}).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					theme.StaticIcon("play", theme.IconSM, func() s.Color {
						if isSel {
							return fg
						}
						return s.Palette.TextMuted
					}())
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
						ui.Text(o.Label).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text))
						if strings.TrimSpace(o.Description) != "" {
							ui.Text(o.Description).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
						}
					})
				})
			})
		}
		if activeID != "" {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				kit.GhostButton(locales.ExtOverviewReset()).
					Key("ext-sb-act-reset:" + extPath).
					OnClick(func() {
						ov.SandboxActionID.Set("")
					})
			})
		}
	})
}

func viewOverviewStepPreview(step *gateway.ExtensionOverviewStep) {
	if step == nil {
		return
	}
	ui.Column().Key("step-preview:"+step.ID).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space4),
		s.Gap(theme.Space3),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		kit.ViewSwitchMotion(),
	).Children(func() {
		if step.Preview != nil {
			pr := step.Preview
			if strings.TrimSpace(pr.Header) != "" || strings.TrimSpace(pr.Badge) != "" {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					ui.Text(pr.Header).Style(
						theme.Text(theme.TextSM),
						s.FontWeight(theme.WeightSemibold),
						s.TextColor(s.Palette.Text),
						s.Grow(1),
						s.MinWidth(0),
					)
					if strings.TrimSpace(pr.Badge) != "" {
						fg, bg, _ := overviewToneColors(pr.BadgeTone)
						kit.Tag(pr.Badge, fg, bg)
					}
				})
			}
			viewPreviewLines(pr.Lines)
			if strings.TrimSpace(pr.ActionHint) != "" {
				ui.Text(pr.ActionHint).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
			}
		}
		if strings.TrimSpace(step.Title) != "" || strings.TrimSpace(step.Description) != "" {
			ui.Divider()
			ui.Column().Style(s.Gap(theme.SpaceHalf)).Children(func() {
				ui.Text(step.Title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.Text))
				ui.Text(step.Description).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
			})
		}
	})
}

func viewPreviewLines(lines []gateway.ExtensionOverviewPreviewLine) {
	if len(lines) == 0 {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
		for _, ln := range lines {
			fg, bg, border := overviewToneColors(ln.Tone)
			rowBg := s.Palette.Background
			rowBorder := theme.BorderSubtle
			textColor := s.Palette.Text
			if ln.Selected {
				rowBg = theme.SelectedBg
				rowBorder = theme.Line(theme.AccentInk)
			} else if strings.TrimSpace(ln.Tone) != "" {
				rowBg = bg
				rowBorder = border
				textColor = fg
			}
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(theme.Space2, theme.Space3),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Radius(theme.RadiusMD),
				s.Background(rowBg),
				s.BorderWidth(1),
				s.BorderColor(rowBorder),
			).Children(func() {
				ui.Text(ln.Text).Style(
					theme.Text(theme.TextSM),
					s.TextColor(textColor),
					s.Grow(1),
					s.MinWidth(0),
				)
				if strings.TrimSpace(ln.Meta) != "" {
					ui.Text(ln.Meta).Style(
						theme.Text(theme.TextXS),
						s.TextColor(s.Palette.TextMuted),
						s.NoShrink(true),
						ui.Animate(kit.FadeTx),
					)
				}
			})
		}
	})
}

func viewSandboxFeedback(title, text, tone string) {
	if strings.TrimSpace(title) == "" && strings.TrimSpace(text) == "" {
		return
	}
	fg, bg, border := overviewToneColors(tone)
	ui.Column().Key("sb-fb:"+title+":"+text).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.SpaceHalf),
		s.Radius(theme.RadiusMD),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		kit.DockRevealMotion(),
	).Children(func() {
		if strings.TrimSpace(title) != "" {
			ui.Text(title).Style(
				theme.Text(theme.TextSM),
				s.FontWeight(theme.WeightSemibold),
				s.TextColor(fg),
			)
		}
		if strings.TrimSpace(text) != "" {
			ui.Text(text).Style(
				theme.Text(theme.TextXS),
				s.TextColor(s.Palette.Text),
			)
		}
	})
}
