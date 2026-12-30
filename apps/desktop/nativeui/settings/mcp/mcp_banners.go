package mcp

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewMcpFailure(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, name, raw string) {
	raw = strings.TrimSpace(raw)
	title := mcpErrorTitle(raw)
	if raw == "" {
		title = locales.McpStatusFailed()
	}
	ui.Column().Key("mcp-failure:"+name).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space4),
		s.Gap(theme.Space3),
		s.Radius(theme.RadiusLG),
		s.Background(theme.DangerSubtle),
		s.BorderWidth(1),
		s.BorderColor(theme.Line(s.Palette.Danger)),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Start)).Children(func() {
			theme.StaticIcon("triangle-alert", theme.IconMD, s.Palette.Danger).Style(theme.TextIcon(theme.TextMD))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space2)).Children(func() {
				if title != "" {
					ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium))
				}
				if raw != "" {
					ui.Text(raw).Selectable().Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.Danger), s.MaxLines(12))
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			kit.PrimaryButton(locales.McpReprobe()).Key("mcp-reconnect:" + name).Disabled(st.UI.Probing.Get).OnClick(func() {
				probeMcpScope(st, hub, true)
			})
			if raw != "" && act.CopyText != nil {
				kit.SecondaryButton(locales.McpCopyError()).Key("mcp-copy-error:" + name).OnClick(func() {
					act.CopyText(raw)
				})
			}
		})
	})
}

func viewMcpAuthBanner(st *State, hub *session.Hub, act Actions, name string) {
	ui.Row().Key("mcp-auth:"+name).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space4),
		s.Gap(theme.Space3),
		s.Align(s.Center),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		theme.StaticIcon("lock", theme.IconXL, s.Palette.TextMuted)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Text(locales.EmptyMcpAuthTitle(name)).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium))
			ui.Text(locales.EmptyMcpAuthDesc()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		})
		kit.PrimaryButton(locales.McpAuthorize()).Key("mcp-auth-btn:" + name).OnClick(func() {
			startMcpLogin(st, hub, act, name)
		})
	})
}
