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
		viewOverviewStepPills(ov, extPath, inter.Steps, nil, func(int) {
			ov.SandboxSelected.Set("")
			ov.SandboxCustom.Set("")
			ov.SandboxSubmitted.Set(false)
			ov.SandboxActionID.Set("")
		})
		ui.Dynamic(func() {
			stepIdx := ov.ActiveStep.Get()
			var activeStep *gateway.ExtensionOverviewStep
			if len(inter.Steps) > 0 {
				if stepIdx < 0 || stepIdx >= len(inter.Steps) {
					stepIdx = 0
				}
				activeStep = &inter.Steps[stepIdx]
			}
			if inter.Sandbox != nil {
				viewOverviewSandbox(ov, extPath, inter.Sandbox, activeStep)
				return
			}
			viewOverviewStepPreview(activeStep)
		})
	})
}

func viewOverviewSandbox(ov *extOverviewState, extPath string, sb *gateway.ExtensionOverviewSandbox, step *gateway.ExtensionOverviewStep) {
	isActions := strings.EqualFold(sb.Kind, "actions")

	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4), s.Align(s.Stretch), s.Wrap(true)).Children(func() {
		ui.Column().Style(
			s.Grow(1),
			s.Basis(260),
			s.MinWidth(240),
			s.Padding(theme.Space4),
			s.Gap(theme.Space3),
			s.Radius(theme.RadiusLG),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(theme.BorderSubtle),
		).Children(func() {
			selectedID := ov.SandboxSelected.Get()
			if isActions {
				selectedID = ov.SandboxActionID.Get()
			}
			customText := strings.TrimSpace(ov.SandboxCustom.Get())
			submitted := ov.SandboxSubmitted.Get()

			var activeOpt *gateway.ExtensionOverviewSandboxOption
			for i := range sb.Options {
				if sb.Options[i].ID == selectedID {
					activeOpt = &sb.Options[i]
					break
				}
			}

			header := sb.Header
			badge := ""
			badgeTone := ""
			var lines []gateway.ExtensionOverviewPreviewLine
			if step != nil && step.Preview != nil {
				if strings.TrimSpace(header) == "" {
					header = step.Preview.Header
				}
				badge = step.Preview.Badge
				badgeTone = step.Preview.BadgeTone
				lines = step.Preview.Lines
			}
			if activeOpt != nil && len(activeOpt.PreviewLines) > 0 {
				lines = activeOpt.PreviewLines
			}
			if strings.TrimSpace(header) != "" || strings.TrimSpace(badge) != "" {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					ui.Text(header).Style(
						theme.Text(theme.TextSM),
						s.FontWeight(theme.WeightSemibold),
						s.TextColor(theme.TextStrong),
						s.Grow(1),
						s.MinWidth(0),
					)
					if strings.TrimSpace(badge) != "" {
						fg, bg, _ := overviewToneColors(badgeTone)
						kit.Tag(badge, fg, bg)
					}
				})
			}

			viewPreviewLines(lines)

			switch {
			case !isActions && submitted && customText != "":
				viewSandboxFeedback(locales.ExtOverviewCustomSubmitted(), customText, "accent")
			case activeOpt != nil && (isActions || submitted):
				viewSandboxFeedback(activeOpt.ResultTitle, activeOpt.ResultText, activeOpt.ResultTone)
			case step != nil && (strings.TrimSpace(step.Title) != "" || strings.TrimSpace(step.Description) != ""):
				ui.Column().Style(s.Gap(theme.SpaceHalf)).Children(func() {
					ui.Text(step.Title).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(theme.TextStrong))
					ui.Text(step.Description).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
				})
			}
			if step != nil && step.Preview != nil && strings.TrimSpace(step.Preview.ActionHint) != "" {
				ui.Text(step.Preview.ActionHint).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
			}
		})

		ui.Column().Style(
			s.Grow(1),
			s.Basis(260),
			s.MinWidth(240),
			s.Padding(theme.Space4),
			s.Gap(theme.Space3),
			s.Radius(theme.RadiusLG),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(theme.BorderSubtle),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				title := sb.Prompt
				if strings.TrimSpace(title) == "" {
					title = locales.ExtOverviewTryIt()
				}
				ui.Text(title).Style(
					theme.Text(theme.TextMD),
					s.FontWeight(theme.WeightSemibold),
					s.TextColor(theme.TextStrong),
					s.Grow(1),
					s.MinWidth(0),
				)
			})
			if isActions {
				viewSandboxActions(ov, extPath, sb)
			} else {
				viewSandboxChoices(ov, extPath, sb)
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
						return s.Palette.Accent.Alpha(0.6)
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
						ui.Text(o.Label).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(theme.TextStrong))
						if strings.TrimSpace(o.Description) != "" {
							ui.Text(o.Description).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
						}
					})
				})
			})
		}
		if sb.AllowCustom {
			placeholder := sb.CustomPlaceholder
			kit.TextInput(ov.SandboxCustom).
				Placeholder(placeholder).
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
				Style(s.Width(s.Fill), theme.Text(theme.TextSM))
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			canSubmit := selectedID != "" || strings.TrimSpace(ov.SandboxCustom.Get()) != ""
			kit.PrimaryButton(locales.ExtOverviewSubmit()).
				Key("ext-sb-submit:"+extPath).
				Disabled(!canSubmit).
				OnClick(func() {
					if selectedID == "" && strings.TrimSpace(ov.SandboxCustom.Peek()) == "" {
						return
					}
					ov.SandboxSubmitted.Set(true)
				})
			kit.GhostButton(locales.ExtOverviewReset()).
				Key("ext-sb-reset:"+extPath).
				OnClick(func() {
					ov.SandboxSelected.Set("")
					ov.SandboxCustom.Set("")
					ov.SandboxSubmitted.Set(false)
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
						ui.Text(o.Label).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(theme.TextStrong))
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
					Key("ext-sb-act-reset:"+extPath).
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
						s.TextColor(theme.TextStrong),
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
				ui.Text(step.Title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.TextColor(theme.TextStrong))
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
				rowBorder = s.Palette.Accent.Alpha(0.45)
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
