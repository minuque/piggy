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
			s.Background(theme.CodeSurfaceBg),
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
							Key(keyPrefix + ":" + pos).
							Role(ui.RoleRadio).
							Label(tip).
							Tooltip(tip).
							Checked(selected).
							Disabled(occupied).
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
								s.Disabled(
									s.Background(s.Transparent),
									s.BorderColor(s.Palette.Border),
									s.Opacity(0.5),
									s.Cursor(s.CursorDefault),
								),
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
	ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		ui.SelectNamed(sig, session.NotifySounds, notifySoundLabel).
			Key(selectKey).
			Label(label).
			Disabled(func() bool { return !enabled() }).
			Style(s.Width(156)).
			OnChange(func() {
				next := sig.Peek()
				onCommit(next)
				if onPreview != nil && next != "none" && volumeFn() > 0 {
					onPreview(next, volumeFn())
				}
			})

		canPreview := func() bool {
			return onPreview != nil && sig.Get() != "none" && volumeFn() > 0
		}
		btn := ui.ButtonBase().
			Key(previewKey).
			Label(locales.NotifyPreviewSound).
			Tooltip(locales.NotifyPreviewSound).
			Disabled(func() bool { return !canPreview() }).
			Style(
				s.Width(theme.ControlMD),
				s.Height(theme.ControlMD),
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

func viewNotifications(st *State, hub *session.Hub, act Actions) {
	def := session.DefaultPreferences()
	initSessionPos, initToastPos := session.ResolveNotifyPositions(st.Prefs.NotifySessionPosition, st.Prefs.NotifyToastPosition)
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

	inAppRows := []func(){
		func() {
			shared.RowWithReset(
				"row-notify-session-pos",
				locales.NotifySessionPos(),
				locales.NotifySessionPosDesc(),
				func() bool {
					return sessionPos.Get() != def.NotifySessionPosition && toastPos.Get() != def.NotifySessionPosition
				},
				func() { commitSessionPos(def.NotifySessionPosition) },
				func() {
					viewPositionPicker(
						"pref-notify-session-pos",
						locales.NotifySessionPos,
						sessionPos.Get,
						toastPos.Get,
						locales.NotifyPosOccupiedByToast,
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
						commitToastPos,
					)
				},
			)
		},
	}
	if act.SendTestNotification != nil {
		inAppRows = append(inAppRows, func() {
			shared.Row("row-notify-test", locales.NotifyTestTitle(), locales.NotifyTestRowDesc(), func() {
				kit.SecondaryButton(locales.NotifyTestAction()).Key("notify-test-btn").OnClick(act.SendTestNotification)
			})
		})
	}
	shared.Group(locales.NotifySectionInApp(), nil, inAppRows, "")

	shared.Group(locales.NotifySectionSounds(), nil, []func(){
		func() {
			shared.Row("row-notify-sound", locales.NotifySoundEnable(), locales.NotifySoundEnableDesc(), func() {
				ui.Switch(notifySound, "").Key("pref-notify-sound").Label(locales.NotifySoundEnable()).OnChange(func() {
					v := notifySound.Peek()
					st.Prefs.NotifySound = v
					syncNotify()
					st.PatchPreferences(hub, map[string]any{"notifySound": v})
				})
			})
		},
		func() {
			shared.RowWithReset(
				"row-notify-volume",
				locales.NotifyVolume(),
				locales.NotifyVolumeDesc(),
				func() bool { return session.NormalizeNotifyVolume(st.PrefsSig.Get().NotifyVolume) != def.NotifyVolume },
				func() { commitVolume(def.NotifyVolume) },
				func() {
					ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
						ui.Show(func() bool { return currentVolume() == 0 }, func() {
							theme.StaticIcon("volume-x", theme.IconMD, s.Palette.TextMuted)
						}, func() {
							theme.StaticIcon("volume-2", theme.IconMD, s.Palette.TextMuted)
						})
						ui.StepSlider(
							notifyVolume,
							float64(session.NotifyVolumeMin),
							float64(session.NotifyVolumeMax),
							float64(session.NotifyVolumeStep),
						).
							Key("pref-notify-volume").
							Label(locales.NotifyVolume()).
							Disabled(func() bool { return !notifySound.Get() }).
							Style(s.Width(172)).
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
				},
			)
		},
		func() {
			commit := func(id string) {
				id = session.NormalizeNotifySound(id, def.NotifyCompleteSound)
				completeSound.Set(id)
				if id == st.Prefs.NotifyCompleteSound {
					return
				}
				st.Prefs.NotifyCompleteSound = id
				syncNotify()
				st.PatchPreferences(hub, map[string]any{"notifyCompleteSound": id})
			}
			shared.RowWithReset(
				"row-notify-complete-sound",
				locales.NotifyCompleteSound(),
				"",
				func() bool { return completeSound.Get() != def.NotifyCompleteSound },
				func() { commit(def.NotifyCompleteSound) },
				func() {
					viewSoundPicker(
						"pref-notify-complete-sound",
						"pref-notify-complete-sound-preview",
						locales.NotifyCompleteSound,
						completeSound,
						notifySound.Get,
						currentVolume,
						commit,
						act.PreviewNotificationSound,
					)
				},
			)
		},
		func() {
			commit := func(id string) {
				id = session.NormalizeNotifySound(id, def.NotifyInputSound)
				inputSound.Set(id)
				if id == st.Prefs.NotifyInputSound {
					return
				}
				st.Prefs.NotifyInputSound = id
				syncNotify()
				st.PatchPreferences(hub, map[string]any{"notifyInputSound": id})
			}
			shared.RowWithReset(
				"row-notify-input-sound",
				locales.NotifyInputSound(),
				"",
				func() bool { return inputSound.Get() != def.NotifyInputSound },
				func() { commit(def.NotifyInputSound) },
				func() {
					viewSoundPicker(
						"pref-notify-input-sound",
						"pref-notify-input-sound-preview",
						locales.NotifyInputSound,
						inputSound,
						notifySound.Get,
						currentVolume,
						commit,
						act.PreviewNotificationSound,
					)
				},
			)
		},
		func() {
			commit := func(id string) {
				id = session.NormalizeNotifySound(id, def.NotifyErrorSound)
				errorSound.Set(id)
				if id == st.Prefs.NotifyErrorSound {
					return
				}
				st.Prefs.NotifyErrorSound = id
				syncNotify()
				st.PatchPreferences(hub, map[string]any{"notifyErrorSound": id})
			}
			shared.RowWithReset(
				"row-notify-error-sound",
				locales.NotifyErrorSound(),
				"",
				func() bool { return errorSound.Get() != def.NotifyErrorSound },
				func() { commit(def.NotifyErrorSound) },
				func() {
					viewSoundPicker(
						"pref-notify-error-sound",
						"pref-notify-error-sound-preview",
						locales.NotifyErrorSound,
						errorSound,
						notifySound.Get,
						currentVolume,
						commit,
						act.PreviewNotificationSound,
					)
				},
			)
		},
	}, "")

	shared.Group(locales.NotifySectionSystem(), nil, []func(){
		func() {
			shared.Row("row-notify", locales.NotifySystem(), locales.NotifySystemDesc(), func() {
				ui.Switch(notify, "").Key("pref-notify").Label(locales.NotifySystem()).OnChange(func() {
					v := notify.Peek()
					st.Prefs.Notify = v
					syncNotify()
					st.PatchPreferences(hub, map[string]any{"notify": v})
				})
			})
		},
		func() {
			shared.Row("row-notify-complete", locales.NotifyComplete(), locales.NotifyCompleteDesc(), func() {
				ui.Switch(notifyComplete, "").Key("pref-notify-complete").Label(locales.NotifyComplete()).OnChange(func() {
					v := notifyComplete.Peek()
					st.Prefs.NotifyComplete = v
					syncNotify()
					st.PatchPreferences(hub, map[string]any{"notifyComplete": v})
				})
			})
		},
		func() {
			shared.Row("row-notify-input", locales.NotifyInput(), locales.NotifyInputDesc(), func() {
				ui.Switch(notifyInput, "").Key("pref-notify-input").Label(locales.NotifyInput()).OnChange(func() {
					v := notifyInput.Peek()
					st.Prefs.NotifyInput = v
					syncNotify()
					st.PatchPreferences(hub, map[string]any{"notifyInput": v})
				})
			})
		},
		func() {
			shared.Row("row-notify-error", locales.NotifyError(), locales.NotifyErrorDesc(), func() {
				ui.Switch(notifyError, "").Key("pref-notify-error").Label(locales.NotifyError()).OnChange(func() {
					v := notifyError.Peek()
					st.Prefs.NotifyError = v
					syncNotify()
					st.PatchPreferences(hub, map[string]any{"notifyError": v})
				})
			})
		},
	}, "")
}
