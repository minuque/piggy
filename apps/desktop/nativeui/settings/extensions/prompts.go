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
			ui.DynamicOn(pui.SelectedPath.Get, func(path string) {
				if path == "" || hub.Client == nil {
					return
				}
				file := loadPromptFile(st, hub, path)
				ui.Dynamic(func() {
					st.DataRev.Get()
					if row, ok := findPrompt(st.Prompts, path); ok {
						viewPromptDetail(ts, st, act, row, file)
					}
				})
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
			open:    st.PromptsUI.openDetail,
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

func viewPromptDetail(ts *theme.ThemeState, st *State, act Actions, item resourceRow, file *ui.Async[gateway.PromptFilePayload]) {
	pui := st.PromptsUI
	ui.Column().Key("prompt-detail:"+item.FilePath).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		shared.PanePadding(),
		s.Gap(theme.Space3),
	).Children(func() {
		viewDetailMeta(ts, "prompt-open-loc", item.Description, item.FilePath, filepath.Dir(item.FilePath), act.OpenPath)
		ui.Errored(func(err error, reset func()) {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFailed,
				Figure:      hairline.Query,
				Title:       locales.EmptyDetailFailedTitle(),
				Description: kit.FriendlyErrorDesc(err.Error(), locales.EmptyDetailFailedDesc()),
				Detail:      err.Error(),
				DetailLabel: locales.EmptyDetails(),
				Primary:     &kit.EmptyAction{Label: locales.CommonRetry(), Key: "prompt-retry", Retry: true, OnClick: reset},
			})
		}, func() {
			ui.Loading(func() { kit.Skeleton(kit.SkeletonCode) }, func() {
				ui.Dynamic(func() {
					raw := file.Get().Raw
					pui.MdSource.Get()
					shared.ViewDocReader(ts, act, &pui.ed, "prompt-file:"+item.FilePath, filepath.Base(item.FilePath), raw, pui.MdSource, false, "", false, false, nil)
				})
			})
		})
	})
}
