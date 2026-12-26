package contextview

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var contextRingTx = &ui.Transition{Animation: ui.Snappy, Pose: true}

func contextSummary(u *gateway.ContextUsageEstimate) string {
	text := locales.ContextTitle() + " " + formatShare(u.Used, u.Window) + " · " +
		locales.ContextOf(formatTokens(u.Used), formatTokens(u.Window))
	if ts := contextTurnsSteps(u); ts != "" {
		text += "\n" + ts + " · " + contextSessionTPSLabel(u) + " · " +
			locales.ContextCacheHit() + " " + contextSessionCacheHit(u)
		return text
	}
	if r := u.LastResponse; r != nil {
		text += "\n" + locales.ContextFirstToken() + " " + contextTTFT(r) + " · " + contextTPS(r) + " tok/s · " +
			locales.ContextCacheHit() + " " + contextCacheHit(r)
	}
	return text
}

func contextTooltipStyle(tip ui.Element) {
	tip.Style(
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.Space1),
		theme.TooltipSurface(),
	)
}

func viewContextTip(ts *theme.ThemeState, st *State, tip ui.Element) {
	size := func() float32 { return ts.FontPx(theme.TextMD) }
	contextTooltipStyle(tip)
	u := st.UsageSig.Peek()
	if u == nil {
		return
	}
	muted := func(v string) { ui.Text(v).Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)) }
	strong := func(v string, weight s.Weight) {
		ui.Text(v).Style(s.FontSize(size), s.FontWeight(weight), s.MaxLines(1))
	}
	dot := func() {
		ui.Box().Style(s.Width(2), s.Height(2), s.Radius(theme.Radius2XS), s.Margin(0, theme.Space1), s.Background(s.Palette.TextMuted))
	}
	row := func(fn func()) { ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(fn) }
	row(func() {
		muted(locales.ContextTitle())
		strong(formatShare(u.Used, u.Window), theme.WeightSemibold)
		dot()
		muted(locales.ContextOf(formatTokens(u.Used), formatTokens(u.Window)))
	})
	if tsText := contextTurnsSteps(u); tsText != "" {
		row(func() {
			strong(tsText, theme.WeightMedium)
			dot()
			tps := contextSessionTPS(u)
			strong(tps, theme.WeightMedium)
			if tps != "—" {
				muted("tok/s")
			}
			dot()
			muted(locales.ContextCacheHit())
			strong(contextSessionCacheHit(u), theme.WeightMedium)
		})
		return
	}
	r := u.LastResponse
	if r == nil {
		return
	}
	row(func() {
		muted(locales.ContextFirstToken())
		strong(contextTTFT(r), theme.WeightMedium)
		dot()
		strong(contextTPS(r), theme.WeightMedium)
		muted("tok/s")
		dot()
		muted(locales.ContextCacheHit())
		strong(contextCacheHit(r), theme.WeightMedium)
	})
}

const ringSize = 18

func Ring(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(func() bool {
		u := st.UsageSig.Get()
		return st.HasModelPicker.Get() && u != nil && u.Window > 0
	}, func() {
		btn := ui.ButtonBase().Key("context-ring").
			Label(func() string {
				if u := st.UsageSig.Get(); u != nil {
					return locales.ContextUsageLabel(formatShare(u.Used, u.Window))
				}
				return ""
			}).
			Style(
				s.Width(ringSize),
				s.Height(ringSize),
				s.Radius(theme.RadiusFull),
				s.NoShrink(true),
				s.Cursor(s.CursorPointer),
				ui.Animate(contextRingTx),
				s.Hover(s.Scale(1)),
				s.Scale(func() float32 {
					if st.Open.Get() {
						return 1
					}
					return 0.85
				}),
			)
		ui.TooltipBase(btn, func() string {
			if u := st.UsageSig.Get(); u != nil && !st.Open.Get() {
				return contextSummary(u)
			}
			return ""
		}, func(tip ui.Element) { viewContextTip(ts, st, tip) })
		btn.Draw(func(p *ui.Painter, r ui.Rect) {
			drawContextRing(p, r, st.UsageSig.Peek())
		})
		ui.Watch(st.UsageSig.Get, func(_, _ *gateway.ContextUsageEstimate) { btn.Repaint() })
		btn.OnClick(func() { st.Open.Set(!st.Open.Peek()) })
		ui.Watch(st.Open.Get, func(open, _ bool) {
			if open {
				hub.RefreshContextUsage(hub.ActiveSessionID)
				return
			}
			st.Focus.Set("")
		})
		ui.PopoverBase(btn, st.Open, func(panel ui.Element) {
			panel.Style(
				s.Width(356),
				theme.PopoverSurface(),
				kit.PopoverMotion(ui.SideTop),
				s.Overflow(s.Clip),
			).Label(locales.ContextWindowTitle())
			viewContextPanel(ts, st, hub)
		}, ui.Placement{Side: ui.SideTop, Align: s.End, Offset: theme.Space2 + (theme.ControlSM-ringSize)/2})
	})
}

func viewContextPanel(ts *theme.ThemeState, st *State, hub *session.Hub) {
	usage := func() *gateway.ContextUsageEstimate {
		if u := st.UsageSig.Get(); u != nil {
			return u
		}
		return &gateway.ContextUsageEstimate{}
	}
	size := func() float32 { return ts.FontPx(theme.TextMD) }
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space3, 0, theme.Space2, 0), s.Gap(theme.Space2)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, theme.Space4), s.Gap(theme.Space2)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					ui.Text(locales.ContextTitle()).Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted))
					kit.NumberText(kit.NumberPushed, func() string { u := usage(); return formatShare(u.Used, u.Window) }).
						Style(s.FontSize(size), s.FontWeight(theme.WeightSemibold))
					ui.Spacer()
					kit.NumberText(kit.NumberPushed, func() string { u := usage(); return locales.ContextOf(formatTokens(u.Used), formatTokens(u.Window)) }).
						Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				})
				viewContextBar(st)
			})
			viewContextLegend(ts, st, usage)
			viewContextStaticLine(ts, usage)
		})
		ui.Show(func() bool { u := usage(); return u.SessionStats != nil || u.LastResponse != nil }, func() {
			ui.Divider()
			viewContextStats(ts, usage)
		})
		ui.Show(func() bool { u := usage(); return u.Tokens != nil || u.LastResponse != nil }, func() {
			ui.Divider()
			viewContextSession(ts, st, usage)
		})
		ui.Divider()
		viewContextFooter(ts, st, hub, usage)
	})
}

func viewContextBar(st *State) {
	var width float32
	var motion *usageMotion
	bar := ui.Box().Key("context-bar").
		Label(func() string {
			if u := st.UsageSig.Get(); u != nil {
				return locales.ContextUsageLabel(formatShare(u.Used, u.Window))
			}
			return ""
		}).
		Style(s.Width(s.Fill), s.Height(ctxBarH+4), s.Margin(0, 0, theme.SpaceHalf, 0), s.Cursor(func() s.CursorShape {
			if st.Focus.Get() != "" {
				return s.CursorPointer
			}
			return s.CursorDefault
		}))
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		width = r.W
		drawContextBar(p, r, motion.shown(), st.Focus.Peek())
	})
	bar.OnPointerMove(func(x, _ float32) {
		if key := contextBarKey(st.UsageSig.Peek(), width, x); key != st.Focus.Peek() {
			st.Focus.Set(key)
		}
	})
	bar.OnHover(func(in bool) {
		if !in {
			st.Focus.Set("")
		}
	})
	bar.OnClick(func() {
		if key := st.Focus.Peek(); key != "" {
			openContextPreview(st, key)
		}
	})
	ui.Watch(st.Focus.Get, func(_, _ string) { bar.Repaint() })
	motion = followUsage(st.UsageSig, func() { bar.Repaint() })
}

func contextGroupTipSummary(u *gateway.ContextUsageEstimate, key string) string {
	if u == nil {
		return ""
	}
	g, ok := contextGroupByKey(u, key)
	if !ok {
		return ""
	}
	d := contextDelta(u, key)
	if len(g.parts) <= 1 && d.tokens() == 0 {
		return ""
	}
	var lines []string
	if len(g.parts) > 1 {
		var parts []string
		for _, p := range g.parts {
			parts = append(parts, p.label+" "+formatTokens(p.tokens))
		}
		lines = append(lines, strings.Join(parts, " · "))
	}
	if total := d.tokens(); total < 0 {
		lines = append(lines, locales.ContextDeltaDown(formatTokens(-total)))
	} else if total > 0 {
		lines = append(lines, locales.ContextDeltaUp(formatTokens(total)))
	}
	return strings.Join(lines, "\n")
}

func viewContextGroupTip(ts *theme.ThemeState, u *gateway.ContextUsageEstimate, key string, tip ui.Element) {
	contextTooltipStyle(tip)
	if u == nil {
		return
	}
	g, ok := contextGroupByKey(u, key)
	if !ok {
		return
	}
	d := contextDelta(u, key)
	size := func() float32 { return ts.FontPx(theme.TextMD) }
	if len(g.parts) > 1 {
		ui.Column().Style(s.MinWidth(180), s.Gap(theme.Space1)).Children(func() {
			for i, p := range g.parts {
				change := d.parts[i].tokens
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
					ui.Text(p.label).Style(s.Grow(1), s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
					if change != 0 {
						fg, _ := contextDeltaColors(change)
						ui.Text(contextSigned(change)).Style(s.FontSize(size), s.FontWeight(theme.WeightMedium), s.TextColor(fg), s.FontFeatures("tnum"), s.MaxLines(1))
					}
					ui.Text(formatTokens(p.tokens)).Style(s.FontSize(size), s.FontWeight(theme.WeightMedium), s.FontFeatures("tnum"), s.MaxLines(1))
				})
			}
		})
	}
	if total := d.tokens(); total != 0 {
		fg, _ := contextDeltaColors(total)
		msg := locales.ContextDeltaUp(formatTokens(total))
		if total < 0 {
			msg = locales.ContextDeltaDown(formatTokens(-total))
		}
		ui.Text(msg).Style(s.FontSize(size), s.TextColor(fg), s.MaxLines(1))
	}
}

func viewContextLegend(ts *theme.ThemeState, st *State, usage func() *gateway.ContextUsageEstimate) {
	size := func() float32 { return ts.FontPx(theme.TextMD) }
	metaSize := func() float32 { return ts.FontPx(theme.TextSM) }
	dimmed := func(key string) func() float32 {
		return func() float32 {
			if f := st.Focus.Get(); f != "" && f != key {
				return 0.42
			}
			return 1
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, theme.Space2), s.Gap(theme.SpaceHalf)).Children(func() {
		for i, g := range contextGroups(nil) {
			idx, key, color, label := i, g.key, g.color, g.label
			tokens := func() int { return contextGroups(usage())[idx].tokens() }
			delta := func() int { return contextDelta(usage(), key).tokens() }
			btn := ui.ButtonBase().Key("context-group-"+key).
				Label(func() string {
					text := label + " " + formatTokens(tokens())
					if d := delta(); d != 0 {
						text += " " + contextSigned(d)
					}
					return text
				}).
				Style(
					s.Width(s.Fill),
					s.Direction(s.Horizontal),
					s.Align(s.Center),
					s.Gap(theme.Space2),
					s.Padding(theme.Space1, theme.Space2),
					s.Radius(theme.RadiusSM),
					s.Cursor(s.CursorPointer),
					s.Opacity(dimmed(key)),
					s.Hover(s.Background(theme.HoverBg)),
					s.Background(func() s.Color {
						if st.Focus.Get() == key {
							return theme.HoverBg
						}
						return s.Transparent
					}),
				).
				OnHover(func(in bool) {
					if in {
						st.Focus.Set(key)
					} else if st.Focus.Peek() == key {
						st.Focus.Set("")
					}
				}).
				OnClick(func() { openContextPreview(st, key) })
			btn.Children(func() {
				ui.Box().Style(s.Width(8), s.Height(8), s.Radius(theme.Radius2XS), s.NoShrink(true), s.Background(color))
				ui.Text(label).Style(s.FontSize(size), s.NoShrink(true), s.MaxLines(1))
				kit.NumberText(kit.NumberPushed, func() string { return contextGroupMeta(usage(), key) }).
					Style(s.Grow(1), s.MinWidth(0), s.FontSize(metaSize), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				ui.Show(func() bool { return delta() != 0 }, func() {
					ui.Box().Style(
						s.NoShrink(true),
						s.Padding(theme.SpaceHalf, theme.Space1),
						s.Radius(theme.RadiusXS),
						s.Background(func() s.Color { _, bg := contextDeltaColors(delta()); return bg }),
					).Children(func() {
						kit.NumberText(kit.NumberPushed, func() string { return contextSigned(delta()) }).
							Style(
								s.FontSize(metaSize),
								s.FontWeight(theme.WeightMedium),
								s.MaxLines(1),
								s.TextColor(func() s.Color { fg, _ := contextDeltaColors(delta()); return fg }),
							)
					})
				})
				kit.NumberText(kit.NumberPushed, func() string { return formatTokens(tokens()) }).Tooltip(tokensTip(tokens)).
					Style(s.MinWidth(44), s.TextAlign(s.End), s.FontSize(metaSize), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.MaxLines(1))
				kit.NumberText(kit.NumberPushed, func() string { return formatShare(tokens(), usage().Window) }).
					Style(s.MinWidth(34), s.TextAlign(s.End), s.FontSize(metaSize), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.Text), s.NoShrink(true), s.MaxLines(1))
			})
			ui.TooltipBase(btn, func() string {
				return contextGroupTipSummary(st.UsageSig.Get(), key)
			}, func(tip ui.Element) {
				viewContextGroupTip(ts, st.UsageSig.Peek(), key, tip)
			})
		}
	})
}

func viewContextStaticLine(ts *theme.ThemeState, usage func() *gateway.ContextUsageEstimate) {
	size := func() float32 { return ts.FontPx(theme.TextSM) }
	pair := func(color s.Color, label string, tokens func() int) {
		ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(theme.Radius2XS), s.NoShrink(true), s.Background(color))
			ui.Text(label).Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
			kit.NumberText(kit.NumberPushed, func() string { return formatTokens(tokens()) }).Tooltip(tokensTip(tokens)).
				Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
			kit.NumberText(kit.NumberPushed, func() string { return formatShare(tokens(), usage().Window) }).
				Style(s.FontSize(size), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.Text), s.MaxLines(1))
		})
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space4, 0, theme.Space4), s.Align(s.Center)).Children(func() {
		pair(s.Palette.Border, locales.ContextSegFree(), func() int { return contextFree(usage()) })
		ui.Spacer()
		pair(theme.Marker, locales.ContextSegReserved(), func() int { return contextReserved(usage()) })
	})
}

func viewContextPairs(items []func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
		for i := 0; i < len(items); i += 2 {
			pair := items[i:min(i+2, len(items))]
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4), s.Align(s.Center)).Children(func() {
				for _, render := range pair {
					render()
				}
			})
		}
	})
}

func viewContextStats(ts *theme.ThemeState, usage func() *gateway.ContextUsageEstimate) {
	headSize := func() float32 { return ts.FontPx(theme.TextMD) }
	size := func() float32 { return ts.FontPx(theme.TextMD) }
	statRow := func(label string, value func() string, weight s.Weight) {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
			kit.NumberText(kit.NumberPushed, value).
				Style(s.FontSize(size), s.FontWeight(weight), s.NoShrink(true), s.MaxLines(1))
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("gauge", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
			ui.Text(locales.ContextStatsTitle()).Style(s.FontSize(headSize), s.FontWeight(theme.WeightSemibold), s.MaxLines(1))
			ui.Spacer()
			kit.NumberText(kit.NumberPushed, func() string { return contextTurnsSteps(usage()) }).
				Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.MaxLines(1))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
			statRow(locales.ContextLatestTtft(), func() string { return contextTTFT(usage().LastResponse) }, theme.WeightMedium)
			statRow(locales.ContextAvgTps(), func() string { return contextSessionTPSLabel(usage()) }, theme.WeightSemibold)
		})
	})
}

func viewContextSession(ts *theme.ThemeState, st *State, usage func() *gateway.ContextUsageEstimate) {
	headSize := func() float32 { return ts.FontPx(theme.TextMD) }
	size := func() float32 { return ts.FontPx(theme.TextMD) }
	tokens := func() gateway.ContextUsageTokens {
		if t := usage().Tokens; t != nil {
			return *t
		}
		return gateway.ContextUsageTokens{}
	}
	item := func(label string, value func(t gateway.ContextUsageTokens) int) func() {
		return func() {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				kit.NumberText(kit.NumberPushed, func() string { return formatTokens(value(tokens())) }).Tooltip(tokensTip(func() int { return value(tokens()) })).
					Style(s.FontSize(size), s.FontWeight(theme.WeightMedium), s.MaxLines(1))
			})
		}
	}
	ratio := func(label string, value func() string) func() {
		return func() {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				kit.NumberText(kit.NumberPushed, value).Style(s.FontSize(size), s.FontWeight(theme.WeightMedium), s.MaxLines(1))
			})
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("database", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
			ui.Show(func() bool { return usage().Tokens != nil }, func() {
				kit.NumberText(kit.NumberPushed, func() string { return locales.ContextTotalTokens(formatTokens(contextSessionTotalTokens(tokens()))) }).Tooltip(tokensTip(func() int { return contextSessionTotalTokens(tokens()) })).
					Style(s.FontSize(headSize), s.FontWeight(theme.WeightSemibold), s.NoShrink(true), s.MaxLines(1))
			})
			ui.Spacer()
			if st.OnOpenUsage != nil {
				openBtn := kit.SquareButton(locales.UsageOpenGlobal(), theme.ControlSM).Key("context-open-usage").OnClick(func() {
					st.Open.Set(false)
					st.OnOpenUsage()
				})
				openBtn.Children(func() {
					theme.StaticIconFor(openBtn, "bar-chart-2", theme.IconMD, s.Palette.TextMuted, s.Palette.Text)
				})
			}
			ui.Show(func() bool { return usage().Tokens != nil }, func() {
				kit.NumberText(kit.NumberPushed, func() string { return fmt.Sprintf("$%.2f", tokens().Cost) }).
					Style(s.FontSize(headSize), s.FontWeight(theme.WeightSemibold), s.NoShrink(true))
			})
		})
		ui.Show(func() bool { return usage().Tokens != nil }, func() {
			viewContextPairs([]func(){
				item(locales.ContextInput(), func(t gateway.ContextUsageTokens) int { return t.Input }),
				item(locales.ContextOutput(), func(t gateway.ContextUsageTokens) int { return t.Output }),
				item(locales.ContextCacheRead(), func(t gateway.ContextUsageTokens) int { return t.CacheRead }),
				ratio(locales.ContextCacheHit(), func() string { return contextSessionCacheHit(usage()) }),
			})
		})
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
	size := func() float32 { return ts.FontPx(theme.TextMD) }
	text := func(value func() string, color s.Color) {
		kit.NumberText(kit.NumberPushed, value).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size), s.TextColor(color), s.MaxLines(1))
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		ui.DynamicOn(func() string { return contextFooterState(usage(), st.CompactingSig.Get()) }, func(state string) {
			switch state {
			case "busy":
				loading.Ring(loading.Options{Size: 14, Color: theme.Cyan})
				text(func() string { return locales.ContextCompacting() }, theme.Cyan)
			case "freed":
				theme.StaticIcon("check", theme.IconMD, s.Palette.Success).Style(theme.TextIcon(theme.TextMD))
				text(func() string { return locales.ContextFreed(formatTokens(contextFreed(usage()))) }, s.Palette.Text)
			case "off":
				text(func() string { return locales.ContextAutoCompactOff() }, s.Palette.TextMuted)
			case "over":
				theme.StaticIcon("triangle-alert", theme.IconMD, s.Palette.Warning).Style(theme.TextIcon(theme.TextMD))
				text(func() string { u := usage(); return locales.ContextOverLine(formatTokens(u.Used - contextLine(u))) }, s.Palette.Warning)
			default:
				text(func() string { u := usage(); return locales.ContextUntilCompact(formatTokens(contextLine(u) - u.Used)) }, s.Palette.TextMuted)
			}
			if state == "freed" {
				kit.SmallButton(kit.ButtonSecondary, locales.ContextCompactedDone()).Key("context-compacted").Disabled(true)
				return
			}
			kit.SmallButton(kit.ButtonPrimary, locales.ContextCompactNow()).Key("context-compact").
				Disabled(func() bool { return st.StreamingSig.Get() || st.CompactingSig.Get() || usage().Used == 0 }).
				OnClick(func() { hub.RunCompact("") })
		})
	})
}

func openContextPreview(st *State, key string) {
	st.Open.Set(false)
	st.Preview.Set(key)
}
