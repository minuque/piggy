package composer

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var contextRingTx = &ui.Transition{Animation: ui.Snappy, Pose: true}

func contextSummary(u *gateway.ContextUsageEstimate) string {
	text := locales.ContextTitle() + " " + formatShare(u.Used, u.Window) + " · " +
		locales.ContextOf(formatTokens(u.Used), formatTokens(u.Window))
	if r := u.LastResponse; r != nil {
		text += "\n" + locales.ContextFirstToken() + " " + contextTTFT(r) + " · " + contextTPS(r) + " tok/s · " +
			locales.ContextCacheHit() + " " + contextCacheHit(r)
	}
	return text
}

func viewContextTip(ts *theme.ThemeState, st *State, tip ui.Element) {
	size := func() float32 { return ts.FontPx(12.5) }
	tip.Style(
		s.Padding(6, 10),
		s.Gap(3),
		s.Radius(8),
		s.Background(theme.TooltipBg),
		s.BorderWidth(1),
		s.BorderColor(theme.TooltipBorder),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: theme.TooltipShadow}),
	)
	u := st.ContextUsageSig.Peek()
	if u == nil {
		return
	}
	muted := func(v string) { ui.Text(v).Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)) }
	strong := func(v string, weight int) { ui.Text(v).Style(s.FontSize(size), s.FontWeight(weight), s.MaxLines(1)) }
	dot := func() {
		ui.Box().Style(s.Width(2), s.Height(2), s.Radius(1), s.Margin(0, 3), s.Background(s.Palette.TextMuted))
	}
	row := func(fn func()) { ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(fn) }
	row(func() {
		muted(locales.ContextTitle())
		strong(formatShare(u.Used, u.Window), 600)
		dot()
		muted(locales.ContextOf(formatTokens(u.Used), formatTokens(u.Window)))
	})
	r := u.LastResponse
	if r == nil {
		return
	}
	row(func() {
		muted(locales.ContextFirstToken())
		strong(contextTTFT(r), 500)
		dot()
		strong(contextTPS(r), 500)
		muted("tok/s")
		dot()
		muted(locales.ContextCacheHit())
		strong(contextCacheHit(r), 500)
	})
}

func viewContextRing(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(func() bool {
		u := st.ContextUsageSig.Get()
		return st.HasModelPicker.Get() && u != nil && u.Window > 0
	}, func() {
		btn := ui.ButtonBase().Key("context-ring").
			Label(func() string {
				if u := st.ContextUsageSig.Get(); u != nil {
					return locales.ContextUsageLabel(formatShare(u.Used, u.Window))
				}
				return ""
			}).
			Style(
				s.Width(18),
				s.Height(18),
				s.Radius(9),
				s.NoShrink(true),
				s.Cursor(s.CursorPointer),
				ui.Animate(contextRingTx),
				s.Hover(s.Scale(1)),
				s.Scale(func() float32 {
					if st.ContextOpen.Get() {
						return 1
					}
					return 0.85
				}),
			)
		ui.TooltipBase(btn, func() string {
			if u := st.ContextUsageSig.Get(); u != nil && !st.ContextOpen.Get() {
				return contextSummary(u)
			}
			return ""
		}, func(tip ui.Element) { viewContextTip(ts, st, tip) })
		btn.Draw(func(p *ui.Painter, r ui.Rect) {
			drawContextRing(p, r, st.ContextUsageSig.Peek())
		})
		ui.Watch(st.ContextUsageSig.Get, func(_, _ *gateway.ContextUsageEstimate) { btn.Repaint() })
		btn.OnClick(func() { st.ContextOpen.Set(!st.ContextOpen.Peek()) })
		ui.Watch(st.ContextOpen.Get, func(open, _ bool) {
			if open {
				hub.RefreshContextUsage(hub.ActiveSessionID)
				return
			}
			st.ContextFocus.Set("")
		})
		ui.PopoverBase(btn, st.ContextOpen, func(panel ui.Element) {
			panel.Style(
				s.Width(336),
				s.Radius(12),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Shadow(s.BoxShadow{X: 0, Y: 14, Blur: 36, Color: s.RGBA(0, 0, 0, 0.34)}),
				s.Overflow(s.Clip),
			).Label(locales.ContextWindowTitle())
			viewContextPanel(ts, st, hub, panel)
		}, ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 8})
	})
}

func viewContextPanel(ts *theme.ThemeState, st *State, hub *session.Hub, panel ui.Element) {
	usage := func() *gateway.ContextUsageEstimate {
		if u := st.ContextUsageSig.Get(); u != nil {
			return u
		}
		return &gateway.ContextUsageEstimate{}
	}
	size := func() float32 { return ts.FontPx(13) }
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(14, 16), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(locales.ContextTitle()).Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted))
				ui.Text(func() string { u := usage(); return formatShare(u.Used, u.Window) }).
					Style(s.FontSize(size), s.FontWeight(600)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				ui.Spacer()
				ui.Text(func() string { u := usage(); return locales.ContextOf(formatTokens(u.Used), formatTokens(u.Window)) }).
					Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
			viewContextBar(st)
			viewContextLegend(ts, st, usage)
		})
		ui.Show(func() bool { return usage().Tokens != nil }, func() {
			ui.Divider()
			viewContextSession(ts, usage)
		})
		ui.Divider()
		viewContextFooter(ts, st, hub, usage)
	})
	ui.Show(func() bool { return st.ContextFocus.Get() != "" }, func() {
		ui.AttachTo(panel, ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 8}, func(fly ui.Element) {
			viewContextBreakdown(ts, st, usage, fly)
		})
	})
}

func viewContextBar(st *State) {
	var width float32
	bar := ui.Box().Key("context-bar").
		Label(func() string {
			if u := st.ContextUsageSig.Get(); u != nil {
				return locales.ContextUsageLabel(formatShare(u.Used, u.Window))
			}
			return ""
		}).
		Style(s.Width(s.Fill), s.Height(ctxBarH), s.Margin(2, 0, 6, 0), s.Cursor(func() s.CursorShape {
			if st.ContextFocus.Get() != "" {
				return s.CursorPointer
			}
			return s.CursorDefault
		}))
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		width = r.W
		drawContextBar(p, r, st.ContextUsageSig.Peek(), st.ContextFocus.Peek())
	})
	bar.OnPointerMove(func(x, _ float32) {
		if key := contextBarKey(st.ContextUsageSig.Peek(), width, x); key != st.ContextFocus.Peek() {
			st.ContextFocus.Set(key)
		}
	})
	bar.OnHover(func(in bool) {
		if !in {
			st.ContextFocus.Set("")
		}
	})
	bar.OnClick(func() {
		if key := st.ContextFocus.Peek(); key != "" {
			openContextPreview(st, key)
		}
	})
	ui.Watch(st.ContextFocus.Get, func(_, _ string) { bar.Repaint() })
	ui.Watch(st.ContextUsageSig.Get, func(_, _ *gateway.ContextUsageEstimate) { bar.Repaint() })
}

func viewContextLegend(ts *theme.ThemeState, st *State, usage func() *gateway.ContextUsageEstimate) {
	size := func() float32 { return ts.FontPx(13) }
	dimmed := func(key string) func() float32 {
		return func() float32 {
			if f := st.ContextFocus.Get(); f != "" && f != key {
				return 0.4
			}
			return 1
		}
	}
	content := func(color s.Color, label string, tokens func() int) {
		ui.Box().Style(s.Width(8), s.Height(8), s.Radius(2), s.NoShrink(true), s.Background(color))
		ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
		ui.Text(func() string { return formatTokens(tokens()) }).
			Style(s.FontSize(size), s.FontWeight(500), s.MaxLines(1)).
			ContentTransition(ui.ContentTransition{Numeric: true})
	}
	cell := []s.Attr{s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(6), s.Align(s.Center)}
	var items []func()
	for i, g := range contextGroups(nil) {
		idx, key, color := i, g.key, g.color
		tokens := func() int { return contextGroups(usage())[idx].tokens() }
		items = append(items, func() {
			ui.ButtonBase().Key("context-group-" + key).
				Label(func() string { return contextGroups(usage())[idx].label + " " + formatTokens(tokens()) }).
				Style(append(cell, s.Cursor(s.CursorPointer), s.Opacity(dimmed(key)))...).
				OnHover(func(in bool) {
					if in {
						st.ContextFocus.Set(key)
					} else if st.ContextFocus.Peek() == key {
						st.ContextFocus.Set("")
					}
				}).
				OnClick(func() { openContextPreview(st, key) }).
				Children(func() { content(color, contextGroups(nil)[idx].label, tokens) })
		})
	}
	static := func(color s.Color, label string, tokens func() int) func() {
		return func() {
			ui.Row().Style(append(cell, s.Opacity(dimmed("")))...).Children(func() { content(color, label, tokens) })
		}
	}
	items = append(items,
		static(theme.ContextFree, locales.ContextSegFree(), func() int { return contextFree(usage()) }),
		static(theme.ContextReserved, locales.ContextSegReserved(), func() int { return usage().ReserveTokens }),
	)
	viewContextPairs(items)
}

func viewContextPairs(items []func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
		for i := 0; i < len(items); i += 2 {
			pair := items[i:min(i+2, len(items))]
			ui.Row().Style(s.Width(s.Fill), s.Gap(18), s.Align(s.Center)).Children(func() {
				for _, render := range pair {
					render()
				}
			})
		}
	})
}

func viewContextSession(ts *theme.ThemeState, usage func() *gateway.ContextUsageEstimate) {
	size := func() float32 { return ts.FontPx(13) }
	tokens := func() gateway.ContextUsageTokens {
		if t := usage().Tokens; t != nil {
			return *t
		}
		return gateway.ContextUsageTokens{}
	}
	item := func(label string, value func(t gateway.ContextUsageTokens) int) func() {
		return func() {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				ui.Text(func() string { return formatTokens(value(tokens())) }).
					Style(s.FontSize(size), s.FontWeight(500), s.MaxLines(1)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(14, 16), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(locales.ContextSession()).Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			ui.Text(func() string { return fmt.Sprintf("$%.2f", tokens().Cost) }).
				Style(s.FontSize(size), s.FontWeight(600)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
		viewContextPairs([]func(){
			item(locales.ContextInput(), func(t gateway.ContextUsageTokens) int { return t.Input }),
			item(locales.ContextOutput(), func(t gateway.ContextUsageTokens) int { return t.Output }),
			item(locales.ContextCacheRead(), func(t gateway.ContextUsageTokens) int { return t.CacheRead }),
			item(locales.ContextCacheWrite(), func(t gateway.ContextUsageTokens) int { return t.CacheWrite }),
		})
	})
}

func viewContextBreakdown(ts *theme.ThemeState, st *State, usage func() *gateway.ContextUsageEstimate, fly ui.Element) {
	size := func() float32 { return ts.FontPx(13) }
	fly.Style(
		s.MinWidth(180),
		s.Padding(8, 12),
		s.Gap(4),
		s.Radius(12),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.3)}),
	)
	ui.DynamicOn(st.ContextFocus.Get, func(key string) {
		g, ok := contextGroupByKey(nil, key)
		if !ok {
			return
		}
		current := func() contextGroup { c, _ := contextGroupByKey(usage(), key); return c }
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(10), s.Height(3), s.Radius(2), s.Background(g.color))
			ui.Text(g.label).Style(s.Grow(1), s.FontSize(size), s.FontWeight(600), s.MaxLines(1))
			ui.Text(func() string { return formatTokens(current().tokens()) }).Style(s.FontSize(size), s.FontWeight(600))
			ui.Text(func() string { return formatShare(current().tokens(), usage().Window) }).
				Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted))
		})
		if len(g.parts) < 2 {
			return
		}
		for i, part := range g.parts {
			idx := i
			ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center)).Children(func() {
				ui.Text(part.label).Style(s.Grow(1), s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				ui.Text(func() string { return formatTokens(current().parts[idx].tokens) }).
					Style(s.FontSize(size), s.FontWeight(500))
			})
		}
	})
}

func contextFooterState(u *gateway.ContextUsageEstimate, compacting bool) string {
	switch {
	case compacting:
		return "busy"
	case u.LastCompaction != nil:
		return "freed"
	case !u.AutoCompact:
		return "off"
	case u.Used > contextLine(u):
		return "over"
	}
	return "until"
}

func viewContextFooter(ts *theme.ThemeState, st *State, hub *session.Hub, usage func() *gateway.ContextUsageEstimate) {
	size := func() float32 { return ts.FontPx(13) }
	text := func(value func() string, color s.Color) {
		ui.Text(value).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size), s.TextColor(color), s.MaxLines(1)).
			ContentTransition(ui.ContentTransition{Numeric: true})
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(10, 12, 10, 16), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.DynamicOn(func() string { return contextFooterState(usage(), st.CompactingSig.Get()) }, func(state string) {
			switch state {
			case "busy":
				loading.Ring(loading.Options{Size: 14, Color: theme.Cyan})
				text(func() string { return locales.ContextCompacting() }, theme.Cyan)
			case "freed":
				theme.StaticIcon("check", 14, s.Palette.Success)
				text(func() string {
					u := usage()
					if c := u.LastCompaction; c != nil {
						return locales.ContextFreed(formatTokens(max(0, c.TokensBefore-u.Used)))
					}
					return ""
				}, s.Palette.Text)
			case "off":
				text(func() string { return locales.ContextAutoCompactOff() }, s.Palette.TextMuted)
			case "over":
				theme.StaticIcon("triangle-alert", 14, theme.WarningSolid)
				text(func() string { u := usage(); return locales.ContextOverLine(formatTokens(u.Used - contextLine(u))) }, theme.WarningSolid)
			default:
				text(func() string { u := usage(); return locales.ContextUntilCompact(formatTokens(contextLine(u) - u.Used)) }, s.Palette.TextMuted)
			}
			if state == "freed" {
				theme.SecondaryButton(locales.ContextCompactedDone()).Key("context-compacted").Disabled(true)
				return
			}
			theme.SecondaryButton(locales.ContextCompactNow()).Key("context-compact").
				Disabled(func() bool { return st.StreamingSig.Get() || st.CompactingSig.Get() || usage().Used == 0 }).
				OnClick(func() { hub.RunCompact("") })
		})
	})
}

func openContextPreview(st *State, key string) {
	st.ContextOpen.Set(false)
	st.ContextPreview.Set(key)
}

func viewContextPreview(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.DialogFor(st.ContextPreview, func(key string, panel ui.Element) {
		group, _ := contextGroupByKey(st.ContextUsageSig.Peek(), key)
		content := ui.NewSignal(locales.ContextPreviewLoading())
		chunks := make([]string, len(group.parts))
		pending := len(group.parts)
		for i, part := range group.parts {
			idx, label := i, part.label
			hub.LoadContextPreview(part.key, func(p *gateway.ContextUsagePreview, err error) {
				switch {
				case err != nil:
					chunks[idx] = locales.ContextPreviewFailed(err.Error())
				case p != nil:
					chunks[idx] = p.Content
				}
				if len(group.parts) > 1 {
					chunks[idx] = "## " + label + "\n\n" + chunks[idx]
				}
				if pending--; pending == 0 {
					content.Set(strings.Join(chunks, "\n\n"))
				}
			})
		}
		panel.Style(
			s.Width(1200),
			s.Height(800),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(90)),
			s.Padding(0),
			s.Gap(0),
			s.Radius(14),
			s.Background(theme.SidebarBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 48, Color: s.RGBA(0, 0, 0, 0.32)}),
			s.Overflow(s.Clip),
		).Label(group.label)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 14, 12, 28), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(10), s.Height(10), s.Radius(3), s.NoShrink(true), s.Background(group.color))
				ui.Text(group.label).Style(s.FontSize(func() float32 { return ts.FontPx(16) }), s.FontWeight(600), s.MaxLines(1))
				ui.Spacer()
				theme.CloseButton(locales.CommonClose()).Key("context-preview-close").OnClick(func() {
					st.ContextPreview.Set("")
				})
			})
			ui.Divider()
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(16, 28, 24, 28)).Children(func() {
					markdown.View(content.Get, &markdown.Options{})
				})
			})
		})
	})
}
