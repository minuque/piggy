package settings

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	projectToolCandidates = []string{"read", "edit", "write", "bash", "powershell", "grep", "find", "codemode"}
	projectThinkingValues = []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"}
)

func isOverridden(st *State, keys ...string) bool {
	for _, k := range keys {
		if slices.Contains(st.Pi.Overridden, k) {
			return true
		}
	}
	return false
}

func viewPi(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		viewPiCoreGroup(ts, st, act)
		if st.Scope(hub) != "global" {
			viewProjectPiOverrides(st, hub, act, true)
			return
		}
		var trailing func()
		if st.Pi.File != "" {
			file := st.Pi.File
			trailing = func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(file).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
					if act.OpenPath != nil {
						theme.SecondaryButton(locales.CommonOpenFile()).Key("pi-open-file").OnClick(func() {
							act.OpenPath(file)
						})
					}
				})
			}
		}
		group(locales.PiCoreSettings(), trailing, []func(){
			func() {
				row("row-pi-compact", locales.PiAutoCompact(), locales.PiAutoCompactDesc(), func() {
					en := ui.NewSignal(st.Pi.Compaction.Enabled)
					ui.Switch(en, "").Key("pi-compact").Label(locales.PiAutoCompact()).OnChange(func() {
						v := en.Peek()
						st.Pi.Compaction.Enabled = v
						st.PatchPiSettings(hub, map[string]any{"compaction": map[string]any{"enabled": v}})
					})
				})
			},
			func() {
				row("row-pi-transport", locales.PiTransport(), locales.PiTransportDesc(), func() {
					initTr := st.Pi.Transport
					if initTr == "" {
						initTr = "auto"
					}
					tr := ui.NewSignal(initTr)
					ui.Select(tr, []string{"auto", "sse", "websocket", "websocket-cached"}).
						Key("pi-transport").Style(s.Width(180)).OnChange(func() {
						v := tr.Peek()
						st.Pi.Transport = v
						st.PatchPiSettings(hub, map[string]any{"transport": v})
					})
				})
			},
			func() {
				row("row-pi-steer", locales.PiSteerMode(), locales.PiSteerModeDesc(), func() {
					initSm := st.Pi.SteeringMode
					if initSm == "" {
						initSm = "one-at-a-time"
					}
					sm := ui.NewSignal(initSm)
					ui.Select(sm, []string{"one-at-a-time", "all"}).
						Key("pi-steer").Style(s.Width(180)).OnChange(func() {
						v := sm.Peek()
						st.Pi.SteeringMode = v
						st.PatchPiSettings(hub, map[string]any{"steeringMode": v})
					})
				})
			},
			func() {
				row("row-pi-follow-up", locales.PiFollowUpMode(), locales.PiFollowUpModeDesc(), func() {
					initFm := st.Pi.FollowUpMode
					if initFm == "" {
						initFm = "one-at-a-time"
					}
					fm := ui.NewSignal(initFm)
					ui.Select(fm, []string{"one-at-a-time", "all"}).
						Key("pi-follow-up").Style(s.Width(180)).OnChange(func() {
						v := fm.Peek()
						st.Pi.FollowUpMode = v
						st.PatchPiSettings(hub, map[string]any{"followUpMode": v})
					})
				})
			},
			func() {
				row("row-pi-hide-think", locales.PiHideThinking(), locales.PiHideThinkingDesc(), func() {
					hide := ui.NewSignal(st.Pi.HideThinkingBlock)
					ui.Switch(hide, "").Key("pi-hide-think").Label(locales.PiHideThinking()).OnChange(func() {
						v := hide.Peek()
						st.Pi.HideThinkingBlock = v
						hub.SetHideThinkingBlock(v)
						st.PatchPiSettings(hub, map[string]any{"hideThinkingBlock": v})
					})
				})
			},
			func() {
				row("row-pi-proxy", locales.PiProxy(), locales.PiProxyDesc(), func() {
					ui.TextInput(st.PiProxySig).
						Placeholder("http://127.0.0.1:7890").
						Key("pi-proxy").
						Style(s.Width(240))
					theme.SecondaryButton(locales.CommonSave()).Key("pi-proxy-save").OnClick(func() {
						val := strings.TrimSpace(st.PiProxySig.Peek())
						st.Pi.HTTPProxy = val
						var patchVal any = val
						if val == "" {
							patchVal = nil
						}
						st.PatchPiSettings(hub, map[string]any{"httpProxy": patchVal})
					})
				})
			},
			func() {
				row("row-pi-shell", locales.PiShellPath(), locales.PiShellPathDesc(), func() {
					ui.TextInput(st.PiShellPathSig).Placeholder(locales.FontSystemDefault()).Key("pi-shell-path").Style(s.Width(200))
					theme.SecondaryButton(locales.CommonSave()).Key("pi-shell-save").OnClick(func() {
						v := strings.TrimSpace(st.PiShellPathSig.Peek())
						if v == "" {
							st.PatchPiSettings(hub, map[string]any{"shellPath": nil})
							return
						}
						st.PatchPiSettings(hub, map[string]any{"shellPath": v})
					})
				})
			},
			func() {
				row("row-pi-shell-prefix", locales.PiShellPrefix(), locales.PiShellPrefixDesc(), func() {
					ui.TextInput(st.PiShellPrefixSig).Placeholder("").Key("pi-shell-prefix").Style(s.Width(200))
					theme.SecondaryButton(locales.CommonSave()).Key("pi-shell-prefix-save").OnClick(func() {
						v := strings.TrimSpace(st.PiShellPrefixSig.Peek())
						if v == "" {
							st.PatchPiSettings(hub, map[string]any{"shellCommandPrefix": nil})
							return
						}
						st.PatchPiSettings(hub, map[string]any{"shellCommandPrefix": v})
					})
				})
			},
			func() {
				viewGlobalDefaultToolsRow(st, hub)
			},
		}, "")
	})
}

func viewGlobalDefaultToolsRow(st *State, hub *session.Hub) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(14, 18), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(locales.PiDefaultTools()).Style(s.FontSize(13.5), s.FontWeight(500))
				ui.Text(locales.PiDefaultToolsDesc()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			if len(st.Pi.DefaultTools) > 0 {
				theme.SecondaryButton(locales.CommonResetDefault()).Key("pi-tools-reset").OnClick(func() {
					st.PatchPiSettings(hub, map[string]any{"defaultTools": nil})
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
			for _, name := range projectToolCandidates {
				toolName := name
				active := slices.Contains(st.Pi.DefaultTools, toolName)
				bg := s.Palette.Background
				border := s.Palette.Border
				fg := s.Palette.TextMuted
				if active {
					bg = theme.SelectedBg
					border = s.Palette.Accent
					fg = s.Palette.Text
				}
				btn := ui.ButtonBase().Key("pi-tool:"+toolName).Label(toolName).Style(
					s.Padding(4, 10),
					s.Radius(7),
					s.Background(bg),
					s.BorderWidth(1),
					s.BorderColor(border),
					s.Cursor(s.CursorPointer),
				).OnClick(func() {
					next := make([]string, 0, len(st.Pi.DefaultTools)+1)
					removed := false
					for _, e := range st.Pi.DefaultTools {
						if e == toolName {
							removed = true
							continue
						}
						next = append(next, e)
					}
					if !removed {
						next = append(next, toolName)
					}
					if len(next) == 0 {
						st.PatchPiSettings(hub, map[string]any{"defaultTools": nil})
						return
					}
					st.PatchPiSettings(hub, map[string]any{"defaultTools": next})
				})
				btn.Children(func() {
					ui.Text(toolName).Style(s.FontSize(12), s.TextColor(fg), s.FontWeight(500))
				})
			}
		})
	})
}

func viewProjectPiOverrides(st *State, hub *session.Hub, act Actions, includeShell bool) {
	followLabel := locales.ProjectFollowGlobal()

	models := hub.AvailableModels()
	modelOpts := make([]string, 0, len(models)+2)
	modelOpts = append(modelOpts, followLabel)
	curModel := followLabel
	if isOverridden(st, "defaultProvider", "defaultModel") && st.Pi.DefaultProvider != "" && st.Pi.DefaultModel != "" {
		curModel = st.Pi.DefaultProvider + "/" + st.Pi.DefaultModel
	}
	hasCur := curModel == followLabel
	for _, m := range models {
		key := m.Provider + "/" + m.ID
		modelOpts = append(modelOpts, key)
		if key == curModel {
			hasCur = true
		}
	}
	if !hasCur {
		modelOpts = append(modelOpts, curModel)
	}

	thinkingOpts := append([]string{followLabel}, projectThinkingValues...)
	curThinking := followLabel
	if isOverridden(st, "defaultThinkingLevel") && st.Pi.DefaultThinkingLevel != "" {
		curThinking = st.Pi.DefaultThinkingLevel
	}

	compactOpts := []string{followLabel, locales.CommonEnabled(), locales.CommonDisabled()}
	curCompact := followLabel
	if isOverridden(st, "compaction.enabled") {
		if st.Pi.Compaction.Enabled {
			curCompact = locales.CommonEnabled()
		} else {
			curCompact = locales.CommonDisabled()
		}
	}

	var trailing func()
	if st.Pi.File != "" {
		file := st.Pi.File
		trailing = func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(file).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				if act.OpenPath != nil {
					theme.SecondaryButton(locales.CommonOpenFile()).Key("proj-pi-open-file").OnClick(func() {
						act.OpenPath(file)
					})
				}
			})
		}
	}

	rows := []func(){
		func() {
			rowWithReset("row-proj-model", locales.DefaultModelTitle(), locales.DefaultModelDesc(),
				func() bool { return isOverridden(st, "defaultProvider", "defaultModel") },
				func() {
					st.PatchPiSettings(hub, map[string]any{"defaultProvider": nil, "defaultModel": nil})
				},
				func() {
					sel := ui.NewSignal(curModel)
					ui.Select(sel, modelOpts).Key("proj-model").Style(s.Width(240)).OnChange(func() {
						v := sel.Peek()
						if v == followLabel {
							st.PatchPiSettings(hub, map[string]any{"defaultProvider": nil, "defaultModel": nil})
							return
						}
						if prov, id, ok := strings.Cut(v, "/"); ok {
							st.PatchPiSettings(hub, map[string]any{"defaultProvider": prov, "defaultModel": id})
						}
					})
				},
			)
		},
		func() {
			rowWithReset("row-proj-thinking", locales.DefaultThinking(), locales.DefaultThinkingDesc(),
				func() bool { return isOverridden(st, "defaultThinkingLevel") },
				func() {
					st.PatchPiSettings(hub, map[string]any{"defaultThinkingLevel": nil})
				},
				func() {
					sel := ui.NewSignal(curThinking)
					ui.Select(sel, thinkingOpts).Key("proj-thinking").Style(s.Width(180)).OnChange(func() {
						v := sel.Peek()
						if v == followLabel {
							st.PatchPiSettings(hub, map[string]any{"defaultThinkingLevel": nil})
							return
						}
						st.PatchPiSettings(hub, map[string]any{"defaultThinkingLevel": v})
					})
				},
			)
		},
		func() {
			rowWithReset("row-proj-compact", locales.PiAutoCompact(), locales.PiAutoCompactDesc(),
				func() bool { return isOverridden(st, "compaction.enabled") },
				func() {
					st.PatchPiSettings(hub, map[string]any{"compaction": map[string]any{"enabled": nil}})
				},
				func() {
					sel := ui.NewSignal(curCompact)
					ui.Select(sel, compactOpts).Key("proj-compact").Style(s.Width(180)).OnChange(func() {
						v := sel.Peek()
						switch v {
						case locales.CommonEnabled():
							st.PatchPiSettings(hub, map[string]any{"compaction": map[string]any{"enabled": true}})
						case locales.CommonDisabled():
							st.PatchPiSettings(hub, map[string]any{"compaction": map[string]any{"enabled": false}})
						default:
							st.PatchPiSettings(hub, map[string]any{"compaction": map[string]any{"enabled": nil}})
						}
					})
				},
			)
		},
		func() {
			viewProjectToolsRow(st, hub)
		},
	}

	if includeShell {
		rows = append(rows,
			func() {
				rowWithReset("row-proj-shell", locales.ProjectShellPath(), locales.ProjectShellPathDesc(),
					func() bool { return isOverridden(st, "shellPath") },
					func() {
						st.PatchPiSettings(hub, map[string]any{"shellPath": nil})
					},
					func() {
						ui.TextInput(st.PiShellPathSig).Placeholder(followLabel).Key("proj-shell-path").Style(s.Width(200))
						theme.SecondaryButton(locales.CommonSave()).Key("proj-shell-save").OnClick(func() {
							v := strings.TrimSpace(st.PiShellPathSig.Peek())
							if v == "" {
								st.PatchPiSettings(hub, map[string]any{"shellPath": nil})
								return
							}
							st.PatchPiSettings(hub, map[string]any{"shellPath": v})
						})
					},
				)
			},
			func() {
				rowWithReset("row-proj-shell-prefix", locales.ProjectShellPrefix(), locales.ProjectShellPrefixDesc(),
					func() bool { return isOverridden(st, "shellCommandPrefix") },
					func() {
						st.PatchPiSettings(hub, map[string]any{"shellCommandPrefix": nil})
					},
					func() {
						ui.TextInput(st.PiShellPrefixSig).Placeholder(followLabel).Key("proj-shell-prefix").Style(s.Width(200))
						theme.SecondaryButton(locales.CommonSave()).Key("proj-shell-prefix-save").OnClick(func() {
							v := strings.TrimSpace(st.PiShellPrefixSig.Peek())
							if v == "" {
								st.PatchPiSettings(hub, map[string]any{"shellCommandPrefix": nil})
								return
							}
							st.PatchPiSettings(hub, map[string]any{"shellCommandPrefix": v})
						})
					},
				)
			},
		)
	}

	group(locales.ProjectPiOverrides(), trailing, rows, "")
}

func toolDeltaState(entries []string, name string) string {
	for _, e := range entries {
		if e == "+"+name {
			return "on"
		}
		if e == "-"+name {
			return "off"
		}
	}
	return ""
}

func cycleToolDelta(entries []string, name string) []string {
	cur := toolDeltaState(entries, name)
	out := make([]string, 0, len(entries)+1)
	for _, e := range entries {
		if e == "+"+name || e == "-"+name || e == name {
			continue
		}
		out = append(out, e)
	}
	switch cur {
	case "":
		out = append(out, "+"+name)
	case "on":
		out = append(out, "-"+name)
	}
	return out
}

func viewProjectToolsRow(st *State, hub *session.Hub) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(14, 18), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(locales.ProjectToolsOverride()).Style(s.FontSize(13.5), s.FontWeight(500))
				ui.Text(locales.ProjectToolsOverrideDesc()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			if len(st.Pi.ProjectTools) > 0 {
				theme.SecondaryButton(locales.CommonResetDefault()).Key("proj-tools-reset").OnClick(func() {
					st.PatchPiSettings(hub, map[string]any{"defaultTools": nil})
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
			for _, name := range projectToolCandidates {
				toolName := name
				state := toolDeltaState(st.Pi.ProjectTools, toolName)
				label := toolName
				bg := s.Palette.Background
				border := s.Palette.Border
				fg := s.Palette.TextMuted
				switch state {
				case "on":
					label = "+" + toolName
					bg = theme.SelectedBg
					border = s.Palette.Accent
					fg = s.Palette.Text
				case "off":
					label = "-" + toolName
					bg = theme.DangerSubtle
					border = theme.DangerSolid
					fg = theme.DangerSolid
				}
				btn := ui.ButtonBase().Key("proj-tool:"+toolName).Label(label).Style(
					s.Padding(4, 10),
					s.Radius(7),
					s.Background(bg),
					s.BorderWidth(1),
					s.BorderColor(border),
					s.Cursor(s.CursorPointer),
				).OnClick(func() {
					next := cycleToolDelta(st.Pi.ProjectTools, toolName)
					if len(next) == 0 {
						st.PatchPiSettings(hub, map[string]any{"defaultTools": nil})
						return
					}
					st.PatchPiSettings(hub, map[string]any{"defaultTools": next})
				})
				btn.Children(func() {
					ui.Text(label).Style(s.FontSize(12), s.TextColor(fg), s.FontWeight(500))
				})
			}
		})
	})
}
