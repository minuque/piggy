package app

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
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

func viewIconPickerPopover(st *State, hub *session.Hub, act Actions, cwd string) {
	ui.Column().Style(s.Width(316), s.Padding(theme.Space3), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			kit.Segmented(st.IconPopTab, locales.ProjectIconTabGlyph(), locales.ProjectIconTabEmoji()).Key("proj-icon-tab")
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

func pickProjectIconFile(st *State, hub *session.Hub, act Actions, cwd string) {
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
			saveProjectIcon(st, hub, act, cwd, &gateway.ProjectIcon{Kind: "image", DataURL: dataURL})
		})
	}()
}

func viewProjectIconRow(st *State, hub *session.Hub, act Actions, cwd string) {
	curIcon, hasIcon := session.ProjectIconFor(st.PrefsSig.Peek(), cwd)
	var chooseBtn ui.Element
	shared.RowWithReset("row-proj-icon", locales.ProjectIcon(), projectIconDesc(curIcon, hasIcon),
		func() bool { return hasIcon },
		func() {
			st.IconPopOpen.Set(false)
			saveProjectIcon(st, hub, act, cwd, nil)
		},
		func() {
			ui.Row().Style(
				s.Width(theme.ControlLG), s.Height(theme.ControlLG), s.Radius(theme.RadiusSM),
				s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Justify(s.Center), s.Align(s.Center),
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
					pickProjectIconFile(st, hub, act, cwd)
				})
			}
		},
	)
	ui.PopoverBase(chooseBtn, st.IconPopOpen, func(panel ui.Element) {
		panel.Style(theme.PopoverSurface(), kit.PopoverMotion(ui.SideBottom), s.Overflow(s.Clip))
		viewIconPickerPopover(st, hub, act, cwd)
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
}
