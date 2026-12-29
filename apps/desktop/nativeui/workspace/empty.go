package workspace

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewFileReaderErrorOrUnsupported(st *State, hub *session.Hub, actions Actions, relPath string) bool {
	if errText := st.FileError.Get(); errText != "" {
		if kit.ClassifyError(errText) == kit.ErrPermission {
			wf := theme.WireframeLocked
			var openDir *kit.EmptyAction
			if actions.OpenPath != nil && st.Cwd.Peek() != "" {
				targetDir := filepath.Dir(filepath.Join(st.Cwd.Peek(), filepath.FromSlash(relPath)))
				openDir = &kit.EmptyAction{
					Label:   locales.ExtOpenLocation(),
					Key:     "ws-file-open-dir",
					OnClick: func() { actions.OpenPath(targetDir) },
				}
			}
			kit.EmptyState(kit.EmptyStateSpec{
				Key:         "ws-file-no-access",
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyNoAccess,
				Wireframe:   &wf,
				Title:       locales.EmptyFileNoAccessTitle(path.Base(relPath)),
				Description: locales.EmptyFileNoAccessDesc(),
				Primary:     openDir,
				Secondary: &kit.EmptyAction{
					Label:   locales.CommonClose(),
					Key:     "ws-file-close-denied",
					OnClick: func() { st.CloseFileTab(hub, relPath) },
				},
			})
			return true
		}
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         "ws-file-failed",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFailed,
			Icon:        "circle-alert",
			Title:       locales.EmptyFileReadFailedTitle(),
			Description: kit.FriendlyErrorDesc(errText, locales.EmptyFileReadFailedDesc()),
			Detail:      errText,
			DetailLabel: locales.EmptyDetails(),
			Primary: &kit.EmptyAction{
				Label: locales.CommonRetry(),
				Key:   "ws-file-retry",
				Retry: true,
				Busy:  st.FileLoading.Get,
				OnClick: func() {
					st.OpenFile(hub, relPath, st.FileHighlightLine.Peek())
				},
			},
		})
		return true
	}
	resp := st.FileContent.Get()
	if resp == nil {
		kit.Skeleton(kit.SkeletonCode)
		return true
	}
	if resp.Binary || resp.TooLarge {
		title := locales.WorkspaceDiffBinary()
		if resp.TooLarge {
			title = locales.WorkspaceDiffTooLarge()
		}
		var openExt *kit.EmptyAction
		if st.Cwd.Peek() != "" {
			diskPath := filepath.Join(st.Cwd.Peek(), filepath.FromSlash(relPath))
			switch {
			case kit.CanOpenExternally(diskPath) && actions.OpenPath != nil:
				openExt = &kit.EmptyAction{
					Label:   locales.EmptyOpenExternal(),
					Key:     "ws-file-open-ext",
					OnClick: func() { actions.OpenPath(diskPath) },
				}
			case actions.RevealPath != nil:
				openExt = &kit.EmptyAction{
					Label:   locales.RevealInFolder(),
					Key:     "ws-file-reveal",
					OnClick: func() { actions.RevealPath(diskPath) },
				}
			case actions.OpenPath != nil:
				openExt = &kit.EmptyAction{
					Label:   locales.RevealInFolder(),
					Key:     "ws-file-reveal",
					OnClick: func() { actions.OpenPath(diskPath) },
				}
			}
		}
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         "ws-file-unsupported",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFirstUse,
			Icon:        "file-code",
			Title:       title,
			Description: locales.EmptyFilePreviewUnsupportedDesc(),
			Secondary:   openExt,
		})
		return true
	}
	return false
}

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
			Icon:        "circle-alert",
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
			Icon:        "git-compare",
			Title:       locales.WorkspaceDiffNotGit(),
			Description: locales.EmptyGitNotRepoDesc(),
		})
	case len(files) == 0 && q != "":
		kit.NoResults(kit.NoResultsSpec{
			Key:         "ws-git-no-match",
			Title:       locales.EmptyGitFilterNoMatchTitle(q),
			Description: locales.EmptyGitFilterNoMatchDesc(),
			ClearKey:    "ws-git-clear-filter",
			OnClear:     func() { st.GitSearchQuery.Set("") },
		})
	case len(files) == 0:
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         "ws-git-clean",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyAllDone,
			Icon:        "git-compare",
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
