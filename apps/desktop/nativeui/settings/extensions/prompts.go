package extensions

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func promptDrillOpen(st *State) bool {
	pui := st.PromptsUI
	if pui == nil {
		return false
	}
	st.DataRev.Get()
	sel := pui.SelectedPath.Get()
	if sel == "" {
		return false
	}
	_, _, ok := findPromptItem(st.Prompts, sel)
	return ok
}

func viewPrompts(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	pui := st.PromptsUI
	ui.Show(func() bool { return promptDrillOpen(st) }, func() {
		shared.DrillPage("prompt-detail-page", 1, true, func() {
			ui.Dynamic(func() {
				st.DataRev.Get()
				sel := pui.SelectedPath.Get()
				if item, _, ok := findPromptItem(st.Prompts, sel); ok {
					viewPromptDetail(ts, st, hub, act, item)
				}
			})
		})
	}, func() {
		shared.DrillPage("prompt-list-page", -1, pui.listEnter, func() {
			viewPromptsList(ts, st, hub)
		})
	})
}

func viewPromptsTopActions(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	pui := st.PromptsUI
	ui.Dynamic(func() {
		st.DataRev.Get()
		sel := pui.SelectedPath.Get()
		if sel == "" {
			return
		}
		item, own, ok := findPromptItem(st.Prompts, sel)
		if !ok {
			return
		}
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			if act.OpenPath != nil {
				target := filepath.Dir(item.FilePath)
				kit.SecondaryButton(locales.ExtOpenLocation()).Key("prompt-open-loc:" + item.FilePath).OnClick(func() {
					act.OpenPath(target)
				})
			}
			if own {
				en := ui.NewSignal(item.Enabled)
				ui.Switch(en, "").
					Key("prompt-detail-en:" + item.FilePath).
					Label("/" + item.Name).
					OnChange(func() {
						patchScoped(st, hub, "/api/v1/platform/prompt-settings/enabled", map[string]any{
							"scope":    st.Scope(hub),
							"filePath": item.FilePath,
							"enabled":  en.Peek(),
						})
					})
			}
		})
	})
}

func viewPromptsList(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.ScrollView().Key("prompts-list-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space4, theme.Space7, theme.Space7, theme.Space7), s.Gap(theme.Space4)).Children(func() {
			viewDiagnosticsGroup(st.Prompts.Diagnostics)

			prompts := make([]func(), 0, len(st.Prompts.Prompts))
			for _, prompt := range st.Prompts.Prompts {
				item := prompt
				prompts = append(prompts, func() {
					viewPromptRow(ts, st, hub, item, true)
				})
			}
			shared.GroupWithEmpty(locales.PromptsCount(len(st.Prompts.Prompts)), nil, prompts, func() {
				var act *kit.EmptyAction
				if len(st.Prompts.Inherited) > 0 {
					act = &kit.EmptyAction{
						Label:   locales.ExtManageGlobal(),
						Key:     "pr-empty-global",
						OnClick: func() { st.SelectScope(hub, "") },
					}
				}
				kit.EmptyState(kit.EmptyStateSpec{
					Size:    kit.EmptyRow,
					Kind:    kit.EmptyFirstUse,
					Title:   locales.PromptsEmpty(),
					Primary: act,
				})
			})

			if len(st.Prompts.Inherited) > 0 {
				inh := make([]func(), 0, len(st.Prompts.Inherited))
				for _, prompt := range st.Prompts.Inherited {
					item := prompt
					inh = append(inh, func() {
						viewPromptRow(ts, st, hub, item, false)
					})
				}
				shared.Group(locales.PromptsInheritedCount(len(st.Prompts.Inherited)), func() {
					kit.SecondaryButton(locales.ExtManageGlobal()).Key("pr-go-global").OnClick(func() {
						st.SelectScope(hub, "")
					})
				}, inh, "")
			}
		})
	})
}

func viewPromptRow(ts *theme.ThemeState, st *State, hub *session.Hub, item gateway.PromptTemplateItem, own bool) {
	ui.Row().Key("pr:"+item.FilePath).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space3),
		s.Align(s.Center),
		s.Hover(s.Background(theme.HoverBg)),
	).Children(func() {
		head := ui.Row().Key("pr-head:"+item.FilePath).Label("/"+item.Name).Role(ui.RoleListItem).Focusable().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Gap(theme.Space3),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
		).OnClick(func() {
			openPromptDetail(st, hub, item)
		})
		head.Children(func() {
			shared.IconBox("file-code", 30, 16, 8)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
					kit.CutTip(ui.Text("/"+item.Name).Style(theme.Text(theme.TextLG), s.FontWeight(500), s.MaxLines(1)))
					if strings.TrimSpace(item.ArgumentHint) != "" {
						shared.Chip(item.ArgumentHint, s.Palette.TextMuted, s.Palette.SurfaceHover, true, ts)
					}
				})
				if strings.TrimSpace(item.Description) != "" {
					ui.Text(item.Description).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				}
			})
		})
		if own {
			en := ui.NewSignal(item.Enabled)
			ui.Switch(en, "").
				Key("pr-en:" + item.FilePath).
				Label("/" + item.Name).
				OnChange(func() {
					patchScoped(st, hub, "/api/v1/platform/prompt-settings/enabled", map[string]any{
						"scope":    st.Scope(hub),
						"filePath": item.FilePath,
						"enabled":  en.Peek(),
					})
				})
			return
		}
		label, col := locales.CommonDisabled(), s.Palette.TextMuted
		if item.Enabled {
			label, col = locales.CommonEnabled(), s.Palette.Success
		}
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(col))
	})
}

func viewPromptDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.PromptTemplateItem) {
	pui := st.PromptsUI
	_, own, _ := findPromptItem(st.Prompts, item.FilePath)
	ui.Column().Key("prompt-detail:"+item.FilePath).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Padding(theme.Space4, theme.Space6, theme.Space5, theme.Space6),
		s.Gap(theme.Space3),
	).Children(func() {
		ui.Dynamic(func() {
			pui.DetailRev.Get()
			shared.ViewDocHeader(ts, "file-code", "/"+item.Name, item.Description, item.FilePath, func() {
				if !own {
					shared.DocInheritedChip(ts)
				}
				if strings.TrimSpace(item.ArgumentHint) != "" {
					shared.Chip(item.ArgumentHint, s.Palette.TextMuted, s.Palette.SurfaceHover, true, ts)
				}
				shared.DocStateChip(ts, item.Enabled)
			})
		})
		ui.Dynamic(func() {
			pui.DetailRev.Get()
			if pui.DetailLoading.Get() {
				kit.Skeleton(kit.SkeletonCode)
				return
			}
			if errText := pui.DetailError.Get(); errText != "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFailed,
					Icon:        "circle-alert",
					Title:       locales.EmptyDetailFailedTitle(),
					Description: kit.FriendlyErrorDesc(errText, locales.EmptyDetailFailedDesc()),
					Detail:      errText,
					DetailLabel: locales.EmptyDetails(),
					Primary: &kit.EmptyAction{
						Label:   locales.CommonRetry(),
						Retry:   true,
						Busy:    pui.DetailLoading.Get,
						OnClick: func() { openPromptDetail(st, hub, item) },
					},
				})
				return
			}
			detail := pui.Detail
			if detail == nil {
				return
			}
			pui.MdSource.Get()
			shared.ViewDocReader(ts, act, &pui.ed, "prompt-file:"+item.FilePath, filepath.Base(item.FilePath), detail.Raw, pui.MdSource, false, "", false, false)
		})
	})
}
