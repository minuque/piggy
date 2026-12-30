package workspace

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewGitEmptyPanel(st *State, hub *session.Hub, files []gateway.GitDiffFile) {
	diff := st.GitDiff.Get()
	errText := st.GitError.Get()
	q := strings.TrimSpace(st.GitSearchQuery.Get())
	switch {
	case st.GitLoading.Get() && diff == nil:
		kit.Skeleton(kit.SkeletonDiffCards)
	case errText != "":
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         "ws-git-failed",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFailed,
			Figure:      hairline.Branches,
			Title:       locales.EmptyGitFailedTitle(),
			Description: kit.FriendlyErrorDesc(errText, locales.EmptyGitFailedDesc()),
			Detail:      errText,
			DetailLabel: locales.EmptyDetails(),
			Primary: &kit.EmptyAction{
				Label: locales.CommonRetry(),
				Key:   "ws-git-retry",
				Retry: true,
				Busy:  st.GitLoading.Get,
				OnClick: func() {
					st.RefreshGit(hub)
				},
			},
		})
	case diff == nil:
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         "ws-git-not-repo",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFirstUse,
			Figure:      hairline.Branches,
			Title:       locales.WorkspaceDiffNotGit(),
			Description: locales.EmptyGitNotRepoDesc(),
		})
	case len(files) == 0 && q != "":
		var onClear func()
		var clearKey string
		if !st.TreeOpen.Get() {
			clearKey = "ws-git-clear-filter"
			onClear = func() { st.GitSearchQuery.Set("") }
		}
		kit.NoResults(kit.NoResultsSpec{
			Key:         "ws-git-no-match",
			Title:       locales.EmptyGitFilterNoMatchTitle(q),
			Description: locales.EmptyGitFilterNoMatchDesc(),
			ClearKey:    clearKey,
			OnClear:     onClear,
		})
	case len(files) == 0:
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         "ws-git-clean",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyAllDone,
			Figure:      hairline.Branches,
			Title:       locales.WorkspaceDiffEmpty(),
			Description: locales.EmptyGitCleanDesc(),
		})
	}
}

func viewGitDiffBody(st *State, hub *session.Hub, actions Actions, entry *gitFileEntry, p string, diffState func(*gitFileEntry, string) *editor.DiffState) {
	switch {
	case entry == nil || entry.loading:
		kit.Skeleton(kit.SkeletonCompactCard)
	case entry.errText != "":
		ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space2)).Children(func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:  kit.EmptyCard,
				Kind:  kit.EmptyFailed,
				Icon:  "circle-alert",
				Title: locales.EmptyGitFileFailedTitle(),
				Primary: &kit.EmptyAction{
					Label: locales.CommonRetry(),
					Retry: true,
					OnClick: func() {
						st.LoadGitFileDiff(hub, p)
					},
				},
			})
		})
	case entry.resp != nil && entry.resp.Binary:
		kit.EmptyState(kit.EmptyStateSpec{Size: kit.EmptyRow, Kind: kit.EmptyFirstUse, Title: locales.WorkspaceDiffBinary()})
	case entry.resp != nil && entry.resp.TooLarge:
		kit.EmptyState(kit.EmptyStateSpec{Size: kit.EmptyRow, Kind: kit.EmptyFirstUse, Title: locales.WorkspaceDiffTooLarge()})
	default:
		if d := diffState(entry, p); d != nil {
			bindDiffCite(st, d, p, st.gitFileCacheKey(st.Cwd.Peek(), st.GitBase.Peek(), st.GitCommit.Peek(), p), actions)
			editor.DiffView(d).Key("dv:" + p).Style(style.Width(style.Fill))
		}
	}
}
