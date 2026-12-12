package settings

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func extCodeEditorTheme(t *ui.Theme) *editor.Theme {
	ct := editor.DefaultTheme(t)
	ct.Background = t.Resolve(theme.CodeSurfaceBg)
	return ct
}

func viewExtensionDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, mode string) {
	eui := st.ExtensionsUI
	ui.Column().Key("ext-detail:"+item.Path).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Padding(16, 24, 20, 24),
		s.Gap(14),
	).Children(func() {
		ui.Dynamic(func() {
			eui.DetailRev.Get()
			detail := eui.Detail
			errMsg := item.Error
			if detail != nil && detail.Error != "" {
				errMsg = detail.Error
			}
			loaded := item.Loaded
			if detail != nil {
				loaded = detail.Loaded
			}
			viewExtDetailHeader(ts, item, mode, loaded, errMsg, detail)
			if !item.PiEnabled && mode != "builtin" {
				viewExtBanner("triangle-alert", locales.ExtPiDisabledHint(), theme.WarningSolid, theme.WarningSolid.Alpha(0.10), theme.WarningSolid.Alpha(0.35), false, ts)
			}
			if errMsg != "" {
				viewExtBanner("circle-alert", errMsg, theme.DangerSolid, theme.DangerSubtle, theme.DangerSolid.Alpha(0.35), true, ts)
			}
		})

		ui.Dynamic(func() {
			eui.DetailRev.Get()
			if eui.DetailLoading.Get() {
				ui.Text(locales.SettingsLoading()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				return
			}
			if dErr := eui.DetailError.Get(); dErr != "" {
				viewExtBanner("circle-alert", dErr, theme.DangerSolid, theme.DangerSubtle, theme.DangerSolid.Alpha(0.35), true, ts)
				return
			}
			detail := eui.Detail
			if detail == nil {
				return
			}
			hasConfig := len(detail.Settings) > 0
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				if hasConfig {
					ui.Segmented(eui.ActiveTab, locales.ExtTabConfig(), locales.ExtTabReadme(), locales.ExtTabSource()).Key("ext-tabs:" + item.Path)
				} else {
					ui.Segmented(eui.ActiveTab, locales.ExtTabReadme(), locales.ExtTabSource()).Key("ext-tabs:" + item.Path)
				}
			})

			ui.DynamicOn(eui.ActiveTab.Get, func(tabIdx int) {
				if hasConfig {
					switch tabIdx {
					case 0:
						viewExtConfigTab(ts, st, hub, act, item, detail)
					case 1:
						viewExtReadmeTab(act, detail)
					default:
						viewExtSourceTab(ts, st, hub, act, item, detail)
					}
					return
				}
				if tabIdx == 0 {
					viewExtReadmeTab(act, detail)
					return
				}
				viewExtSourceTab(ts, st, hub, act, item, detail)
			})
		})
	})
}

func viewExtDetailHeader(ts *theme.ThemeState, item gateway.ExtensionItem, mode string, loaded bool, errMsg string, detail *gateway.ExtensionDetailPayload) {
	iconName := "code"
	if mode == "builtin" {
		iconName = "puzzle"
	}
	scopeLabel := locales.ExtScopeGlobal()
	switch mode {
	case "builtin":
		scopeLabel = locales.ExtBuiltinBadge()
	case "inherited":
		scopeLabel = locales.ExtInheritedBadge()
	default:
		if item.Scope == "project" {
			scopeLabel = locales.ExtScopeProject()
		}
	}
	statusLabel, statusFg, statusBg := extStatusStyle(item.Enabled, item.PiEnabled, loaded, errMsg)

	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.NoShrink(true)).Children(func() {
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
			theme.StaticIcon(iconName, 17, s.Palette.Accent)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Text(extDisplayTitle(item)).Style(s.FontSize(15), s.FontWeight(600), s.SingleLine(true))
				extChip(scopeLabel, s.Palette.TextMuted, s.Palette.SurfaceHover, false, ts)
				extChip(statusLabel, statusFg, statusBg, false, ts)
				if detail != nil {
					for _, tool := range detail.Tools {
						extChip("tool: "+tool.Name, theme.Cyan, theme.CyanSubtle, true, ts)
					}
					for _, cmd := range detail.Commands {
						extChip("/"+cmd.Name, theme.Cyan, theme.CyanSubtle, true, ts)
					}
				}
			})
			ui.Text(item.Path).Style(s.Font(ts.MonoFont), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	})
}

func extStatusStyle(enabled, piEnabled, loaded bool, errMsg string) (string, s.Color, s.Color) {
	if errMsg != "" {
		return locales.ExtStatusError(), theme.DangerSolid, theme.DangerSubtle
	}
	if !piEnabled {
		return locales.ExtPiDisabledBadge(), theme.WarningSolid, theme.WarningSolid.Alpha(0.12)
	}
	if !enabled {
		return locales.ExtStatusDisabled(), s.Palette.TextMuted, s.Palette.SurfaceHover
	}
	if loaded {
		return locales.ExtStatusLoaded(), s.Palette.Success, theme.SuccessSubtle
	}
	return locales.ExtStatusUnloaded(), s.Palette.TextMuted, s.Palette.SurfaceHover
}

func extChip(text string, fg, bg s.Color, mono bool, ts *theme.ThemeState) {
	attrs := []s.Attr{
		s.FontSize(11.5),
		s.FontWeight(500),
		s.TextColor(fg),
	}
	if mono && ts != nil {
		attrs = append(attrs, s.Font(ts.MonoFont))
	}
	ui.Box().Style(
		s.Padding(2, 7),
		s.Radius(6),
		s.Background(bg),
		s.NoShrink(true),
	).Children(func() {
		ui.Text(text).Style(attrs...)
	})
}

func viewExtBanner(icon, text string, fg, bg, border s.Color, mono bool, ts *theme.ThemeState) {
	attrs := []s.Attr{s.FontSize(12), s.TextColor(fg), s.Grow(1), s.MinWidth(0)}
	if mono {
		attrs = append(attrs, s.Font(ts.MonoFont))
	}
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(10, 12),
		s.Gap(10),
		s.Align(s.Center),
		s.Radius(9),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.NoShrink(true),
	).Children(func() {
		theme.StaticIcon(icon, 15, fg)
		ui.Text(text).Style(attrs...)
	})
}

func viewExtConfigTab(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) {
	eui := st.ExtensionsUI
	ui.ScrollView().Key("ext-cfg-scroll:"+item.Path).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(4, 2, 16, 2), s.Gap(12)).Children(func() {
			rows := make([]func(), 0, len(detail.Settings))
			for _, field := range detail.Settings {
				f := field
				rows = append(rows, func() {
					showReset := func() bool {
						eui.DetailRev.Get()
						return extIsOverridden(eui.Detail, f.Key)
					}
					onReset := func() {
						patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: nil})
					}
					rowWithReset("ext-cfg:"+item.Path+":"+f.Key, f.Title, f.Description, showReset, onReset, func() {
						viewExtConfigControl(ts, st, hub, act, item, detail, f)
					})
				})
			}
			group(locales.ExtTabConfig(), nil, rows, "")
			if detail.ConfigFile != "" {
				ui.Text(locales.ExtConfigFileHint(detail.ConfigFile)).Style(
					s.Font(ts.MonoFont),
					s.FontSize(11.5),
					s.TextColor(s.Palette.TextMuted),
					s.Padding(0, 4),
				)
			}
		})
	})
}

func viewExtConfigControl(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload, f gateway.ExtensionSettingField) {
	eui := st.ExtensionsUI
	switch f.Type {
	case "boolean":
		en := ui.NewSignal(extConfigBool(detail.Config, f.Key, f.Default))
		ui.Switch(en, "").Key("ext-bool:" + f.Key).Label(f.Title).OnChange(func() {
			patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: en.Peek()})
		})
	case "select":
		cur := extConfigString(detail.Config, f.Key, f.Default)
		labels := make([]string, len(f.Options))
		curLabel := ""
		for i, opt := range f.Options {
			labels[i] = opt.Label
			if opt.Value == cur {
				curLabel = opt.Label
			}
		}
		if curLabel == "" && len(labels) > 0 {
			curLabel = labels[0]
		}
		sel := ui.NewSignal(curLabel)
		ui.Select(sel, labels).Key("ext-sel:" + f.Key).Style(s.MinWidth(210)).OnChange(func() {
			chosen := sel.Peek()
			for _, opt := range f.Options {
				if opt.Label == chosen {
					patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: opt.Value})
					break
				}
			}
		})
	case "model":
		if act.ModelPicker != nil {
			open, filter := eui.modelSignals(item.Path + ":" + f.Key)
			cur := func() gateway.ModelRef {
				eui.DetailRev.Get()
				if eui.Detail == nil {
					return gateway.ModelRef{}
				}
				return parseModelRefSpec(extConfigString(eui.Detail.Config, f.Key, f.Default))
			}
			act.ModelPicker(ModelPickerBinding{
				KeyPrefix: "ext-model-" + f.Key + "-",
				Current:   cur,
				Thinking:  func() string { return "" },
				Levels:    func() []string { return nil },
				Rev:       func() { eui.DetailRev.Get() },
				Open:      open,
				Filter:    filter,
				OnPick: func(ref gateway.ModelRef) {
					val := ""
					if ref.Provider != "" && ref.ID != "" {
						val = ref.Provider + "/" + ref.ID
					}
					patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: val})
				},
				OnThinking: func(string) {},
				Placement:  ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6},
				Trigger: []s.Attr{
					s.Padding(5, 10),
					s.Radius(7),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.Background),
					s.Hover(s.Background(theme.HoverBg)),
				},
				TitleSize:   13,
				TitleWeight: s.Regular,
			})
			return
		}
		ui.Text(locales.ExtConfigFollowSession()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
	case "number":
		sig := eui.draftFor(f.Key, extConfigString(detail.Config, f.Key, f.Default))
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.TextInput(sig).Placeholder(f.Placeholder).Key("ext-num:"+f.Key).Style(s.Width(130), s.Font(ts.MonoFont), s.FontSize(12.5))
			theme.SecondaryButton(locales.CommonSave()).Key("ext-num-save:" + f.Key).OnClick(func() {
				v, err := strconv.ParseFloat(strings.TrimSpace(sig.Peek()), 64)
				if err != nil {
					st.Toast("settings-ext-cfg", "error", err.Error(), "")
					return
				}
				patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: v})
			})
		})
	default:
		sig := eui.draftFor(f.Key, extConfigString(detail.Config, f.Key, f.Default))
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.TextInput(sig).Placeholder(f.Placeholder).Key("ext-str:"+f.Key).Style(s.Width(210), s.FontSize(12.5))
			theme.SecondaryButton(locales.CommonSave()).Key("ext-str-save:" + f.Key).OnClick(func() {
				patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: sig.Peek()})
			})
		})
	}
}

func viewExtReadmeTab(act Actions, detail *gateway.ExtensionDetailPayload) {
	ui.ScrollView().Key("ext-readme-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 4, 20, 4)).Children(func() {
			if strings.TrimSpace(detail.Readme) == "" {
				ui.Text(locales.ExtNoReadme()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Padding(12, 0))
				return
			}
			opts := markdown.Options{
				OnLink: func(dest string) {
					if act.OpenExternal != nil {
						act.OpenExternal(dest)
					}
				},
			}
			markdown.View(detail.Readme, &opts)
		})
	})
}

func viewExtSourceTab(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) {
	eui := st.ExtensionsUI
	if len(detail.Files) == 0 {
		ui.Text(locales.ExtNoFiles()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Padding(12, 0))
		return
	}
	roots := buildExtFileTree(detail.Files)
	ui.Box().Key("ext-source-box:"+item.Path).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Radius(10),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Split(
			eui.TreeWidth,
			func() { viewExtFileTree(ts, st, hub, item.Path, roots) },
			func() { viewExtFileReader(ts, st, act, item, detail) },
		).Limits(ui.SplitLimits{
			FirstMin:  150,
			FirstMax:  320,
			SecondMin: 280,
		}).Reset(210).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func viewExtFileTree(ts *theme.ThemeState, st *State, hub *session.Hub, extPath string, roots []*extFileNode) {
	eui := st.ExtensionsUI
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(theme.SidebarBg),
	).Children(func() {
		tree := ui.Tree(
			func() []*extFileNode { return roots },
			func(n *extFileNode) string { return n.Path },
			func(n *extFileNode) []*extFileNode {
				if !n.IsDir {
					return nil
				}
				return n.Children
			},
			func(n *extFileNode, r ui.TreeRow) {
				node := n
				ui.Row().Style(
					s.Width(s.Fill),
					s.Height(func() s.Length { return s.Px(ts.FontPx(24)) }),
					s.Gap(func() float32 { return ts.FontPx(5) }),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
				).OnClick(func() {
					if node.IsDir {
						r.Toggle()
						return
					}
					loadExtensionFile(st, hub, extPath, node.Path)
				}).Children(func() {
					ui.DynamicOn(ts.UISize.Get, func(size float32) {
						arrow := theme.ScalePx(size, 12)
						ui.Box().Style(s.Width(theme.ScalePx(size, 2)+float32(r.Depth())*theme.ScalePx(size, 15)), s.NoShrink(true))
						if node.IsDir {
							theme.StaticIcon("chevron-right", arrow, s.Palette.TextMuted).Style(
								s.Dynamic(func() s.Attr {
									if r.Expanded() {
										return s.Rotate(90)
									}
									return s.Rotate(0)
								}),
							)
							theme.FolderIcon(r.Expanded, theme.ScalePx(size, 15))
							return
						}
						ui.Box().Style(s.Width(arrow), s.NoShrink(true))
						theme.FileIcon(node.Path, false, theme.ScalePx(size, 15))
					})
					ui.Text(node.Name).Style(
						s.FontSize(func() float32 { return ts.FontPx(12) }),
						s.TextColor(s.Palette.Text),
						s.MaxLines(1),
						s.Grow(1),
						s.MinWidth(0),
					)
				})
			},
		)
		tree.Expanded(eui.TreeExpanded.Peek())
		tree.Prefix(func(ui.TreeRow) {})
		tree.Select(eui.SelectedFile)
		tree.SelectionColor(theme.SelectedBg)
		tree.Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(4))
		tree.OnActivate(func(n *extFileNode) {
			if !n.IsDir {
				loadExtensionFile(st, hub, extPath, n.Path)
			}
		})
	})
}

func viewExtFileReader(ts *theme.ThemeState, st *State, act Actions, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) {
	eui := st.ExtensionsUI
	c := ui.Current()
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(36),
			s.Padding(0, 8, 0, 12),
			s.Gap(6),
			s.Align(s.Center),
			s.BorderColor(theme.BorderSubtle),
			s.BorderWidth(0, 0, 1, 0),
			s.NoShrink(true),
		).Children(func() {
			ui.Dynamic(func() {
				relPath := eui.SelectedFile.Get()
				if relPath == "" {
					ui.Spacer()
					return
				}
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
					theme.FileIcon(relPath, false, ts.FontPx(14))
					ui.Text(relPath).Style(
						s.Font(ts.MonoFont),
						s.FontSize(func() float32 { return ts.FontPx(12) }),
						s.TextColor(s.Palette.Text),
						s.MaxLines(1),
						s.MinWidth(0),
					)
				})
			})
			ui.Toolbar(func() {
				ui.Dynamic(func() {
					relPath := eui.SelectedFile.Get()
					if relPath == "" {
						return
					}
					if isExtMarkdownPath(relPath) {
						theme.IconButtonFunc(func() string {
							if eui.FileMdSource.Get() {
								return "eye"
							}
							return "code"
						}, func() string {
							if eui.FileMdSource.Get() {
								return locales.WorkspaceFilePreview()
							}
							return locales.WorkspaceFileSource()
						}, nil).Key("ext-md-toggle").OnClick(func() {
							eui.FileMdSource.Set(!eui.FileMdSource.Peek())
						})
					}
					if act.CopyText != nil {
						theme.CopyIconButton(func() {
							act.CopyText(extResolveDiskFile(item, detail, relPath))
						}).Key("ext-copy-file")
					}
					if act.OpenPath != nil {
						openBtn := ui.ButtonBase().Key("ext-open-file").Label(locales.ExtOpenInEditor()).Tooltip(locales.ExtOpenInEditor()).Style(
							s.Width(28),
							s.Height(28),
							s.Radius(7),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.Cursor(s.CursorPointer),
							s.NoShrink(true),
							s.Hover(s.Background(theme.HoverBg)),
						).OnClick(func() {
							act.OpenPath(extResolveDiskFile(item, detail, relPath))
						})
						openBtn.Children(func() {
							theme.StaticIconFor(openBtn, "external-link", 15, s.Palette.TextMuted, s.Palette.Text)
						})
					}
				})
			}).Label(locales.ExtTabSource()).Style(s.Gap(2), s.Padding(0), s.NoShrink(true))
		})

		ui.Dynamic(func() {
			relPath := eui.SelectedFile.Get()
			if relPath == "" {
				return
			}
			if eui.FileLoading.Get() {
				ui.Box().Style(s.Grow(1), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
					ui.Text(locales.SettingsLoading()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			if errText := eui.FileError.Get(); errText != "" {
				ui.Box().Style(s.Padding(16)).Children(func() {
					ui.Text(errText).Style(s.FontSize(12.5), s.TextColor(theme.DangerSolid))
				})
				return
			}
			resp := eui.FileContent.Get()
			if resp == nil {
				return
			}
			if resp.Binary {
				ui.Box().Style(s.Padding(16)).Children(func() {
					ui.Text(locales.WorkspaceDiffBinary()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			if resp.TooLarge {
				ui.Box().Style(s.Padding(16)).Children(func() {
					ui.Text(locales.WorkspaceDiffTooLarge()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			if isExtMarkdownPath(relPath) && !eui.FileMdSource.Get() {
				opts := markdown.Options{
					OnLink: func(dest string) {
						if act.OpenExternal != nil {
							act.OpenExternal(dest)
						}
					},
				}
				ui.ScrollView().Key("ext-file-md:"+relPath).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Padding(14, 18)).Children(func() {
						markdown.View(resp.Content, &opts)
					})
				})
				return
			}
			font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
			edTheme := extCodeEditorTheme(c.Theme())
			ed := eui.editorState(relPath, resp.Content, font, edTheme, c.Theme().Dark)
			editor.View(ed).Key("ext-ed:"+relPath).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		})
	})
}
