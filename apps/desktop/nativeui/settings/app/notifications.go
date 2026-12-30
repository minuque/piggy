package app

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var notifyPositionRows = [][]string{
	{"top-left", "top-center", "top-right"},
	{"bottom-left", "bottom-center", "bottom-right"},
}

func notifyPositionLabel(pos string) string {
	switch pos {
	case "top-left":
		return locales.NotifyPosTopLeft()
	case "top-center":
		return locales.NotifyPosTopCenter()
	case "top-right":
		return locales.NotifyPosTopRight()
	case "bottom-left":
		return locales.NotifyPosBottomLeft()
	case "bottom-center":
		return locales.NotifyPosBottomCenter()
	case "bottom-right":
		return locales.NotifyPosBottomRight()
	default:
		return pos
	}
}

func notifySoundLabel(id string) string {
	switch id {
	case "none":
		return locales.NotifySoundNone()
	case "zeron-done":
		return locales.NotifySoundZeronDone()
	case "zeron-request":
		return locales.NotifySoundZeronRequest()
	case "zeron-attention":
		return locales.NotifySoundZeronAttention()
	case "chime":
		return locales.NotifySoundChime()
	case "rise":
		return locales.NotifySoundRise()
	case "error-low":
		return locales.NotifySoundErrorLow()
	default:
		return id
	}
}

func viewPositionPicker(
	keyPrefix string,
	groupLabel func() string,
	current func() string,
	blocked func() string,
	occupiedTip func() string,
	enabled func() bool,
	onPick func(string),
) {
	ui.Row().Style(s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
		ui.Text(func() string {
			return notifyPositionLabel(current())
		}).Style(
			theme.Text(theme.TextSM),
			s.TextColor(s.Palette.TextMuted),
			s.NoShrink(true),
		)

		ui.Column().Role(ui.RoleRadioGroup).Label(groupLabel).Style(
			s.Width(116),
			s.Height(62),
			s.Radius(theme.RadiusMD),
			s.Background(theme.SubtleBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Padding(theme.Space2),
			s.Justify(s.SpaceBetween),
			s.NoShrink(true),
		).Children(func() {
			for _, row := range notifyPositionRows {
				r := row
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
					for _, p := range r {
						pos := p
						selected := func() bool { return current() == pos }
						occupied := func() bool { return blocked() == pos }
						tip := func() string {
							if occupied() {
								return occupiedTip()
							}
							return notifyPositionLabel(pos)
						}
						spot := ui.ButtonBase().
							Key(keyPrefix+":"+pos).
							Role(ui.RoleRadio).
							Label(tip).
							Tooltip(tip).
							Checked(selected).
							Disabled(func() bool { return occupied() || !enabled() }).
							Style(
								s.Width(28),
								s.Height(14),
								s.Radius(theme.RadiusFull),
								s.Justify(s.Center),
								s.Align(s.Center),
								s.BorderWidth(1),
								s.BorderColor(s.Palette.Border),
								s.Background(s.Palette.SurfaceHover),
								s.Cursor(s.CursorPointer),
								s.Hover(s.Background(s.Palette.SurfacePressed)),
								s.Checked(
									s.Background(s.Palette.Accent),
									s.BorderColor(s.Palette.Accent),
								),
								s.Dynamic(func() s.Attr {
									if selected() {
										return s.Disabled(s.Opacity(0.5), s.Cursor(s.CursorDefault))
									}
									return s.Disabled(
										s.Background(s.Transparent),
										s.BorderColor(s.Palette.Border),
										s.Opacity(0.5),
										s.Cursor(s.CursorDefault),
									)
								}),
							).
							OnClick(func() {
								if occupied() || selected() {
									return
								}
								onPick(pos)
							})
						spot.Children(func() {
							ui.Show(selected, func() {
								theme.StaticIcon("check", theme.IconSM, s.Palette.AccentText)
							})
							ui.Show(occupied, func() {
								theme.StaticIcon("x", theme.IconSM, s.Palette.TextMuted)
							})
						})
					}
				})
			}
		})
	})
}

func viewSoundSelect(selected *ui.Signal[string]) ui.Element {
	sel := ui.SelectBase(selected)
	sel.Popup(func(panel ui.Element) {
		panel.Style(kit.OptionPanel(), s.Overflow(s.Scroll), s.MaxHeight(kit.OptionListHeight))
		for _, id := range session.NotifySounds {
			item := sel.Item(id).Label(notifySoundLabel(id)).Style(kit.OptionRow(), s.Focused(s.Background(theme.SelectedBg)))
			item.Children(func() {
				kit.OptionContent(notifySoundLabel(id), func() bool { return selected.Get() == id })
			})
		}
	})
	return sel.Trigger.Style(
		theme.Field(),
		s.BorderWidth(1),
		s.Radius(theme.RadiusMD),
		s.MinHeight(theme.ControlLG),
		s.Padding(theme.Space1, theme.Space3),
		s.Gap(theme.Space2),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Grow(1),
		s.MinWidth(0),
	).Children(func() {
		kit.CutTip(ui.Text(func() string { return notifySoundLabel(selected.Get()) }).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0)))
		theme.StaticIcon("chevron-down", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
	})
}

func viewSoundPicker(
	selectKey string,
	previewKey string,
	label func() string,
	sig *ui.Signal[string],
	enabled func() bool,
	volumeFn func() int,
	onCommit func(string),
	onPreview func(string, int),
) {
	ui.Row().Style(s.Width(shared.ControlWidth), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		viewSoundSelect(sig).
			Key(selectKey).
			Label(label).
			Disabled(func() bool { return !enabled() }).
			OnChange(func() {
				next := sig.Peek()
				onCommit(next)
				if onPreview != nil && next != "none" && volumeFn() > 0 {
					onPreview(next, volumeFn())
				}
			})

		canPreview := func() bool {
			return enabled() && onPreview != nil && sig.Get() != "none" && volumeFn() > 0
		}
		btn := ui.ButtonBase().
			Key(previewKey).
			Label(locales.NotifyPreviewSound).
			Tooltip(locales.NotifyPreviewSound).
			Disabled(func() bool { return !canPreview() }).
			Style(
				s.Width(theme.ControlLG),
				s.Height(theme.ControlLG),
				s.Radius(theme.RadiusSM),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorDefault)),
			).
			OnClick(func() {
				if onPreview == nil {
					return
				}
				id := sig.Peek()
				vol := volumeFn()
				if id != "none" && vol > 0 {
					onPreview(id, vol)
				}
			})
		btn.Children(func() {
			theme.StaticIconFor(btn, "play", theme.IconMD, s.Palette.TextMuted, s.Palette.Text)
		})
	})
}

func viewNotifyMasterCard(rows ...func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		for i, row := range rows {
			if i > 0 {
				ui.Divider()
			}
			row()
		}
	})
}

func viewNotifications(st *State, hub *session.Hub, act Actions) {
	def := session.DefaultPreferences()
	initSessionPos, initToastPos := session.ResolveNotifyPositions(st.Prefs.NotifySessionPosition, st.Prefs.NotifyToastPosition)
	sessionNotify := ui.NewSignal(st.Prefs.SessionNotify)
	notify := ui.NewSignal(st.Prefs.Notify)
	notifyComplete := ui.NewSignal(st.Prefs.NotifyComplete)
	notifyInput := ui.NewSignal(st.Prefs.NotifyInput)
	notifyError := ui.NewSignal(st.Prefs.NotifyError)
	notifySound := ui.NewSignal(st.Prefs.NotifySound)
	notifyVolume := ui.NewSignal(float64(session.NormalizeNotifyVolume(st.Prefs.NotifyVolume)))
	completeSound := ui.NewSignal(session.NormalizeNotifySound(st.Prefs.NotifyCompleteSound, def.NotifyCompleteSound))
	inputSound := ui.NewSignal(session.NormalizeNotifySound(st.Prefs.NotifyInputSound, def.NotifyInputSound))
	errorSound := ui.NewSignal(session.NormalizeNotifySound(st.Prefs.NotifyErrorSound, def.NotifyErrorSound))
	sessionPos := ui.NewSignal(initSessionPos)
	toastPos := ui.NewSignal(initToastPos)

	ui.Watch(st.PrefsRev.Get, func(_, _ uint64) {
		p := st.PrefsSig.Peek()
		sp, tp := session.ResolveNotifyPositions(p.NotifySessionPosition, p.NotifyToastPosition)
		sessionNotify.Set(p.SessionNotify)
		notify.Set(p.Notify)
		notifyComplete.Set(p.NotifyComplete)
		notifyInput.Set(p.NotifyInput)
		notifyError.Set(p.NotifyError)
		notifySound.Set(p.NotifySound)
		notifyVolume.Set(float64(session.NormalizeNotifyVolume(p.NotifyVolume)))
		completeSound.Set(session.NormalizeNotifySound(p.NotifyCompleteSound, def.NotifyCompleteSound))
		inputSound.Set(session.NormalizeNotifySound(p.NotifyInputSound, def.NotifyInputSound))
		errorSound.Set(session.NormalizeNotifySound(p.NotifyErrorSound, def.NotifyErrorSound))
		sessionPos.Set(sp)
		toastPos.Set(tp)
	})

	syncNotify := func() {
		st.PrefsSig.Set(st.Prefs)
		hub.Prefs = st.Prefs
		if act.OnNotifyPref != nil {
			act.OnNotifyPref()
		}
	}

	commitSessionPos := func(pos string) {
		pos = session.NormalizeNotifyPosition(pos, def.NotifySessionPosition)
		if pos == toastPos.Peek() || pos == sessionPos.Peek() {
			return
		}
		sessionPos.Set(pos)
		st.Prefs.NotifySessionPosition = pos
		syncNotify()
		st.PatchPreferences(hub, map[string]any{"notifySessionPosition": pos})
	}

	commitToastPos := func(pos string) {
		pos = session.NormalizeNotifyPosition(pos, def.NotifyToastPosition)
		if pos == sessionPos.Peek() || pos == toastPos.Peek() {
			return
		}
		toastPos.Set(pos)
		st.Prefs.NotifyToastPosition = pos
		syncNotify()
		st.PatchPreferences(hub, map[string]any{"notifyToastPosition": pos})
	}

	commitVolume := func(vol int) {
		vol = session.NormalizeNotifyVolume(vol)
		notifyVolume.Set(float64(vol))
		if vol == st.Prefs.NotifyVolume {
			return
		}
		st.Prefs.NotifyVolume = vol
		syncNotify()
		st.PatchPreferences(hub, map[string]any{"notifyVolume": vol})
	}

	currentVolume := func() int {
		return session.NormalizeNotifyVolume(int(math.Round(notifyVolume.Get())))
	}

	on := func() bool { return st.PrefsSig.Get().SessionNotify }
	off := func() bool { return !on() }
	soundOn := func() bool { return on() && notifySound.Get() }
	toggle := func(sig *ui.Signal[bool], field *bool, key, name, label string) ui.Element {
		return ui.Switch(sig, "").Key(key).Label(label).OnChange(func() {
			v := sig.Peek()
			*field = v
			syncNotify()
			st.PatchPreferences(hub, map[string]any{name: v})
		})
	}

	viewNotifyMasterCard(
		func() {
			shared.Row("row-session-notify", locales.NotifySession(), locales.NotifySessionDesc(), func() {
				toggle(sessionNotify, &st.Prefs.SessionNotify, "pref-session-notify", "sessionNotify", locales.NotifySession())
			})
		},
		func() {
			shared.Row("row-notify", locales.NotifySystem(), locales.NotifySystemDesc(), func() {
				toggle(notify, &st.Prefs.Notify, "pref-notify", "notify", locales.NotifySystem()).Disabled(off)
			})
		},
	)

	eventRow := func(rowKey, soundKey, switchKey string, title, soundLabel func() string, switchSig *ui.Signal[bool], switchField *bool, switchName string, sound *ui.Signal[string], soundField *string, soundName, fallback string) func() {
		commit := func(id string) {
			id = session.NormalizeNotifySound(id, fallback)
			sound.Set(id)
			if id == *soundField {
				return
			}
			*soundField = id
			syncNotify()
			st.PatchPreferences(hub, map[string]any{soundName: id})
		}
		return func() {
			shared.RowWithReset(
				rowKey,
				title(),
				"",
				func() bool { return on() && sound.Get() != fallback },
				func() { commit(fallback) },
				func() {
					viewSoundPicker(soundKey, soundKey+"-preview", soundLabel, sound, soundOn, currentVolume, commit, act.PreviewNotificationSound)
					toggle(switchSig, switchField, switchKey, switchName, title()).Disabled(off)
				},
			)
		}
	}
	shared.Group(locales.NotifySectionEvents(), nil, []func(){
		eventRow("row-notify-complete", "pref-notify-complete-sound", "pref-notify-complete", locales.NotifyComplete, locales.NotifyCompleteSound,
			notifyComplete, &st.Prefs.NotifyComplete, "notifyComplete", completeSound, &st.Prefs.NotifyCompleteSound, "notifyCompleteSound", def.NotifyCompleteSound),
		eventRow("row-notify-input", "pref-notify-input-sound", "pref-notify-input", locales.NotifyInput, locales.NotifyInputSound,
			notifyInput, &st.Prefs.NotifyInput, "notifyInput", inputSound, &st.Prefs.NotifyInputSound, "notifyInputSound", def.NotifyInputSound),
		eventRow("row-notify-error", "pref-notify-error-sound", "pref-notify-error", locales.NotifyError, locales.NotifyErrorSound,
			notifyError, &st.Prefs.NotifyError, "notifyError", errorSound, &st.Prefs.NotifyErrorSound, "notifyErrorSound", def.NotifyErrorSound),
	}, "")

	var test func()
	if act.SendTestNotification != nil {
		test = func() {
			kit.SecondaryButton(locales.NotifyTestAction()).Key("notify-test-btn").Disabled(off).OnClick(act.SendTestNotification)
		}
	}
	shared.Group(locales.NotifySectionInApp(), test, []func(){
		func() {
			shared.RowWithReset(
				"row-notify-session-pos",
				locales.NotifySessionPos(),
				"",
				func() bool {
					return on() && sessionPos.Get() != def.NotifySessionPosition && toastPos.Get() != def.NotifySessionPosition
				},
				func() { commitSessionPos(def.NotifySessionPosition) },
				func() {
					viewPositionPicker(
						"pref-notify-session-pos",
						locales.NotifySessionPos,
						sessionPos.Get,
						toastPos.Get,
						locales.NotifyPosOccupiedByToast,
						on,
						commitSessionPos,
					)
				},
			)
		},
		func() {
			shared.RowWithReset(
				"row-notify-toast-pos",
				locales.NotifyToastPos(),
				locales.NotifyToastPosDesc(),
				func() bool {
					return toastPos.Get() != def.NotifyToastPosition && sessionPos.Get() != def.NotifyToastPosition
				},
				func() { commitToastPos(def.NotifyToastPosition) },
				func() {
					viewPositionPicker(
						"pref-notify-toast-pos",
						locales.NotifyToastPos,
						toastPos.Get,
						sessionPos.Get,
						locales.NotifyPosOccupiedBySession,
						func() bool { return true },
						commitToastPos,
					)
				},
			)
		},
		func() {
			shared.RowWithReset(
				"row-notify-sound",
				locales.NotifySoundEnable(),
				locales.NotifySoundEnableDesc(),
				func() bool {
					return on() && session.NormalizeNotifyVolume(st.PrefsSig.Get().NotifyVolume) != def.NotifyVolume
				},
				func() { commitVolume(def.NotifyVolume) },
				func() {
					ui.Row().Style(s.Width(shared.ControlWidth), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
						ui.Show(func() bool { return currentVolume() == 0 }, func() {
							theme.StaticIcon("volume-x", theme.IconMD, s.Palette.TextMuted)
						}, func() {
							theme.StaticIcon("volume-2", theme.IconMD, s.Palette.TextMuted)
						})
						ui.Slider(notifyVolume, float64(session.NotifyVolumeMin), float64(session.NotifyVolumeMax)).
							Key("pref-notify-volume").
							Label(locales.NotifyVolume()).
							Disabled(func() bool { return !soundOn() }).
							Style(s.Grow(1), s.MinWidth(0)).
							OnChange(func() {
								commitVolume(int(math.Round(notifyVolume.Peek())))
							})
						ui.Text(func() string {
							return fmt.Sprintf("%d%%", currentVolume())
						}).Style(
							theme.Text(theme.TextMD),
							s.TextColor(s.Palette.TextMuted),
							s.FontFeatures("tnum"),
							s.Width(42),
						)
					})
					toggle(notifySound, &st.Prefs.NotifySound, "pref-notify-sound", "notifySound", locales.NotifySoundEnable()).Disabled(off)
				},
			)
		},
	}, "")
}
