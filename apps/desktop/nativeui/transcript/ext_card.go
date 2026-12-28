package transcript

import (
	"fmt"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func cardToneColors(tone string) (fg, bg, border style.Color) {
	switch tone {
	case "info":
		return theme.Cyan, theme.CyanSubtle, theme.Line(theme.Cyan)
	case "success":
		return style.Palette.Success, theme.SuccessSubtle, theme.Line(style.Palette.Success)
	case "warning":
		return style.Palette.Warning, theme.WarningSubtle, theme.Line(style.Palette.Warning)
	case "danger":
		return style.Palette.Danger, theme.DangerSubtle, theme.Line(style.Palette.Danger)
	default:
		return style.Palette.Text, theme.SurfaceCard, theme.BorderSubtle
	}
}

func cardNoticeIcon(tone string) string {
	switch tone {
	case "success":
		return "circle-check"
	case "warning":
		return "triangle-alert"
	case "danger":
		return "circle-alert"
	default:
		return "info"
	}
}

func viewPiggyCard(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, card *gateway.PiggyUICard) {
	if card.Kind == "notice_card" {
		viewNoticeCard(ts, st, hub, slotID, card)
		return
	}
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		switch card.Kind {
		case "kv_card":
			viewKvCard(ts, st, hub, slotID, card)
		case "diff_summary":
			viewDiffSummaryCard(ts, st, hub, slotID, card)
		}
	})
}

func viewCardShell(ts *theme.ThemeState, bg, border style.Color, body func()) {
	ui.Column().Style(
		style.MaxWidth(ts.ChatWidthLength),
		style.Width(style.Fill),
		style.Padding(theme.Space3, theme.Space4),
		style.Gap(theme.Space2),
		style.Radius(theme.RadiusLG),
		style.Background(bg),
		style.BorderWidth(1),
		style.BorderColor(border),
	).Children(body)
}

func viewCardDetail(ts *theme.ThemeState, st *State, hub *session.Hub, key, detail string) {
	if detail == "" {
		return
	}
	open := ui.NewSignal(isExpanded(hub, key))
	cp := ui.CollapsibleBase(open)
	tr := cp.Trigger.
		Key(key).
		Label(locales.CommonExpand()).
		Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(theme.Space2),
			style.Padding(theme.SpaceHalf, 0, 0, 0),
			style.Cursor(style.CursorPointer),
		).
		OnChange(func() {
			st.HoldPlace()
			st.setExpanded(hub, key, open.Peek())
		})
	tr.Children(func() {
		ui.Text(func() string {
			if open.Get() {
				return locales.CommonCollapse()
			}
			return locales.CommonExpand()
		}).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
		viewDisclosureChevron(tr, open, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(theme.Space1, 0, 0, 0), collapsePanelMotion())
		ui.Text(detail).Style(
			style.Font(ts.BodyFont),
			theme.Text(theme.TextSM),
			style.LineHeight(ts.BodyLineHeight),
			style.TextColor(style.Palette.TextMuted),
		)
	})
}

func viewKvCard(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, card *gateway.PiggyUICard) {
	viewCardShell(ts, theme.SurfaceCard, theme.BorderSubtle, func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
			ui.Text(card.Title).Style(theme.Text(theme.TextXL), style.FontWeight(theme.WeightSemibold), style.Grow(1), style.MinWidth(0))
			if card.Badge != "" {
				fg, bg, _ := cardToneColors(card.Tone)
				if card.Tone == "" || card.Tone == "default" {
					fg = style.Palette.TextMuted
					bg = style.Palette.SurfaceHover
				}
				ui.Text(card.Badge).Style(
					theme.Text(theme.TextSM),
					style.FontWeight(theme.WeightMedium),
					style.TextColor(fg),
					style.Background(bg),
					style.Padding(theme.SpaceHalf, theme.Space2),
					style.Radius(theme.RadiusXS),
					style.NoShrink(true),
				)
			}
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Wrap(true)).Children(func() {
			for idx, it := range card.Items {
				fg, _, _ := cardToneColors(it.Tone)
				ui.Column().Key(fmt.Sprintf("kv:%s:%d", slotID, idx)).Style(
					style.Grow(1),
					style.MinWidth(130),
					style.Padding(theme.Space2, theme.Space3),
					style.Gap(theme.SpaceHalf),
					style.Radius(theme.RadiusSM),
					style.Background(style.Palette.Background),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
				).Children(func() {
					kit.CutTip(ui.Text(it.Label).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.MaxLines(1)))
					kit.CutTip(ui.Text(it.Value).Style(theme.Text(theme.TextLG), style.FontWeight(theme.WeightSemibold), style.TextColor(fg), style.FontFeatures("tnum"), style.MaxLines(1)))
				})
			}
		})
		viewCardDetail(ts, st, hub, "card:"+slotID, card.Detail)
	})
}

func viewDiffSummaryCard(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, card *gateway.PiggyUICard) {
	viewCardShell(ts, theme.SurfaceCard, theme.BorderSubtle, func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
			theme.StaticIcon("git-compare", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextXL))
			ui.Text(card.Title).Style(theme.Text(theme.TextXL), style.FontWeight(theme.WeightSemibold), style.Grow(1), style.MinWidth(0))
		})
		ui.Column().Style(
			style.Width(style.Fill),
			style.Radius(theme.RadiusSM),
			style.Background(style.Palette.Background),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSubtle),
		).Children(func() {
			for idx, f := range card.Files {
				if idx > 0 {
					ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
				}
				ui.Row().Key(fmt.Sprintf("diff:%s:%d", slotID, idx)).Style(
					style.Width(style.Fill),
					style.Padding(theme.Space2, theme.Space3),
					style.Gap(theme.Space2),
					style.Align(style.Center),
				).Children(func() {
					ui.Text(f.Path).Tooltip(f.Path).Style(
						style.Font(ts.BodyFont),
						theme.Text(theme.TextSM),
						style.Grow(1),
						style.MinWidth(0),
						style.MaxLines(1),
					)
					ui.Row().Style(style.Gap(theme.Space2), style.NoShrink(true)).Children(func() {
						ui.Text(fmt.Sprintf("+%d", f.Add)).Style(
							style.Font(ts.BodyFont),
							theme.Text(theme.TextSM),
							style.FontWeight(theme.WeightMedium),
							style.FontFeatures("tnum"),
							style.TextColor(style.Palette.Success),
						)
						ui.Text(fmt.Sprintf("-%d", f.Del)).Style(
							style.Font(ts.BodyFont),
							theme.Text(theme.TextSM),
							style.FontWeight(theme.WeightMedium),
							style.FontFeatures("tnum"),
							style.TextColor(style.Palette.Danger),
						)
					})
				})
			}
		})
		viewCardDetail(ts, st, hub, "card:"+slotID, card.Detail)
	})
}

func viewNoticeCard(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, card *gateway.PiggyUICard) {
	tone := style.Color{}
	switch card.Tone {
	case "success":
		tone = style.Palette.Success
	case "warning":
		tone = style.Palette.Warning
	case "danger":
		tone = style.Palette.Danger
	}
	n := notice{
		key:    "card-notice:" + slotID,
		icon:   cardNoticeIcon(card.Tone),
		tone:   tone,
		title:  card.Title,
		detail: session.FirstLine(card.Body),
	}
	if card.Body != "" {
		n.panel = func() { viewNoticeText(ts, "copycard:"+slotID, card.Body) }
	}
	viewNoticeSlot(ts, func() { viewNotice(ts, st, hub, n) })
}
