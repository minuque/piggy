package app

import (
	"encoding/base64"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const maxProjectIconRawBytes = 96 * 1024

func projectIconDesc(ic gateway.ProjectIcon, ok bool) string {
	if !ok {
		return locales.ProjectIconDefault()
	}
	switch ic.Kind {
	case "glyph":
		return locales.ProjectIconGlyph()
	case "emoji":
		return locales.ProjectIconEmoji()
	case "image":
		return locales.ProjectIconImage()
	default:
		return locales.ProjectIconDefault()
	}
}

func saveProjectIcon(st *State, hub *session.Hub, act Actions, cwd string, icon *gateway.ProjectIcon) {
	nextIcons := session.WithProjectIcon(st.Prefs, cwd, icon)
	st.Prefs.ProjectIcons = nextIcons
	st.PrefsSig.Set(st.Prefs)
	st.PrefsRev.Update(func(v uint64) uint64 { return v + 1 })
	hub.Prefs.ProjectIcons = nextIcons
	if act.OnSidebarPref != nil {
		act.OnSidebarPref()
	}
	st.PatchPreferences(hub, map[string]any{"projectIcons": nextIcons})
}

func mimeForIconExt(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	default:
		return ""
	}
}

func viewProjects(st *State, hub *session.Hub, act Actions) {
	empty := func() bool {
		st.DataRev.Get()
		st.PrefsRev.Get()
		return strings.TrimSpace(st.ScopeCwd.Get()) == "" && len(shared.ProjectsList(hub, act)) == 0
	}
	ui.Show(empty, func() {
		viewProjectsEmpty(act)
	}, func() {
		shared.ScrollPane("settings-scroll:projects", func() {
			ui.Dynamic(func() {
				st.DataRev.Get()
				st.PrefsRev.Get()
				cwd := strings.TrimSpace(st.ScopeCwd.Get())
				if cwd == "" {
					viewProjectDirectoryList(st, hub, act, shared.ProjectsList(hub, act))
					return
				}
				viewProjectDetail(st, hub, act, cwd)
			})
		})
	})
}

func viewProjectsEmpty(act Actions) {
	var addAct *kit.EmptyAction
	if act.PickDirectory != nil {
		addAct = &kit.EmptyAction{
			Label:   locales.SidebarAddProject(),
			Key:     "projects-empty-add",
			OnClick: act.PickDirectory,
		}
	}
	kit.EmptyState(kit.EmptyStateSpec{
		Key:         "projects-empty",
		Size:        kit.EmptyPage,
		Kind:        kit.EmptyFirstUse,
		Icon:        "folders",
		Title:       locales.ProjectsEmpty(),
		Description: locales.EmptyProjectsDesc(),
		Primary:     addAct,
	})
}

func viewProjectDirectoryList(st *State, hub *session.Hub, act Actions, items []session.ProjectItem) {
	rows := make([]func(), 0, len(items))
	for _, proj := range items {
		p := proj
		rows = append(rows, func() {
			isPinned := session.IsPinnedProject(st.PrefsSig.Peek(), p.Cwd)
			hovered := ui.NewSignal(false)
			r := ui.Row().Key("proj-list:"+p.Cwd).Style(
				s.Width(s.Fill),
				s.Padding(theme.Space2, theme.Space4, theme.Space2, theme.Space4),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Hover(s.Background(theme.HoverBg)),
			).OnHover(hovered.Set)
			r.Children(func() {
				pick := ui.Row().Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Padding(theme.SpaceHalf, 0),
					s.Gap(theme.Space3),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
				).OnClick(func() {
					st.SelectScope(hub, p.Cwd)
				})
				pick.Children(func() {
					theme.ProjectIcon(shared.ProjectIconSpec(st.Host, p.Cwd), false, theme.IconMD).Style(theme.TextIcon(theme.TextLG))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
						kit.CutTip(ui.Text(p.Name).Style(theme.Text(theme.TextLG), s.FontWeight(500), s.MaxLines(1)))
						kit.MiddleText(p.Cwd, kit.PathTail(p.Cwd), func() s.Attr { return theme.TextNow(theme.TextSM) }, s.TextColor(s.Palette.TextMuted))
					})
				})
				ui.Show(func() bool { return isPinned || hovered.Get() }, func() {
					shared.ProjectPinButton("proj-list-pin:"+p.Cwd, p.Name, isPinned, func() {
						shared.TogglePinnedProject(st.Host, hub, act, p.Cwd)
					})
				})
				if act.DeleteProject != nil {
					ui.Show(hovered.Get, func() {
						delLbl := locales.ProjectDeleteFor(p.Name)
						delBtn := ui.ButtonBase().Key("proj-list-delete:"+p.Cwd).Label(delLbl).Tooltip(delLbl).Style(
							s.Width(theme.ControlMD),
							s.Height(theme.ControlMD),
							s.Radius(theme.RadiusSM),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.Cursor(s.CursorPointer),
							s.NoShrink(true),
							s.Hover(s.Background(theme.DangerSolid)),
						).OnClick(func() {
							st.RequestDeleteProject(p.Cwd)
						})
						delBtn.Children(func() {
							theme.DangerGlyphFor(delBtn, "trash", theme.IconMD)
						})
					})
				}
				theme.StaticIcon("chevron-right", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
			})
		})
	}
	shared.Group(locales.ProjectsPickPrompt(), nil, rows, locales.ProjectsEmpty())
}

func viewProjectDetail(st *State, hub *session.Hub, act Actions, cwd string) {
	curIcon, hasIcon := session.ProjectIconFor(st.PrefsSig.Peek(), cwd)
	var chooseBtn ui.Element

	shared.Group(locales.ProjectAppearance(), nil, []func(){
		func() {
			shared.RowWithReset("row-proj-icon", locales.ProjectIcon(), projectIconDesc(curIcon, hasIcon),
				func() bool { return hasIcon },
				func() {
					st.IconPopOpen.Set(false)
					saveProjectIcon(st, hub, act, cwd, nil)
				},
				func() {
					ui.Row().Style(
						s.Width(theme.ControlMD),
						s.Height(theme.ControlMD),
						s.Radius(theme.RadiusSM),
						s.Background(s.Palette.Background),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.Justify(s.Center),
						s.Align(s.Center),
					).Children(func() {
						theme.ProjectIcon(shared.ProjectIconSpec(st.Host, cwd), false, theme.IconLG)
					})
					chooseBtn = kit.SecondaryButton(locales.ProjectIconChoose()).Key("proj-icon-choose").OnClick(func() {
						if curIcon.Kind == "emoji" {
							st.IconPopTab.Set(1)
						} else {
							st.IconPopTab.Set(0)
						}
						st.IconPopOpen.Set(!st.IconPopOpen.Peek())
					})
					if act.PickImageFile != nil {
						kit.SecondaryButton(locales.ProjectIconChooseFile()).Key("proj-icon-file").OnClick(func() {
							st.IconPopOpen.Set(false)
							go func() {
								path, err := act.PickImageFile()
								if err != nil || strings.TrimSpace(path) == "" {
									return
								}
								mime := mimeForIconExt(path)
								data, readErr := os.ReadFile(path)
								hub.RunUI(func() {
									if mime == "" || readErr != nil || len(data) == 0 || len(data) > maxProjectIconRawBytes {
										st.Toast("settings-proj-icon", "error", locales.ProjectIconInvalidImage(), "")
										return
									}
									dataURL := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
									saveProjectIcon(st, hub, act, cwd, &gateway.ProjectIcon{
										Kind:    "image",
										DataURL: dataURL,
									})
								})
							}()
						})
					}
				},
			)
		},
		func() {
			pinSig := ui.NewSignal(session.IsPinnedProject(st.PrefsSig.Peek(), cwd))
			shared.Row("row-proj-pin", locales.ProjectPin(), locales.ProjectPinDesc(), func() {
				ui.Switch(pinSig, "").Key("proj-pin-switch").Label(locales.ProjectPin()).OnChange(func() {
					shared.TogglePinnedProject(st.Host, hub, act, cwd)
				})
			})
		},
		func() {
			shared.Row("row-proj-dir", locales.ProjectDirectory(), cwd, func() {
				if act.CopyText != nil {
					kit.SecondaryButton(locales.CommonCopy()).Key("proj-copy-cwd").OnClick(func() {
						act.CopyText(cwd)
						st.Toast("settings-copy", "success", locales.PathCopied(), "")
					})
				}
			})
		},
	}, "")

	ui.PopoverBase(chooseBtn, st.IconPopOpen, func(panel ui.Element) {
		panel.Style(
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideBottom),
			s.Overflow(s.Clip),
		)
		viewIconPickerPopover(st, hub, act, cwd)
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})

	viewProjectPiOverrides(st, hub, act, true)
	viewProjectInstructions(st, hub, cwd)
	if act.DeleteProject != nil {
		shared.Group(locales.ProjectDangerZone(), nil, []func(){
			func() {
				shared.Row("row-proj-delete", locales.ProjectDelete(), locales.ProjectDeleteDesc(), func() {
					kit.DangerButton(locales.ProjectDeleteAction()).Key("proj-detail-delete").OnClick(func() {
						st.RequestDeleteProject(cwd)
					})
				})
			},
		}, "")
	}
}

func ViewProjectDeleteConfirm(st *State, hub *session.Hub, act Actions) {
	kit.DangerConfirm(
		st.DeleteConfirmOpen,
		func() string {
			return locales.ProjectDeleteConfirmTitle(session.ProjectName(st.PendingDeleteProject.Get()))
		},
		func() string {
			cwd := st.PendingDeleteProject.Get()
			name := session.ProjectName(cwd)
			if hub != nil {
				if n := hub.ProjectSessionCount(cwd); n > 0 {
					return locales.ProjectDeleteConfirmSessions(strconv.Itoa(n), name)
				}
			}
			return locales.ProjectDeleteConfirmEmpty(name)
		},
		locales.CommonCancel(), func() {
			st.PendingDeleteProject.Set("")
		},
		locales.ProjectDeleteAction(),
		func() {
			cwd := st.PendingDeleteProject.Peek()
			st.PendingDeleteProject.Set("")
			if cwd != "" && act.DeleteProject != nil {
				act.DeleteProject(cwd)
			}
		},
	)
}

func viewIconPickerPopover(st *State, hub *session.Hub, act Actions, cwd string) {
	ui.Column().Style(s.Width(316), s.Padding(theme.Space3), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Segmented(st.IconPopTab, locales.ProjectIconTabGlyph(), locales.ProjectIconTabEmoji()).Key("proj-icon-tab")
			ui.Spacer()
			kit.SecondaryButton(locales.CommonResetDefault()).Key("proj-icon-reset").Style(s.Padding(theme.Space1, theme.Space2), theme.Text(theme.TextSM)).OnClick(func() {
				st.IconPopOpen.Set(false)
				saveProjectIcon(st, hub, act, cwd, nil)
			})
		})
		ui.Dynamic(func() {
			st.PrefsRev.Get()
			tab := st.IconPopTab.Get()
			cur, _ := session.ProjectIconFor(st.PrefsSig.Peek(), cwd)
			activeColor := theme.ProjectIconColors[0]
			if cur.Kind == "glyph" && cur.Color != "" {
				activeColor = cur.Color
			}
			if tab == 0 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					for _, hex := range theme.ProjectIconColors {
						colHex := hex
						selected := strings.EqualFold(activeColor, colHex)
						sw := ui.ButtonBase().Key("icon-color:"+colHex).Label(colHex).Style(
							s.Width(20),
							s.Height(20),
							s.Radius(theme.RadiusLG),
							s.Background(s.Hex(colHex)),
							s.BorderWidth(func() float32 {
								if selected {
									return 2
								}
								return 0
							}),
							s.BorderColor(s.Palette.Text),
							s.Cursor(s.CursorPointer),
						).OnClick(func() {
							glyph := theme.ProjectGlyphOrder[0]
							if cur.Kind == "glyph" && cur.Glyph != "" {
								glyph = cur.Glyph
							}
							saveProjectIcon(st, hub, act, cwd, &gateway.ProjectIcon{
								Kind:  "glyph",
								Glyph: glyph,
								Color: colHex,
							})
						})
						_ = sw
					}
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Wrap(true)).Children(func() {
					for _, name := range theme.ProjectGlyphOrder {
						gName := name
						selected := cur.Kind == "glyph" && cur.Glyph == gName
						cell := ui.ButtonBase().Key("icon-glyph:"+gName).Label(gName).Style(
							s.Width(theme.ControlLG),
							s.Height(theme.ControlLG),
							s.Radius(theme.RadiusSM),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.Cursor(s.CursorPointer),
							s.BorderWidth(1),
							s.BorderColor(func() s.Color {
								if selected {
									return s.Palette.Accent
								}
								return s.Palette.Border
							}),
							s.Background(func() s.Color {
								if selected {
									return theme.SelectedBg
								}
								return s.Palette.Background
							}),
							s.Hover(s.Background(theme.HoverBg)),
						).OnClick(func() {
							saveProjectIcon(st, hub, act, cwd, &gateway.ProjectIcon{
								Kind:  "glyph",
								Glyph: gName,
								Color: activeColor,
							})
						})
						cell.Children(func() {
							theme.ProjectGlyph(gName, theme.IconLG, s.Hex(activeColor))
						})
					}
				})
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Wrap(true)).Children(func() {
				for _, emoji := range theme.ProjectIconEmojis {
					em := emoji
					selected := cur.Kind == "emoji" && cur.Emoji == em
					cell := ui.ButtonBase().Key("icon-emoji:"+em).Label(em).Style(
						s.Width(theme.ControlLG),
						s.Height(theme.ControlLG),
						s.Radius(theme.RadiusSM),
						s.Justify(s.Center),
						s.Align(s.Center),
						s.Cursor(s.CursorPointer),
						s.BorderWidth(1),
						s.BorderColor(func() s.Color {
							if selected {
								return s.Palette.Accent
							}
							return s.Palette.Border
						}),
						s.Background(func() s.Color {
							if selected {
								return theme.SelectedBg
							}
							return s.Palette.Background
						}),
						s.Hover(s.Background(theme.HoverBg)),
					).OnClick(func() {
						saveProjectIcon(st, hub, act, cwd, &gateway.ProjectIcon{
							Kind:  "emoji",
							Emoji: em,
						})
					})
					cell.Children(func() {
						ui.Text(em).Style(theme.Text(theme.TextXL))
					})
				}
			})
		})
	})
}

func viewProjectInstructions(st *State, hub *session.Hub, cwd string) {
	rows := make([]func(), 0, len(st.ProjectInstructions))
	for _, file := range st.ProjectInstructions {
		f := file
		sig, ok := st.InstructionDrafts[f.ID]
		if !ok {
			sig = ui.NewSignal(f.Content)
			st.InstructionDrafts[f.ID] = sig
		}
		rows = append(rows, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space2)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					ui.Text(f.Name).Style(theme.Text(theme.TextLG), s.FontWeight(500))
					badge := locales.ProjectFileMissing()
					badgeCol := s.Palette.TextMuted
					if f.Exists {
						badge = locales.ProjectFileActive()
						badgeCol = s.Palette.Success
					}
					ui.Text(badge).Style(theme.Text(theme.TextSM), s.TextColor(badgeCol), s.FontWeight(500))
					ui.Spacer()
					kit.SecondaryButton(locales.CommonSave()).Key("proj-instr-save:" + f.ID).OnClick(func() {
						st.SaveProjectInstruction(hub, cwd, f.ID, sig.Peek())
					})
				})
				ui.TextArea(sig).
					Placeholder(locales.ProjectInstructionsPlaceholder()).
					Key("proj-instr:"+f.ID).
					Style(s.Width(s.Fill), s.MinHeight(86))
			})
		})
	}
	shared.Group(locales.ProjectInstructions(), nil, rows, "")
}
