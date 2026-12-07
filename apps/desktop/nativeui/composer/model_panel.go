package composer

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type providerGroup struct {
	provider string
	models   []gateway.ModelMetadata
}

func viewModelPicker(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, multiline bool) {
	models := hub.AvailableModels()
	if len(models) == 0 || hub.Transcript == nil {
		return
	}
	t := c.Theme()
	cur := hub.Transcript.Snapshot.Model
	curMeta := findModelMeta(models, cur.Provider, cur.ID)
	levels := hub.ThinkingOptionsForActive()
	curLevel := hub.Transcript.Snapshot.ThinkingLevel
	if len(levels) > 0 && curLevel == "" {
		curLevel = levels[0]
	}

	title := modelDisplayTitle(curMeta, cur.ID)
	ariaLabel := cur.Provider + "/" + cur.ID
	if len(levels) > 0 && curLevel != "" {
		ariaLabel += " · " + thinkingLevelLabel(curLevel)
	}

	bg := ui.Transparent
	padV, padH := float32(6), float32(10)
	if multiline {
		bg = t.SurfaceHover
		padV, padH = 6, 12
	}
	if st.ModelMenuOpen {
		bg = t.SurfaceHover
	}

	btn := ui.ButtonBase(c).Key("model-picker").Label(ariaLabel).Tooltip("选择模型与思考强度").
		Padding(padV, padH).Radius(999).Background(bg).Shrink(0)
	btn.Draw(func(p *ui.Painter, r ui.Rect) {
		if btn.Hovered() && !st.ModelMenuOpen {
			p.Fill(r, pal.HoverBg, r.H/2)
		}
	})
	btn.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			theme.VendorLogo(c, cur.Provider, 16)
			ui.Text(c, title).FontSize(pal.FontPx(13)).FontWeight(500).TextColor(t.Text).MaxLines(1)
			if len(levels) > 0 && curLevel != "" {
				ui.Text(c, thinkingShortLabel(curLevel)).FontSize(pal.FontPx(12.5)).TextColor(t.TextMuted).MaxLines(1)
			}
			theme.GlyphFor(c, btn, "chevron-down", 13, t.TextMuted)
		})
	})
	if btn.Clicked() {
		st.ModelMenuOpen = !st.ModelMenuOpen
	}

	ui.PopoverBase(c, btn, &st.ModelMenuOpen, func(panel ui.Element) {
		if multiline {
			panel.AttachTo(btn, ui.AnchorTopStart, ui.AnchorBottomStart)
		} else {
			panel.AttachTo(btn, ui.AnchorTopEnd, ui.AnchorBottomEnd)
		}
		panel.MarginBottom(8).Width(344).Radius(16).
			Background(pal.SurfaceCard).Border(1, t.Border).
			Shadow(0, 14, 36, 0, ui.RGBA(0, 0, 0, 0.34)).Clip()

		ui.Column(c).FillWidth().Children(func() {
			viewModelSearchSlot(c, pal, st)
			ui.Divider(c)
			viewModelGroupsList(c, pal, st, hub, models, cur)
			if len(levels) > 0 {
				ui.Divider(c)
				viewEffortSection(c, pal, hub, levels, curLevel)
			}
		})
	})
}

func viewModelSearchSlot(c *ui.Context, pal theme.Palette, st *State) {
	t := c.Theme()
	ui.Row(c).FillWidth().Padding(8, 12).Gap(8).AlignItems(ui.Center).Children(func() {
		theme.Glyph(c, "search", 15, t.TextMuted)
		c.Key("model-filter")
		ui.TextInput(c, &st.ModelFilter).
			Placeholder("搜索模型或供应商…").
			Label("搜索模型").
			Grow(1).MinWidth(0).
			Border(0, ui.Transparent).
			Background(ui.Transparent).
			Padding(3, 0).
			FontSize(pal.FontPx(13))
		if strings.TrimSpace(st.ModelFilter) != "" {
			clearBtn := ui.ButtonBase(c).Key("model-filter-clear").Label("清空搜索").
				Size(22, 22).Radius(11).Justify(ui.Center).AlignItems(ui.Center)
			clearBtn.Draw(func(p *ui.Painter, r ui.Rect) {
				if clearBtn.Hovered() {
					p.Fill(r, pal.HoverBg, 11)
				}
			})
			clearBtn.Children(func() {
				theme.GlyphFor(c, clearBtn, "x", 13, t.TextMuted)
			})
			if clearBtn.Clicked() {
				st.ModelFilter = ""
			}
		}
	})
}

func viewModelGroupsList(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, models []gateway.ModelMetadata, cur gateway.ModelRef) {
	t := c.Theme()
	q := strings.ToLower(strings.TrimSpace(st.ModelFilter))

	var favs []gateway.ModelMetadata
	groupIndex := make(map[string]int)
	var groups []providerGroup

	for _, m := range models {
		if !matchesModelQuery(m, q) {
			continue
		}
		if session.IsFavoriteModel(hub.Prefs, m.Provider, m.ID) {
			favs = append(favs, m)
			continue
		}
		idx, exists := groupIndex[m.Provider]
		if !exists {
			idx = len(groups)
			groupIndex[m.Provider] = idx
			groups = append(groups, providerGroup{provider: m.Provider})
		}
		groups[idx].models = append(groups[idx].models, m)
	}

	ui.Scroll(c).Key("model-picker-scroll").MaxHeight(300).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Padding(6).Gap(2).Children(func() {
			if len(favs) == 0 && len(groups) == 0 {
				ui.Text(c, "没有匹配的模型").FontSize(pal.FontPx(12.5)).TextColor(t.TextMuted).Padding(16, 10)
				return
			}
			if len(favs) > 0 {
				ui.Row(c).FillWidth().Padding(4, 10, 2, 10).Gap(6).AlignItems(ui.Center).Children(func() {
					theme.Glyph(c, "pin", 12, t.Accent)
					ui.Text(c, "收藏").FontSize(11.5).FontWeight(600).TextColor(t.TextMuted)
				})
				for _, m := range favs {
					viewModelRow(c, pal, st, hub, "f:", m, cur)
				}
			}
			for gi, g := range groups {
				topPad := float32(4)
				if gi > 0 || len(favs) > 0 {
					topPad = 8
				}
				ui.Row(c).Key("pgrp:"+g.provider).FillWidth().Padding(topPad, 10, 3, 10).Gap(6).AlignItems(ui.Center).Children(func() {
					theme.VendorLogo(c, g.provider, 13)
					ui.Text(c, theme.VendorDisplayName(g.provider)).FontSize(11.5).FontWeight(600).TextColor(t.TextMuted)
				})
				for _, m := range g.models {
					viewModelRow(c, pal, st, hub, "m:", m, cur)
				}
			}
		})
	})
}

func viewModelRow(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, prefix string, m gateway.ModelMetadata, cur gateway.ModelRef) {
	t := c.Theme()
	keyID := m.Provider + "/" + m.ID
	active := m.Provider == cur.Provider && m.ID == cur.ID
	fav := session.IsFavoriteModel(hub.Prefs, m.Provider, m.ID)

	rowBg := ui.Transparent
	if active {
		rowBg = pal.SelectedBg
	}

	row := ui.Row(c).Key(prefix+keyID).FillWidth().Padding(7, 10).Radius(10).
		Background(rowBg).Gap(10).AlignItems(ui.Center)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if !active && row.Hovered() {
			p.Fill(r, pal.HoverBg, 10)
		}
	})
	row.Children(func() {
		pick := ui.Row(c).Key("pick:"+prefix+keyID).Grow(1).MinWidth(0).Gap(10).
			AlignItems(ui.Center).Cursor(ui.CursorPointer).Label(keyID)
		pick.Children(func() {
			theme.VendorLogo(c, m.Provider, 20)
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, modelDisplayTitle(&m, m.ID)).FontSize(pal.FontPx(13.5)).FontWeight(500).TextColor(t.Text).MaxLines(1)
				ui.Text(c, modelSubtitle(m)).FontSize(pal.FontPx(11.5)).TextColor(t.TextMuted).MaxLines(1)
			})
		})
		if pick.Clicked() {
			st.ModelMenuOpen = false
			hub.SetModel(gateway.ModelRef{Provider: m.Provider, ID: m.ID})
		}

		favCol := t.TextMuted.Alpha(0.55)
		favLabel := "收藏模型"
		if fav {
			favCol = t.Accent
			favLabel = "取消收藏"
		}
		favBtn := ui.ButtonBase(c).Key("fav:"+prefix+keyID).Label(favLabel).Tooltip(favLabel).
			Size(24, 24).Radius(6).Justify(ui.Center).AlignItems(ui.Center).Shrink(0)
		favBtn.Draw(func(p *ui.Painter, r ui.Rect) {
			if favBtn.Hovered() {
				p.Fill(r, pal.HoverBg, 6)
			}
		})
		favBtn.Children(func() {
			theme.GlyphFor(c, favBtn, "pin", 13, favCol)
		})
		if favBtn.Clicked() {
			hub.ToggleFavoriteModel(m.Provider, m.ID)
		}

		if active {
			theme.Glyph(c, "check", 15, t.Text)
		}
	})
}

func viewEffortSection(c *ui.Context, pal theme.Palette, hub *session.Hub, levels []string, current string) {
	t := c.Theme()
	selIdx := 0
	for i, lvl := range levels {
		if lvl == current {
			selIdx = i
			break
		}
	}

	ui.Column(c).Key("model-effort-section").FillWidth().Padding(10, 12, 12, 12).Gap(8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, "思考强度").FontSize(pal.FontPx(12.5)).FontWeight(500).TextColor(t.Text)
			ui.Spacer(c)
			ui.Text(c, thinkingDescLabel(levels[selIdx])).FontSize(pal.FontPx(12)).TextColor(t.TextMuted)
		})

		c.Key("thinking-segmented")
		seg := ui.SegmentedBase(c, &selIdx, len(levels))
		seg.Track.FillWidth().Padding(3).Gap(2).Radius(10).
			Background(t.Surface).Border(1, pal.BorderSubtle).Label("思考强度")
		seg.Track.Children(func() {
			for i, lvl := range levels {
				active := i == selIdx
				c.Key("effort:" + lvl)
				item := seg.Segment(i).Grow(1).Padding(6, 4).Radius(7).
					Justify(ui.Center).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label(thinkingLevelLabel(lvl))
				if active {
					item.Background(pal.SurfaceCard).Border(1, t.Border)
				}
				item.Draw(func(p *ui.Painter, r ui.Rect) {
					if !active && item.Hovered() {
						p.Fill(r, pal.HoverBg, 7)
					}
				})
				fg := t.TextMuted
				weight := 400
				if active {
					fg = t.Text
					weight = 600
				}
				item.Children(func() {
					ui.Text(c, thinkingShortLabel(lvl)).FontSize(pal.FontPx(12)).FontWeight(weight).TextColor(fg).MaxLines(1)
				})
			}
		})
		if seg.Track.Changed() && selIdx >= 0 && selIdx < len(levels) {
			hub.SetThinkingLevel(levels[selIdx])
		}
	})
}

func findModelMeta(models []gateway.ModelMetadata, provider, id string) *gateway.ModelMetadata {
	for i := range models {
		if models[i].Provider == provider && models[i].ID == id {
			return &models[i]
		}
	}
	return nil
}

func matchesModelQuery(m gateway.ModelMetadata, q string) bool {
	if q == "" {
		return true
	}
	vendor := strings.ToLower(theme.VendorDisplayName(m.Provider))
	return strings.Contains(strings.ToLower(m.Provider), q) ||
		strings.Contains(vendor, q) ||
		strings.Contains(strings.ToLower(m.ID), q) ||
		strings.Contains(strings.ToLower(m.Name), q)
}

func modelDisplayTitle(meta *gateway.ModelMetadata, fallbackID string) string {
	if meta != nil && strings.TrimSpace(meta.Name) != "" {
		return meta.Name
	}
	return fallbackID
}

func modelSubtitle(m gateway.ModelMetadata) string {
	parts := []string{theme.VendorDisplayName(m.Provider)}
	if m.ContextWindow > 0 {
		parts = append(parts, formatContextWindow(m.ContextWindow)+" context")
	}
	if m.Reasoning {
		parts = append(parts, "推理")
	}
	if len(parts) == 1 && m.Name != "" && m.Name != m.ID {
		parts = append(parts, m.ID)
	}
	return strings.Join(parts, " · ")
}

func formatContextWindow(tokens int) string {
	if tokens >= 1_000_000 {
		m := float64(tokens) / 1_000_000.0
		if tokens%1_000_000 == 0 {
			return fmt.Sprintf("%dM", tokens/1_000_000)
		}
		return fmt.Sprintf("%.1fM", m)
	}
	if tokens >= 1_000 {
		return fmt.Sprintf("%dK", tokens/1_000)
	}
	return fmt.Sprintf("%d", tokens)
}

func thinkingShortLabel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "off":
		return "Off"
	case "minimal":
		return "Min"
	case "low":
		return "Low"
	case "medium":
		return "Medium"
	case "high":
		return "High"
	case "xhigh":
		return "Xhigh"
	case "max":
		return "Max"
	default:
		return level
	}
}

func thinkingLevelLabel(level string) string {
	return "思考强度 " + thinkingShortLabel(level)
}

func thinkingDescLabel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "off":
		return "关闭思考"
	case "minimal":
		return "极简"
	case "low":
		return "轻量"
	case "medium":
		return "均衡"
	case "high":
		return "深度"
	case "xhigh":
		return "极深"
	case "max":
		return "最大"
	default:
		return level
	}
}
