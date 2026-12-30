package contextview

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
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
			Figure:      hairline.Query,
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
		var searchAll *kit.EmptyAction
		if activeTab.Get() != previewTabAll {
			searchAll = &kit.EmptyAction{
				Label:   locales.EmptySearchAll(),
				Key:     "context-preview-search-all",
				OnClick: func() { activeTab.Set(previewTabAll) },
			}
		}
		kit.NoResults(kit.NoResultsSpec{
			Key:         "context-preview-no-match",
			Title:       locales.EmptyContextSearchNoMatch(q),
			Description: locales.EmptyContextSearchNoMatchDesc(),
			ClearKey:    "context-preview-clear-search",
			OnClear:     func() { filter.Set("") },
			Secondary:   searchAll,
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
		Figure:      hairline.Riffle,
		Title:       locales.ContextPreviewEmpty(),
		Description: locales.EmptyContextTabEmptyDesc(),
		Secondary:   viewAll,
	})
}
