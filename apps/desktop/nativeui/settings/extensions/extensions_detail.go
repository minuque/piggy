package extensions

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"path/filepath"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewExtensionDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem) {
	eui := st.ExtensionsUI
	ui.Column().Key("ext-detail:"+item.Path).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Padding(theme.Space4, 0, theme.Space5, theme.Space6),
		s.Gap(theme.Space3),
	).Children(func() {
		ui.Dynamic(func() {
			eui.DetailRev.Get()
			detail := eui.Detail
			errMsg := item.Error
			if detail != nil && detail.Error != "" {
				errMsg = detail.Error
			}
			loaded := item.Loaded
			diags := item.Diagnostics
			if detail != nil {
				loaded = detail.Loaded
				if len(detail.Diagnostics) > 0 {
					diags = detail.Diagnostics
				}
			}
			subtitle := item.Path
			if detail != nil && detail.ConfigFile != "" {
				subtitle = detail.ConfigFile
			}
			viewExtDetailHeader(ts, item, loaded, errMsg, subtitle)
			if errMsg != "" {
				viewExtBanner("circle-alert", errMsg, theme.DangerSolid, theme.DangerSubtle, theme.DangerSolid.Alpha(0.35), true, ts)
			}
			if len(diags) > 0 {
				ui.Text(locales.ExtDiagIgnored(extDiagSummary(diags))).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Padding(0, theme.Space6, 0, 0))
			}
		})

		ui.Dynamic(func() {
			eui.DetailRev.Get()
			if eui.DetailLoading.Get() {
				kit.Skeleton(kit.SkeletonSettings)
				return
			}
			if dErr := eui.DetailError.Get(); dErr != "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "ext-detail-failed",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFailed,
					Icon:        "circle-alert",
					Title:       locales.EmptyDetailFailedTitle(),
					Description: kit.FriendlyErrorDesc(dErr, locales.EmptyDetailFailedDesc()),
					Detail:      dErr,
					DetailLabel: locales.EmptyDetails(),
					Primary: &kit.EmptyAction{
						Label:   locales.CommonRetry(),
						Key:     "ext-detail-retry",
						Retry:   true,
						Busy:    eui.DetailLoading.Get,
						OnClick: func() { openExtensionDetail(st, hub, item) },
					},
				})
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

func viewExtDetailHeader(ts *theme.ThemeState, item gateway.ExtensionItem, loaded bool, errMsg string, subtitle string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		shared.IconBox(extIconName(item), 38, 18, 9)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
				kit.CutTip(ui.Text(extDisplayTitle(item)).Style(theme.Text(theme.TextXL), s.FontWeight(600), s.SingleLine(true)))
				extStateChips(ts, item, errMsg)
				if errMsg == "" {
					statusLabel, statusFg, statusBg := extStatusStyle(item.Enabled, loaded)
					shared.Chip(statusLabel, statusFg, statusBg, false, ts)
				}
			})
			kit.CutTip(ui.Text(subtitle).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
		})
	})
}

func extStatusStyle(enabled, loaded bool) (string, s.Color, s.Color) {
	if !enabled {
		return locales.ExtStatusDisabled(), s.Palette.TextMuted, s.Palette.SurfaceHover
	}
	if loaded {
		return locales.ExtStatusLoaded(), s.Palette.Success, theme.SuccessSubtle
	}
	return locales.ExtStatusUnloaded(), s.Palette.TextMuted, s.Palette.SurfaceHover
}

func viewExtBanner(icon, text string, fg, bg, border s.Color, mono bool, ts *theme.ThemeState) {
	attrs := []s.Attr{theme.Text(theme.TextSM), s.TextColor(fg), s.Grow(1), s.MinWidth(0)}
	if mono {
		attrs = append(attrs, s.Font(ts.MonoFont))
	}
	ui.Row().Style(
		s.Width(s.Fill),
		s.Margin(0, theme.Space6, 0, 0),
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusMD),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.NoShrink(true),
	).Children(func() {
		theme.StaticIcon(icon, 16, fg)
		ui.Text(text).Style(attrs...)
	})
}

func viewExtConfigTab(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) {
	eui := st.ExtensionsUI
	ui.ScrollView().Key("ext-cfg-scroll:"+item.Path).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space6, theme.Space4, theme.SpaceHalf), s.Gap(theme.Space3)).Children(func() {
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
					shared.RowWithReset("ext-cfg:"+item.Path+":"+f.Key, f.Title, f.Description, showReset, onReset, func() {
						viewExtConfigControl(ts, st, hub, act, item, detail, f)
					})
				})
			}
			shared.Group(locales.ExtTabConfig(), nil, rows, "")
		})
	})
}

const extControlWidth = 240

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
		ui.Select(sel, labels).Key("ext-sel:" + f.Key).Style(s.Width(extControlWidth)).OnChange(func() {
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
				if ref := parseModelRefSpec(extConfigString(eui.Detail.Config, f.Key, f.Default)); ref.ID != "" {
					return ref
				}
				return hub.DefaultModel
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
					s.Width(extControlWidth),
					s.Padding(theme.Space1, theme.Space3),
					s.Radius(theme.RadiusSM),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.Background),
					s.Hover(s.Background(theme.HoverBg)),
				},
				TitleSize:   theme.TextMD,
				TitleWeight: s.Regular,
			})
			return
		}
		ui.Text(locales.ExtConfigFollowSession()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
	case "number":
		sig := eui.draftFor(f.Key, extConfigString(detail.Config, f.Key, f.Default))
		ui.Row().Style(s.Width(extControlWidth), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			ui.TextInput(sig).Placeholder(f.Placeholder).Key("ext-num:"+f.Key).Style(s.Grow(1), s.MinWidth(0), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
			kit.SecondaryButton(locales.CommonSave()).Key("ext-num-save:" + f.Key).OnClick(func() {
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
		ui.Row().Style(s.Width(extControlWidth), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			ui.TextInput(sig).Placeholder(f.Placeholder).Key("ext-str:"+f.Key).Style(s.Grow(1), s.MinWidth(0), theme.Text(theme.TextMD))
			kit.SecondaryButton(locales.CommonSave()).Key("ext-str-save:" + f.Key).OnClick(func() {
				patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: sig.Peek()})
			})
		})
	}
}

func viewExtReadmeTab(act Actions, detail *gateway.ExtensionDetailPayload) {
	if strings.TrimSpace(detail.Readme) == "" {
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         "ext-no-readme",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFirstUse,
			Icon:        "file-text",
			Title:       locales.ExtNoReadme(),
			Description: locales.EmptyExtReadmeDesc(),
		})
		return
	}
	ui.ScrollView().Key("ext-readme-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space6, theme.Space5, theme.Space1)).Children(func() {
			opts := markdown.Options{
				CodeBlock: theme.MarkdownCodeBlock,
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
		var openAct *kit.EmptyAction
		if act.OpenPath != nil {
			target := filepath.Dir(item.Path)
			openAct = &kit.EmptyAction{
				Label:   locales.ExtOpenLocation(),
				Key:     "ext-no-files-open",
				OnClick: func() { act.OpenPath(target) },
			}
		}
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         "ext-no-files",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFirstUse,
			Icon:        "file-code",
			Title:       locales.ExtNoFiles(),
			Description: locales.EmptyExtFilesDesc(),
			Secondary:   openAct,
		})
		return
	}
	roots := buildExtFileTree(detail.Files)
	ui.Box().Key("ext-source-box:"+item.Path).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Margin(0, theme.Space6, 0, 0),
		s.Radius(theme.RadiusLG),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Split(
			eui.TreeWidth,
			func() { viewExtFileTree(ts, st, hub, item.Path, roots) },
			func() { viewExtFileReader(ts, st, hub, act, item, detail) },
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
					s.Height(func() s.Length { return s.Px(ts.FontPx(theme.ControlSM)) }),
					s.Gap(func() float32 { return ts.FontPx(theme.Space1) }),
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
						arrow := theme.IconTier(theme.ScalePx(size, 12))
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
					kit.CutTip(ui.Text(node.Name).Style(
						theme.Text(theme.TextSM),
						s.TextColor(s.Palette.Text),
						s.MaxLines(1),
						s.Grow(1),
						s.MinWidth(0),
					))
				})
			},
		)
		tree.Expanded(eui.TreeExpanded.Peek())
		tree.Prefix(func(ui.TreeRow) {})
		tree.Select(eui.SelectedFile)
		tree.SelectionColor(theme.SelectedBg)
		tree.Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.Space1))
		tree.OnActivate(func(n *extFileNode) {
			if !n.IsDir {
				loadExtensionFile(st, hub, extPath, n.Path)
			}
		})
	})
}

func viewExtFileReader(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) {
	eui := st.ExtensionsUI
	c := ui.Current()
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(theme.ControlXL),
			s.Padding(0, theme.Space2, 0, theme.Space3),
			s.Gap(theme.Space2),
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
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					theme.FileIcon(relPath, false, ts.FontPx(14))
					kit.CutTip(ui.Text(relPath).Style(
						s.Font(ts.MonoFont),
						theme.Text(theme.TextSM),
						s.TextColor(s.Palette.Text),
						s.MaxLines(1),
						s.MinWidth(0),
					))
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
							s.Width(theme.ControlMD),
							s.Height(theme.ControlMD),
							s.Radius(theme.RadiusSM),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.Cursor(s.CursorPointer),
							s.NoShrink(true),
							s.Hover(s.Background(theme.HoverBg)),
						).OnClick(func() {
							act.OpenPath(extResolveDiskFile(item, detail, relPath))
						})
						openBtn.Children(func() {
							theme.StaticIconFor(openBtn, "external-link", 16, s.Palette.TextMuted, s.Palette.Text)
						})
					}
				})
			}).Label(locales.ExtTabSource()).Style(s.Gap(theme.SpaceHalf), s.Padding(0), s.NoShrink(true))
		})

		ui.Dynamic(func() {
			relPath := eui.SelectedFile.Get()
			if relPath == "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Icon:        "file-code",
					Title:       locales.EmptyExtNoFileSelected(),
					Description: locales.EmptyExtNoFileSelectedDesc(),
				})
				return
			}
			if eui.FileLoading.Get() {
				kit.Skeleton(kit.SkeletonCode)
				return
			}
			if errText := eui.FileError.Get(); errText != "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFailed,
					Icon:        "circle-alert",
					Title:       locales.EmptyFileReadFailedTitle(),
					Description: kit.FriendlyErrorDesc(errText, locales.EmptyFileReadFailedDesc()),
					Detail:      errText,
					DetailLabel: locales.EmptyDetails(),
					Primary: &kit.EmptyAction{
						Label:   locales.CommonRetry(),
						Retry:   true,
						Busy:    eui.FileLoading.Get,
						OnClick: func() { loadExtensionFile(st, hub, item.Path, relPath) },
					},
				})
				return
			}
			resp := eui.FileContent.Get()
			if resp == nil {
				return
			}
			if resp.Binary || resp.TooLarge {
				title := locales.WorkspaceDiffBinary()
				if resp.TooLarge {
					title = locales.WorkspaceDiffTooLarge()
				}
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Icon:        "file-code",
					Title:       title,
					Description: locales.EmptyFilePreviewUnsupportedDesc(),
				})
				return
			}
			if isExtMarkdownPath(relPath) && !eui.FileMdSource.Get() {
				opts := markdown.Options{
					CodeBlock: theme.MarkdownCodeBlock,
					OnLink: func(dest string) {
						if act.OpenExternal != nil {
							act.OpenExternal(dest)
						}
					},
				}
				ui.ScrollView().Key("ext-file-md:"+relPath).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4)).Children(func() {
						markdown.View(resp.Content, &opts)
					})
				})
				return
			}
			font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
			edTheme := shared.CodeEditorTheme(c.Theme())
			ed := eui.editorState(relPath, resp.Content, font, edTheme, c.Theme().Dark)
			editor.View(ed).Key("ext-ed:"+relPath).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		})
	})
}
