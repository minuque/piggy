package contextview

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewPreviewDetailEmpty(
	preview *ui.Signal[*gateway.ContextUsagePreview],
	loading *ui.Signal[bool],
	failed *ui.Signal[string],
	filter *ui.Signal[string],
	activeTab *ui.Signal[string],
	onRetry func(),
) {
	if loading.Get() && preview.Get() == nil {
		kit.Skeleton(kit.SkeletonCode)
		return
	}
	if errText := failed.Get(); errText != "" {
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         "context-preview-failed",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFailed,
			Icon:        "circle-alert",
			Title:       locales.EmptyContextFailedTitle(),
			Description: kit.FriendlyErrorDesc(errText, locales.EmptyContextFailedDesc()),
			Detail:      errText,
			DetailLabel: locales.EmptyDetails(),
			Primary: &kit.EmptyAction{
				Label:   locales.CommonRetry(),
				Key:     "context-preview-retry",
				Retry:   true,
				Busy:    loading.Get,
				OnClick: onRetry,
			},
		})
		return
	}
	if preview.Get() == nil {
		return
	}
	if q := strings.TrimSpace(filter.Get()); q != "" {
		wf := theme.WireframeNoResults
		var searchAll *kit.EmptyAction
		if activeTab.Get() != previewTabAll {
			searchAll = &kit.EmptyAction{
				Label:   locales.EmptySearchAll(),
				Key:     "context-preview-search-all",
				OnClick: func() { activeTab.Set(previewTabAll) },
			}
		}
		kit.EmptyState(kit.EmptyStateSpec{
			Key:          "context-preview-no-match",
			Size:         kit.EmptyPage,
			Kind:         kit.EmptyNoResults,
			Wireframe:    &wf,
			Title:        locales.EmptyContextSearchNoMatch(q),
			Description:  locales.EmptyContextSearchNoMatchDesc(),
			LiveAnnounce: true,
			Primary: &kit.EmptyAction{
				Label:   locales.CommonClearSearch(),
				Key:     "context-preview-clear-search",
				OnClick: func() { filter.Set("") },
			},
			Secondary: searchAll,
		})
		return
	}
	var viewAll *kit.EmptyAction
	if activeTab.Get() != previewTabAll {
		viewAll = &kit.EmptyAction{
			Label:   locales.EmptyViewAll(),
			Key:     "context-preview-view-all",
			OnClick: func() { activeTab.Set(previewTabAll) },
		}
	}
	kit.EmptyState(kit.EmptyStateSpec{
		Key:         "context-preview-empty",
		Size:        kit.EmptyPage,
		Kind:        kit.EmptyFirstUse,
		Icon:        "layers",
		Title:       locales.ContextPreviewEmpty(),
		Description: locales.EmptyContextTabEmptyDesc(),
		Secondary:   viewAll,
	})
}
