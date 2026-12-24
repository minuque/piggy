package transcript

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type launchedTaskRef struct {
	kind      session.WorkItemKind
	dedupKey  string
	subagent  session.SubagentSubject
	dispatch  session.DispatchSubject
	terminal  session.TerminalSubject
	title     string
	prompt    string
	command   string
	startedAt int64
}

func sameTaskRefs(a, b []launchedTaskRef) bool {
	return slices.EqualFunc(a, b, func(x, y launchedTaskRef) bool {
		return x.kind == y.kind && x.dedupKey == y.dedupKey && x.title == y.title
	})
}

func (s *State) readTermSnap(id string) (session.TerminalSnapshot, bool) {
	if s.ReadTerminal == nil {
		return session.TerminalSnapshot{}, false
	}
	return s.ReadTerminal(id)
}

func (ref launchedTaskRef) resolve(st *State, hub *session.Hub) session.WorkItem {
	switch ref.kind {
	case session.WorkSubagent:
		return session.SubagentWorkItem(hub, ref.subagent, ref.title, ref.prompt, ref.startedAt)
	case session.WorkDispatch:
		return session.DispatchWorkItem(hub, ref.dispatch, ref.title, ref.prompt, ref.startedAt)
	default:
		return session.TerminalWorkItem(ref.terminal, st.readTermSnap, ref.startedAt)
	}
}

func collectLaunchedTasks(hub *session.Hub, row session.TimelineRow) (subagents, dispatches, terminals []launchedTaskRef) {
	seenSub := make(map[string]int)
	seenDisp := make(map[string]int)
	seenTerm := make(map[string]int)

	for _, step := range row.Steps {
		entry := step.Tool
		if entry == nil {
			continue
		}
		if sub, ok := session.SubagentOf(entry); ok {
			if entry.ToolName == "subagent_list" {
				continue
			}
			key := sub.SessionID
			if key == "" && hub != nil {
				key = hub.SubagentFor(hub.ActiveSessionID, sub)
			}
			key = cmp.Or(key, sub.Name)
			if key == "" {
				continue
			}
			prompt := ""
			if entry.ToolName == "subagent_spawn" {
				prompt = session.SubagentInputText(entry)
			}
			if idx, exists := seenSub[key]; exists {
				if subagents[idx].prompt == "" && prompt != "" {
					subagents[idx].prompt = prompt
				}
				if subagents[idx].subagent.SessionID == "" && sub.SessionID != "" {
					subagents[idx].subagent.SessionID = sub.SessionID
				}
				continue
			}
			seenSub[key] = len(subagents)
			subagents = append(subagents, launchedTaskRef{
				kind:      session.WorkSubagent,
				dedupKey:  key,
				subagent:  sub,
				title:     cmp.Or(sub.Name, locales.Subagents()),
				prompt:    prompt,
				startedAt: entry.StartedAt,
			})
			continue
		}
		if disp, ok := session.DispatchOf(entry); ok {
			if entry.ToolName == "dispatch_list" || disp.Status == "blocked" {
				continue
			}
			key := disp.TaskID
			if key == "" {
				key = disp.SessionID
			}
			key = cmp.Or(key, disp.Title)
			if key == "" {
				continue
			}
			prompt := ""
			if entry.ToolName == "dispatch_task" {
				prompt = session.DispatchInputText(entry)
			}
			if idx, exists := seenDisp[key]; exists {
				if dispatches[idx].prompt == "" && prompt != "" {
					dispatches[idx].prompt = prompt
				}
				if dispatches[idx].dispatch.TaskID == "" && disp.TaskID != "" {
					dispatches[idx].dispatch.TaskID = disp.TaskID
				}
				if dispatches[idx].dispatch.SessionID == "" && disp.SessionID != "" {
					dispatches[idx].dispatch.SessionID = disp.SessionID
				}
				continue
			}
			seenDisp[key] = len(dispatches)
			dispatches = append(dispatches, launchedTaskRef{
				kind:      session.WorkDispatch,
				dedupKey:  key,
				dispatch:  disp,
				title:     cmp.Or(disp.Title, locales.TaskKindDispatch()),
				prompt:    prompt,
				startedAt: entry.StartedAt,
			})
			continue
		}
		if term, ok := session.TerminalOf(entry); ok {
			if entry.ToolName == "terminal_list" {
				continue
			}
			key := cmp.Or(term.TerminalID, term.Title)
			if key == "" {
				continue
			}
			cmd, isCmd := session.TerminalInputText(entry)
			if !isCmd {
				cmd = term.Command
			}
			if idx, exists := seenTerm[key]; exists {
				if terminals[idx].command == "" && cmd != "" {
					terminals[idx].command = cmd
					terminals[idx].terminal.Command = cmd
				}
				if len(terminals[idx].terminal.Ports) == 0 && len(term.Ports) > 0 {
					terminals[idx].terminal.Ports = slices.Clone(term.Ports)
				}
				if terminals[idx].title == "" && term.Title != "" {
					terminals[idx].title = term.Title
					terminals[idx].terminal.Title = term.Title
				}
				continue
			}
			if term.Command == "" {
				term.Command = cmd
			}
			seenTerm[key] = len(terminals)
			terminals = append(terminals, launchedTaskRef{
				kind:      session.WorkTerminal,
				dedupKey:  key,
				terminal:  term,
				title:     cmp.Or(term.Title, term.TerminalID, locales.TaskKindTerminal()),
				command:   cmd,
				startedAt: entry.StartedAt,
			})
		}
	}
	return subagents, dispatches, terminals
}

func viewToolGroupExtras(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	subMemo := ui.NewMemoFunc(func() []launchedTaskRef {
		subs, _, _ := collectLaunchedTasks(hub, slot.Row.Get())
		return subs
	}, sameTaskRefs)
	dispMemo := ui.NewMemoFunc(func() []launchedTaskRef {
		_, disps, _ := collectLaunchedTasks(hub, slot.Row.Get())
		return disps
	}, sameTaskRefs)
	termMemo := ui.NewMemoFunc(func() []launchedTaskRef {
		_, _, terms := collectLaunchedTasks(hub, slot.Row.Get())
		return terms
	}, sameTaskRefs)

	ui.Show(func() bool { return len(subMemo.Get()) > 0 }, func() {
		viewTaskRefBox(ts, st, hub, "subs:"+slot.ID, subMemo)
	})
	ui.Show(func() bool { return len(dispMemo.Get()) > 0 }, func() {
		viewTaskRefBox(ts, st, hub, "disps:"+slot.ID, dispMemo)
	})
	ui.Show(func() bool { return len(termMemo.Get()) > 0 }, func() {
		viewTaskRefBox(ts, st, hub, "terms:"+slot.ID, termMemo)
	})
	viewGeneratedImagesBox(ts, st, slot)
}

func viewTaskRefBox(ts *theme.ThemeState, st *State, hub *session.Hub, boxKey string, refs *ui.Memo[[]launchedTaskRef]) {
	ui.Column().Key(boxKey).Style(
		style.Width(style.Fill),
		style.Radius(theme.RadiusMD),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Overflow(style.Clip),
	).Children(func() {
		ui.For(refs, func(r launchedTaskRef) string { return boxKey + ":" + r.dedupKey }, func(ref launchedTaskRef) {
			cur := ref
			first := func() bool {
				list := refs.Get()
				return len(list) > 0 && list[0].dedupKey == cur.dedupKey
			}
			ui.Show(func() bool { return !first() }, viewAccordionRule)
			resolve := func() session.WorkItem {
				return cur.resolve(st, hub)
			}
			viewTaskBoxRow(ts, st, hub, boxKey+":"+cur.dedupKey, resolve)
		})
	})
}

func viewTaskBoxRow(ts *theme.ThemeState, st *State, hub *session.Hub, key string, resolve func() session.WorkItem) {
	itemMemo := ui.NewMemoFunc(func() session.WorkItem {
		st.taskRev.Get()
		return resolve()
	}, func(a, b session.WorkItem) bool {
		return a.Kind == b.Kind &&
			a.Key == b.Key &&
			a.Title == b.Title &&
			a.Status == b.Status &&
			a.Detail == b.Detail &&
			a.Error == b.Error &&
			a.Summary == b.Summary &&
			a.ThinkingLevel == b.ThinkingLevel &&
			a.CanStop == b.CanStop &&
			a.Closed == b.Closed &&
			a.StartedAt == b.StartedAt &&
			a.EndedAt == b.EndedAt &&
			a.UpdatedAt == b.UpdatedAt &&
			modelRefEqual(a.Model, b.Model) &&
			slices.Equal(a.Ports, b.Ports) &&
			len(a.Steps) == len(b.Steps)
	})

	row := ui.Row().Group().Key("trow:"+key).Style(
		style.Width(style.Fill),
		style.MinHeight(theme.ControlXL),
		style.Align(style.Center),
		style.Gap(theme.Space2),
		style.Padding(0, theme.Space3, 0, 0),
		style.Hover(style.Background(theme.HoverBg)),
	)
	row.Children(func() {
		var mainBtn ui.Element
		mainBtn = ui.ButtonBase().
			Key("tbtn:"+key).
			Label(func() string {
				it := itemMemo.Get()
				lbl := it.Title
				if it.Detail != "" {
					lbl += " " + it.Detail
				}
				return lbl
			}).
			Style(
				style.Grow(1),
				style.MinWidth(0),
				style.MinHeight(theme.ControlXL),
				style.Padding(theme.Space1, 0, theme.Space1, theme.Space3),
				style.Align(style.Center),
				style.Justify(style.Start),
				style.Gap(theme.Space2),
				style.Cursor(style.CursorPointer),
				style.TextColor(style.Palette.TextMuted),
			).
			OnClick(func() {
				it := resolve()
				st.openTaskPreview(it, resolve, mainBtn)
			})
		mainBtn.Children(func() {
			ui.DynamicOn(func() struct {
				kind     session.WorkItemKind
				provider string
				modelID  string
			} {
				it := itemMemo.Get()
				p, id, _ := modelRefForTooltip(it)
				return struct {
					kind     session.WorkItemKind
					provider string
					modelID  string
				}{it.Kind, p, id}
			}, func(lead struct {
				kind     session.WorkItemKind
				provider string
				modelID  string
			}) {
				switch {
				case lead.kind == session.WorkTerminal || lead.kind == session.WorkBashTask:
					theme.StaticIcon("square-terminal", 14, style.Palette.TextMuted)
				case lead.provider != "" || lead.modelID != "":
					theme.ModelLogo(lead.provider, lead.modelID, 14)
				case lead.kind == session.WorkDispatch:
					theme.StaticIcon("clipboard-check", 14, style.Palette.TextMuted)
				default:
					theme.StaticIcon("bot", 14, style.Palette.TextMuted)
				}
			})
			ui.Text(func() string { return itemMemo.Get().Title }).Style(
				theme.Text(theme.TextMD),
				style.FontWeight(500),
				style.TextColor(style.Palette.Text),
				style.SingleLine(true),
				style.NoShrink(true),
			)
			ui.Show(func() bool { return itemMemo.Get().Kind == session.WorkDispatch }, func() {
				ui.Text(locales.TaskKindDispatch()).Style(
					theme.Text(theme.TextSM),
					style.TextColor(style.Palette.TextMuted),
					style.NoShrink(true),
				)
			})
			ui.Show(func() bool { return itemMemo.Get().Detail != "" }, func() {
				ui.Text(func() string { return itemMemo.Get().Detail }).Style(
					theme.Text(theme.TextMD),
					style.SingleLine(true),
					style.MinWidth(0),
					style.TextColor(func() style.Color {
						switch itemMemo.Get().Status {
						case session.WorkFailed:
							return style.Palette.Danger
						case session.WorkWaiting:
							return style.Palette.Warning
						default:
							return style.Palette.TextMuted
						}
					}),
				)
			})
		})
		ui.TooltipBase(mainBtn, func() string { return itemMemo.Get().Title }, func(tip ui.Element) {
			it := itemMemo.Get()
			tip.Style(style.Padding(theme.Space2, theme.Space3), theme.TooltipSurface())
			viewModelMetaLine(ts, it, st.ClockSig.Get())
		})

		ui.Show(func() bool {
			it := itemMemo.Get()
			return it.Status == session.WorkRunning && it.CanStop
		}, func() {
			theme.SmallIconButton("square", locales.ComposerStop()).
				Key("tstop:" + key).
				Style(
					style.Opacity(0),
					style.GroupHover(style.Opacity(1)),
					style.FocusWithin(style.Opacity(1)),
				).
				OnClick(func() {
					st.stopWorkItem(hub, resolve())
				})
		})

		ui.Show(func() bool {
			it := itemMemo.Get()
			return it.Kind == session.WorkTerminal && len(it.Ports) > 0
		}, func() {
			ui.DynamicOn(func() int {
				ports := itemMemo.Get().Ports
				if len(ports) == 0 {
					return 0
				}
				return ports[0]
			}, func(port int) {
				if port <= 0 {
					return
				}
				label := fmt.Sprintf(":%d", port)
				hovered := ui.NewSignal(false)
				ui.ButtonBase().
					Key("tport:"+key).
					Label(locales.TerminalOpenPort(label)).
					Style(
						style.Cursor(style.CursorPointer),
						style.TextColor(theme.Link),
						style.NoShrink(true),
						style.Radius(theme.Radius2XS),
					).
					OnHover(hovered.Set).
					OnClick(func() { st.openPortURL(port) }).
					Children(func() {
						ui.Text(label).Style(
							theme.Text(theme.TextSM),
							style.FontFeatures("tnum"),
							style.When(hovered.Get, style.Of(style.Underline(true), style.UnderlineOffset(3))),
						)
					})
			})
		})

		ui.Show(func() bool {
			it := itemMemo.Get()
			return it.Status == session.WorkWaiting && it.SessionID != "" && st.OnOpenSession != nil
		}, func() {
			ui.ButtonBase().
				Key("tconfirm:"+key).
				Label(locales.TaskGoConfirm()).
				Style(
					style.Padding(theme.SpaceHalf, theme.Space2),
					style.Radius(theme.RadiusSM),
					style.BorderWidth(1),
					style.BorderColor(style.Palette.Border),
					style.TextColor(style.Palette.TextMuted),
					style.Cursor(style.CursorPointer),
					style.NoShrink(true),
					style.Hover(style.Background(theme.HoverBg), style.TextColor(style.Palette.Text)),
				).
				OnClick(func() {
					if id := resolve().SessionID; id != "" {
						st.OnOpenSession(id)
					}
				}).
				Children(func() {
					ui.Text(locales.TaskGoConfirm()).Style(theme.Text(theme.TextSM))
				})
		})

		dur := func() string {
			it := itemMemo.Get()
			var nowMs int64
			if it.Status == session.WorkRunning || it.Status == session.WorkWaiting {
				nowMs = st.ClockSig.Get()
			}
			return workDurationText(it, nowMs)
		}
		ui.Show(func() bool { return dur() != "" }, func() {
			ui.Text(dur).Style(
				style.Font(ts.BodyFont),
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.FontFeatures("tnum"),
				style.NoShrink(true),
			)
		})

		ui.DynamicOn(func() session.WorkItemStatus { return itemMemo.Get().Status }, func(status session.WorkItemStatus) {
			icon, col := workStatusIcon(status)
			theme.StaticIcon(icon, 14, col)
		})
	})
}
