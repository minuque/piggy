package transcript

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (s *State) readTermMeta(id string) (session.TerminalSnapshot, bool) {
	if s.ReadTerminalMeta != nil {
		return s.ReadTerminalMeta(id)
	}
	if s.ReadTerminal != nil {
		snap, ok := s.ReadTerminal(id)
		snap.Output = ""
		return snap, ok
	}
	return session.TerminalSnapshot{}, false
}

func (s *State) readTermSnap(id string) (session.TerminalSnapshot, bool) {
	if s.ReadTerminal != nil {
		return s.ReadTerminal(id)
	}
	return session.TerminalSnapshot{}, false
}

func viewToolGroupExtras(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	var kt *taskKeyTable
	tasksMemo := ui.NewMemoFunc(func() launchedTasks {
		row := slot.Row.Get()
		if !hasAnyTaskTool(row) {
			return launchedTasks{}
		}
		if kt == nil {
			kt = newTaskKeyTable()
		}
		return collectLaunchedBundle(hub, row, kt)
	}, sameLaunchedTasks)

	hasAny := func() bool {
		t := tasksMemo.Get()
		return len(t.subagents) > 0 || len(t.dispatches) > 0 || len(t.terminals) > 0
	}
	ui.Show(hasAny, func() {
		subs := ui.NewMemoFunc(func() []launchedTaskRef { return tasksMemo.Get().subagents }, sameTaskRefs)
		disps := ui.NewMemoFunc(func() []launchedTaskRef { return tasksMemo.Get().dispatches }, sameTaskRefs)
		terms := ui.NewMemoFunc(func() []launchedTaskRef { return tasksMemo.Get().terminals }, sameTaskRefs)

		ui.Show(func() bool { return len(subs.Get()) > 0 }, func() {
			viewTaskRefBox(ts, st, hub, slot, kt, "subs:"+slot.ID, subs)
		})
		ui.Show(func() bool { return len(disps.Get()) > 0 }, func() {
			viewTaskRefBox(ts, st, hub, slot, kt, "disps:"+slot.ID, disps)
		})
		ui.Show(func() bool { return len(terms.Get()) > 0 }, func() {
			viewTaskRefBox(ts, st, hub, slot, kt, "terms:"+slot.ID, terms)
		})
	})
	viewGeneratedImagesBox(ts, st, slot)
}

func viewTaskRefBox(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot, kt *taskKeyTable, boxKey string, refs *ui.Memo[[]launchedTaskRef]) {
	ui.Column().Key(boxKey).Style(
		style.Width(style.Fill),
		style.Radius(theme.RadiusMD),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Overflow(style.Clip),
	).Children(func() {
		ui.ForStore(refs.Get, func(r launchedTaskRef) string { return boxKey + ":" + r.dedupKey }, func(item *ui.Store[launchedTaskRef]) {
			initial := item.Peek()
			kind, dedupKey := initial.kind, initial.dedupKey
			first := func() bool {
				list := refs.Get()
				return len(list) > 0 && list[0].dedupKey == dedupKey
			}
			ui.Show(func() bool { return !first() }, viewAccordionRule)
			resolveMeta := func() session.WorkItem {
				return item.Get().resolveWith(hub, st.readTermMeta)
			}
			resolveDialog := func() session.WorkItem {
				if r, ok := findTaskRef(hub, slot.Row.Get(), kt, kind, dedupKey); ok {
					return r.resolveWith(hub, st.readTermSnap)
				}
				return initial.resolveWith(hub, st.readTermSnap)
			}
			viewTaskBoxRowWithDialog(ts, st, hub, boxKey+":"+dedupKey, resolveMeta, resolveDialog)
		})
	})
}

func viewTaskBoxRow(ts *theme.ThemeState, st *State, hub *session.Hub, key string, resolve func() session.WorkItem) {
	viewTaskBoxRowWithDialog(ts, st, hub, key, resolve, resolve)
}

func viewTaskBoxRowWithDialog(ts *theme.ThemeState, st *State, hub *session.Hub, key string, resolveMeta, resolveDialog func() session.WorkItem) {
	itemMemo := ui.NewMemoFunc(func() session.WorkItem {
		st.taskRev.Get()
		return resolveMeta()
	}, sameWorkItemFull)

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
				st.openTaskPreview(resolveDialog(), resolveDialog, mainBtn)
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
					theme.StaticIcon("square-terminal", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				case lead.provider != "" || lead.modelID != "":
					theme.ModelLogo(lead.provider, lead.modelID, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
				case lead.kind == session.WorkDispatch:
					theme.StaticIcon("clipboard-check", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				default:
					theme.StaticIcon("bot", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				}
			})
			ui.Text(func() string { return itemMemo.Get().Title }).Style(
				style.FontSize(ts.ProcessSize),
				style.FontWeight(theme.WeightMedium),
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
					style.FontSize(ts.ProcessSize),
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
			tip.Style(style.Padding(theme.Space2, theme.Space3), theme.TooltipSurface())
			itemMemo.Get()
			viewWorkMetaTip(ts, st, itemMemo)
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
						style.TextColor(theme.AccentInk),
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
					if id := resolveMeta().SessionID; id != "" {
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
			kit.NumberText(kit.NumberQuick, dur,
				style.Font(ts.BodyFont),
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
				kit.NumberQuick.EaseWidth(),
			)
		})

		type trailing struct {
			status  session.WorkItemStatus
			canStop bool
		}
		ui.DynamicOn(func() trailing {
			it := itemMemo.Get()
			return trailing{it.Status, it.Status == session.WorkRunning && it.CanStop}
		}, func(t trailing) {
			icon, col := workStatusIcon(t.status)
			if !t.canStop {
				if icon == "circle-dashed" {
					kit.Spinner(theme.IconMD, col).Style(theme.TextIcon(theme.TextMD))
				} else {
					theme.StaticIcon(icon, theme.IconMD, col).Style(theme.TextIcon(theme.TextMD))
				}
				return
			}
			kit.StatusAction(icon, col, "square", locales.ComposerStop(), style.Palette.Danger).
				Key("tstop:" + key).
				OnClick(func() { stopWorkItem(hub, resolveMeta()) })
		})
	})
}
