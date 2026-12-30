package extensions

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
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

func promptResource(item gateway.PromptTemplateItem) resourceRow {
	return resourceRow{
		Name:        item.Name,
		Description: item.Description,
		FilePath:    item.FilePath,
		Hint:        strings.TrimSpace(item.ArgumentHint),
		Enabled:     item.Enabled,
	}
}

func promptResources(view gateway.PromptScopePayload) ([]resourceRow, []resourceRow) {
	own := make([]resourceRow, 0, len(view.Prompts))
	for _, item := range view.Prompts {
		own = append(own, promptResource(item))
	}
	inherited := make([]resourceRow, 0, len(view.Inherited))
	for _, item := range view.Inherited {
		inherited = append(inherited, promptResource(item))
	}
	return resourceRows(own, inherited, view.Diagnostics)
}

func findPrompt(view gateway.PromptScopePayload, path string) (resourceRow, bool) {
	own, inherited := promptResources(view)
	return findResource(own, inherited, path)
}

var promptKind = resourceKind{prefix: "pr", icon: "file-code", namePrefix: "/", patch: "/api/v1/platform/prompt-settings/enabled"}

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
	_, ok := findPrompt(st.Prompts, sel)
	return ok
}

func viewPrompts(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	pui := st.PromptsUI
	ui.Show(func() bool { return promptDrillOpen(st) }, func() {
		shared.DrillPage("prompt-detail-page", 1, true, func() {
			ui.Dynamic(func() {
				st.DataRev.Get()
				if row, ok := findPrompt(st.Prompts, pui.SelectedPath.Get()); ok {
					viewPromptDetail(ts, st, hub, act, row)
				}
			})
		})
	}, func() {
		shared.DrillPage("prompt-list-page", -1, pui.listEnter, func() {
			viewPromptsList(ts, st, hub, act)
		})
	})
	viewNewPromptDialog(st, hub)
}

func viewPromptsList(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		kind := promptKind
		kind.empty = locales.PromptsEmpty()
		own, inherited := promptResources(st.Prompts)
		viewResourceList(ts, st, hub, resourceList{
			kind:    kind,
			query:   st.PromptsUI.Query,
			own:     own,
			inherit: inherited,
			open:    func(path string) { openPromptDetail(st, hub, path) },
		}, locales.PromptsSearch(), func() {
			openDirButton(act, kit.SecondaryButton(""), "prompt-open-dir", firstRoot(st.Prompts.Roots), s.Palette.Text)
			toolbarButton(kit.PrimaryButton(""), "prompt-new", "plus", locales.PromptNew(), s.Palette.AccentText, st.PromptsUI.openNew)
		})
	})
}

func viewPromptsTopActions(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		row, ok := findPrompt(st.Prompts, st.PromptsUI.SelectedPath.Get())
		if ok && row.Own && row.Status != resourceBroken {
			resourceSwitch(st, hub, promptKind, row, "prompt-detail-en:"+row.FilePath)
		}
	})
}

func viewPromptDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item resourceRow) {
	pui := st.PromptsUI
	ui.Column().Key("prompt-detail:"+item.FilePath).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		shared.PanePadding(),
		s.Gap(theme.Space3),
	).Children(func() {
		viewDetailMeta(ts, "prompt-open-loc", item.Description, item.FilePath, filepath.Dir(item.FilePath), act.OpenPath)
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
					Figure:      hairline.Query,
					Title:       locales.EmptyDetailFailedTitle(),
					Description: kit.FriendlyErrorDesc(errText, locales.EmptyDetailFailedDesc()),
					Detail:      errText,
					DetailLabel: locales.EmptyDetails(),
					Primary: &kit.EmptyAction{
						Label:   locales.CommonRetry(),
						Retry:   true,
						Busy:    pui.DetailLoading.Get,
						OnClick: func() { openPromptDetail(st, hub, item.FilePath) },
					},
				})
				return
			}
			detail := pui.Detail
			if detail == nil {
				return
			}
			pui.MdSource.Get()
			shared.ViewDocReader(ts, act, &pui.ed, "prompt-file:"+item.FilePath, filepath.Base(item.FilePath), detail.Raw, pui.MdSource, false, "", false, false, nil)
		})
	})
}
