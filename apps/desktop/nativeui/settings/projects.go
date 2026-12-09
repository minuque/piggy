package settings

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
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

func togglePinnedProject(st *State, hub *session.Hub, act Actions, cwd string) {
	next := session.WithToggledPinnedProject(st.Prefs, cwd)
	st.Prefs.PinnedProjects = next
	st.PrefsSig.Set(st.Prefs)
	st.PrefsRev.Update(func(v uint64) uint64 { return v + 1 })
	hub.Prefs.PinnedProjects = next
	if act.OnSidebarPref != nil {
		act.OnSidebarPref()
	}
	st.PatchPreferences(hub, map[string]any{"pinnedProjects": next})
}

func viewProjectPinButton(key, name string, pinned bool, onClick func()) {
	lbl := locales.SidebarPinProject(name)
	col := s.Palette.TextMuted
	if pinned {
		lbl = locales.SidebarUnpinProject(name)
		col = s.Palette.Accent
	}
	hovered := ui.NewSignal(false)
	btn := ui.ButtonBase().Key(key).Label(lbl).Tooltip(lbl).Style(
		s.Width(26),
		s.Height(26),
		s.Radius(6),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(s.Palette.Border)),
	).OnHover(hovered.Set).OnClick(onClick)
	btn.Children(func() {
		ui.Show(func() bool { return pinned && hovered.Get() }, func() {
			theme.StaticIcon("pin-off", 13.5, s.Palette.Text)
		}, func() {
			theme.StaticIconFor(btn, "pin", 13.5, col, s.Palette.Text)
		})
	})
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
	ui.Dynamic(func() {
		st.DataRev.Get()
		st.PrefsRev.Get()
		cwd := strings.TrimSpace(st.ScopeCwd.Get())
		if cwd == "" {
			viewProjectDirectoryList(st, hub, act)
			return
		}
		viewProjectDetail(st, hub, act, cwd)
	})
}

func viewProjectDirectoryList(st *State, hub *session.Hub, act Actions) {
	items := projectsList(hub, act)
	rows := make([]func(), 0, len(items))
	for _, proj := range items {
		p := proj
		rows = append(rows, func() {
			isPinned := session.IsPinnedProject(st.PrefsSig.Peek(), p.Cwd)
			hovered := ui.NewSignal(false)
			r := ui.Row().Key("proj-list:"+p.Cwd).Style(
				s.Width(s.Fill),
				s.Padding(10, 14, 10, 18),
				s.Gap(10),
				s.Align(s.Center),
				s.Hover(s.Background(theme.HoverBg)),
			).OnHover(hovered.Set)
			r.Children(func() {
				pick := ui.Row().Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Padding(2, 0),
					s.Gap(12),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
				).OnClick(func() {
					st.SelectScope(hub, p.Cwd)
				})
				pick.Children(func() {
					theme.ProjectIcon(projectIconSpec(st, p.Cwd), false, 18)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(p.Name).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
						ui.Text(p.Cwd).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
					})
				})
				ui.Show(func() bool { return isPinned || hovered.Get() }, func() {
					viewProjectPinButton("proj-list-pin:"+p.Cwd, p.Name, isPinned, func() {
						togglePinnedProject(st, hub, act, p.Cwd)
					})
				})
				if act.DeleteProject != nil {
					ui.Show(hovered.Get, func() {
						delLbl := locales.ProjectDeleteFor(p.Name)
						delBtn := ui.ButtonBase().Key("proj-list-delete:"+p.Cwd).Label(delLbl).Tooltip(delLbl).Style(
							s.Width(26),
							s.Height(26),
							s.Radius(6),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.Cursor(s.CursorPointer),
							s.NoShrink(true),
							s.Hover(s.Background(theme.DangerSubtle)),
						).OnClick(func() {
							st.RequestDeleteProject(p.Cwd)
						})
						delBtn.Children(func() {
							theme.StaticIconFor(delBtn, "trash-2", 13.5, s.Palette.TextMuted, theme.DangerSolid)
						})
					})
				}
				theme.StaticIcon("chevron-right", 14, s.Palette.TextMuted)
			})
		})
	}
	group(locales.ProjectsPickPrompt(), nil, rows, locales.ProjectsEmpty())
}

func viewProjectDetail(st *State, hub *session.Hub, act Actions, cwd string) {
	curIcon, hasIcon := session.ProjectIconFor(st.PrefsSig.Peek(), cwd)
	var chooseBtn ui.Element

	group(locales.ProjectAppearance(), nil, []func(){
		func() {
			rowWithReset("row-proj-icon", locales.ProjectIcon(), projectIconDesc(curIcon, hasIcon),
				func() bool { return hasIcon },
				func() {
					st.IconPopOpen.Set(false)
					saveProjectIcon(st, hub, act, cwd, nil)
				},
				func() {
					ui.Row().Style(
						s.Width(28),
						s.Height(28),
						s.Radius(7),
						s.Background(s.Palette.Background),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.Justify(s.Center),
						s.Align(s.Center),
					).Children(func() {
						theme.ProjectIcon(projectIconSpec(st, cwd), false, 16)
					})
					chooseBtn = ui.Button(locales.ProjectIconChoose()).Key("proj-icon-choose").OnClick(func() {
						if curIcon.Kind == "emoji" {
							st.IconPopTab.Set(1)
						} else {
							st.IconPopTab.Set(0)
						}
						st.IconPopOpen.Set(!st.IconPopOpen.Peek())
					})
					if act.PickImageFile != nil {
						ui.Button(locales.ProjectIconChooseFile()).Key("proj-icon-file").OnClick(func() {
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
										st.StatusMsg.Set(locales.ProjectIconInvalidImage())
										st.StatusError.Set(true)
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
			row("row-proj-pin", locales.ProjectPin(), locales.ProjectPinDesc(), func() {
				ui.Switch(pinSig, "").Key("proj-pin-switch").Label(locales.ProjectPin()).OnChange(func() {
					togglePinnedProject(st, hub, act, cwd)
				})
			})
		},
		func() {
			row("row-proj-dir", locales.ProjectDirectory(), cwd, func() {
				if act.CopyText != nil {
					ui.Button(locales.CommonCopy()).Key("proj-copy-cwd").OnClick(func() {
						act.CopyText(cwd)
						st.StatusMsg.Set(locales.SettingsSaved())
						st.StatusError.Set(false)
					})
				}
			})
		},
	}, "")

	ui.PopoverBase(chooseBtn, st.IconPopOpen, func(panel ui.Element) {
		panel.Style(
			s.Radius(12),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 28, Spread: 0, Color: s.RGBA(0, 0, 0, 0.28)}),
			s.Overflow(s.Clip),
		)
		viewIconPickerPopover(st, hub, act, cwd)
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})

	viewProjectPiOverrides(st, hub, true)
	viewProjectInstructions(st, hub, cwd)
	if act.DeleteProject != nil {
		group(locales.ProjectDangerZone(), nil, []func(){
			func() {
				row("row-proj-delete", locales.ProjectDelete(), locales.ProjectDeleteDesc(), func() {
					ui.Button(locales.ProjectDeleteAction()).Key("proj-detail-delete").Style(
						s.Background(theme.DangerSolid),
						s.TextColor(s.Palette.AccentText),
						s.BorderColor(theme.DangerSolid),
					).OnClick(func() {
						st.RequestDeleteProject(cwd)
					})
				})
			},
		}, "")
	}
}

func viewProjectDeleteConfirm(st *State, hub *session.Hub, act Actions) {
	ui.AlertDialog(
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
		ui.AlertButton{
			Label: locales.CommonCancel(),
			OnClick: func() {
				st.PendingDeleteProject.Set("")
			},
		},
		ui.AlertButton{
			Label:       locales.ProjectDeleteAction(),
			Destructive: true,
			OnClick: func() {
				cwd := st.PendingDeleteProject.Peek()
				st.PendingDeleteProject.Set("")
				if cwd != "" && act.DeleteProject != nil {
					act.DeleteProject(cwd)
				}
			},
		},
	)
}

func viewIconPickerPopover(st *State, hub *session.Hub, act Actions, cwd string) {
	ui.Column().Style(s.Width(316), s.Padding(12), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Segmented(st.IconPopTab, locales.ProjectIconTabGlyph(), locales.ProjectIconTabEmoji()).Key("proj-icon-tab")
			ui.Spacer()
			ui.Button(locales.CommonResetDefault()).Key("proj-icon-reset").Style(s.Padding(3, 8), s.FontSize(11.5)).OnClick(func() {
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
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					for _, hex := range theme.ProjectIconColors {
						colHex := hex
						selected := strings.EqualFold(activeColor, colHex)
						sw := ui.ButtonBase().Key("icon-color:"+colHex).Label(colHex).Style(
							s.Width(20),
							s.Height(20),
							s.Radius(10),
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
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
					for _, name := range theme.ProjectGlyphOrder {
						gName := name
						selected := cur.Kind == "glyph" && cur.Glyph == gName
						cell := ui.ButtonBase().Key("icon-glyph:"+gName).Label(gName).Style(
							s.Width(31),
							s.Height(31),
							s.Radius(7),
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
							theme.ProjectGlyph(gName, 16, s.Hex(activeColor))
						})
					}
				})
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
				for _, emoji := range theme.ProjectIconEmojis {
					em := emoji
					selected := cur.Kind == "emoji" && cur.Emoji == em
					cell := ui.ButtonBase().Key("icon-emoji:"+em).Label(em).Style(
						s.Width(31),
						s.Height(31),
						s.Radius(7),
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
						ui.Text(em).Style(s.FontSize(16))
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
			ui.Column().Style(s.Width(s.Fill), s.Padding(14, 18), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(f.Name).Style(s.FontSize(13.5), s.FontWeight(500))
					badge := locales.ProjectFileMissing()
					badgeCol := s.Palette.TextMuted
					if f.Exists {
						badge = locales.ProjectFileActive()
						badgeCol = s.Palette.Success
					}
					ui.Text(badge).Style(s.FontSize(11.5), s.TextColor(badgeCol), s.FontWeight(500))
					ui.Spacer()
					ui.Button(locales.CommonSave()).Key("proj-instr-save:"+f.ID).OnClick(func() {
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
	group(locales.ProjectInstructions(), nil, rows, "")
}
