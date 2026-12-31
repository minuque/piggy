package genui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func View(host *Host, card func() *session.GenuiCard) {
	surface := ui.NewMemoFunc(func() *gateway.GenuiSurface { return card().Surface }, session.SameGenuiSurface)
	ui.DynamicOn(surface.Get, func(s *gateway.GenuiSurface) {
		c := Context{Host: host, CallID: ui.Untrack(card).CallID, card: card, plan: newPlan(s.Elements, host.Renderers)}
		ui.Watch(c.Waiting, func(waiting, _ bool) { host.Locals.Hold(c.CallID, waiting) })
		heading := s.Question
		if heading == "" {
			heading = s.Title
		}
		el := ui.Column().Key("genui:"+c.CallID).Role(ui.RoleGroup).Style(
			style.MaxWidth(host.Theme.ChatWidthLength),
			style.Width(style.Fill),
			style.Gap(theme.Space3),
		)
		if !onlyDrawings(s) {
			el.Style(
				style.Padding(theme.Space3, theme.Space4),
				style.Radius(theme.RadiusLG),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Overflow(style.Clip),
			)
		}
		if heading != "" {
			el.Label(heading)
		}
		el.Children(func() {
			viewHeader(c, s)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space5)).Children(func() {
				for _, id := range c.plan.roots {
					c.child(id)
				}
			})
			viewReply(c)
			viewActions(c, s.SubmitLabel)
		})
	})
}

func viewHeader(c Context, s *gateway.GenuiSurface) {
	if s.Question == "" {
		if s.Title != "" {
			ui.Text(s.Title).Role(ui.RoleHeading).Style(theme.Text(theme.TextXL), style.FontWeight(theme.WeightSemibold))
		}
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space1)).Children(func() {
		if s.Title != "" {
			ui.Text(s.Title).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
		}
		ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Start)).Children(func() {
			theme.StaticIcon("message-circle-question", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextXL), style.Margin(theme.SpaceHalf, 0, 0, 0), style.NoShrink(true))
			ui.Text(s.Question).Role(ui.RoleHeading).Selectable().Style(theme.Text(theme.TextXL), style.LineHeight(theme.LineCompact), style.FontWeight(theme.WeightSemibold), style.Grow(1), style.MinWidth(0))
			ui.DynamicOn(ui.NewMemo(c.State).Get, viewStateTag)
		})
	})
}

func viewStateTag(state session.GenuiState) {
	muted, plain := style.Palette.TextMuted, style.Palette.SurfaceHover
	switch state {
	case session.GenuiWaiting:
		kit.Tag(locales.GenuiWaiting(), theme.Cyan, theme.CyanSubtle)
	case session.GenuiSubmitted:
		kit.Tag(locales.BoardAnswered(), style.Palette.Success, theme.SuccessSubtle)
	case session.GenuiDeclined:
		kit.Tag(locales.BoardDeclined(), muted, plain)
	case session.GenuiReplied:
		kit.Tag(locales.GenuiReplied(), muted, plain)
	case session.GenuiInterrupted:
		kit.Tag(locales.GenuiInterrupted(), muted, plain)
	}
}

func viewReply(c Context) {
	reply := ui.NewMemoFunc(func() *session.GenuiCard {
		if card := c.card(); card.Reply != nil {
			return card
		}
		return nil
	}, session.SameGenuiCard)
	ui.DynamicOn(reply.Get, func(card *session.GenuiCard) {
		if card == nil {
			return
		}
		ui.Column().Style(
			style.Width(style.Fill),
			style.Padding(theme.Space3, 0, 0, 0),
			style.Gap(theme.Space2),
			style.BorderWidth(1, 0, 0, 0),
			style.BorderColor(theme.BorderSubtle),
		).Children(func() {
			ui.Text(locales.GenuiReply()).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
			c.Reply(c.Key("reply"), card)
		})
	})
}
