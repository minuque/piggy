package composer

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	footerFoldLabelsWidth = float32(460)
	footerBranchMaxWide   = float32(200)
	footerBranchMaxNarrow = float32(110)
)

func branchDisplay(git gateway.WorkspaceGit) string {
	b := strings.TrimSpace(git.Branch)
	if git.Detached && len(b) > 7 {
		return b[:7]
	}
	return b
}

func branchAriaLabel(git gateway.WorkspaceGit) string {
	name := branchDisplay(git)
	switch {
	case git.Worktree:
		return name + " · " + locales.ComposerBranchWorktree() + " · " + locales.ComposerOpenGit()
	case git.Detached:
		return name + " · " + locales.ComposerBranchDetached() + " · " + locales.ComposerOpenGit()
	default:
		return name + " · " + locales.ComposerOpenGit()
	}
}

func foldsLabels(row ui.Element) func() bool {
	size := row.Size()
	return func() bool {
		w := size.Get().Width
		return w > 0 && w < footerFoldLabelsWidth
	}
}

func viewFooter(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, cardAnchor ui.Element) {
	row := ui.Row().Key("composer-footer")
	narrow := foldsLabels(row)
	inSession := func() bool { return !st.HomeMode.Get() }
	row.Style(
		s.Width(s.Fill),
		s.Height(theme.ControlSM),
		s.MarginTop(theme.Space2),
		s.Padding(0, theme.Space3, 0, theme.Space2),
		s.Gap(theme.Space1),
		s.Align(s.Center),
	).Children(func() {
		ui.Show(func() bool { return inSession() && st.ActiveCwdSig.Get() != "" }, func() {
			viewFooterProject(st, act, narrow)
		})
		ui.Show(func() bool { return inSession() && st.ActiveCwdSig.Get() != "" && st.HasWorkspaceGitSig.Get() }, func() {
			viewFooterBranch(ts, st, hub, act, narrow)
		})
		ui.Spacer()
		ui.Show(st.ShellMode, func() {
			viewShellFooterHints(ts, st, hub)
		})
		ui.Show(func() bool { return inSession() && !st.ShellMode() }, func() {
			viewStashFooterButton(ts, st, hub, cardAnchor)
			viewModelPicker(ts, st, hub, act.OpenProviders, act.QuotaWarning, narrow)
			if act.RenderContextRing != nil {
				ui.Box().Style(s.Width(theme.ControlSM), s.Height(theme.ControlSM), s.Justify(s.Center), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					act.RenderContextRing()
				})
			}
		})
	})
}

func viewFooterProject(st *State, act Actions, narrow func() bool) {
	projectName := func() string {
		if st.NoProjectSig.Get() {
			return session.ProjectName("")
		}
		return session.ProjectName(st.ActiveCwdSig.Get())
	}
	btn := ui.ButtonBase().Key("composer-footer-project").
		Label(func() string { return projectName() + " · " + locales.ComposerOpenFiles() }).
		Tooltip(func() string { return st.ActiveCwdSig.Get() }).
		Style(
			s.Height(theme.ControlSM),
			s.Padding(0, theme.Space2),
			s.Gap(theme.Space1),
			s.Radius(theme.RadiusMD),
			s.Align(s.Center),
			s.NoShrink(true),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
		if act.OpenFiles != nil {
			act.OpenFiles()
		}
	})
	btn.Children(func() {
		ui.Show(st.NoProjectSig.Get, func() {
			theme.StaticIconFor(btn, "message-square-dashed", theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.TextIcon(theme.TextMD))
		}, func() {
			theme.StaticIconFor(btn, "folder", theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.TextIcon(theme.TextMD))
		})
		ui.Show(func() bool { return !narrow() }, func() {
			ui.Text(projectName).Style(
				theme.Text(theme.TextMD),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
				s.MaxWidth(160),
			)
		})
	})
}

func viewFooterBranch(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, narrow func() bool) {
	showDiff := func(on bool) {
		st.GitDiffOpen.Set(on)
		if on {
			st.RequestGitDiff(hub, st.ActiveCwdSig.Peek())
		}
	}
	btn := ui.ButtonBase().Key("composer-footer-branch").
		Label(func() string { return branchAriaLabel(st.WorkspaceGitSig.Get()) }).
		Style(
			s.Height(theme.ControlSM),
			s.Padding(0, theme.Space2),
			s.Gap(theme.Space1),
			s.Radius(theme.RadiusMD),
			s.Align(s.Center),
			s.MinWidth(0),
			s.Shrink(1),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
			s.Background(func() s.Color {
				if st.GitDiffOpen.Get() {
					return theme.HoverBg
				}
				return s.Transparent
			}),
		).
		OnFocus(showDiff).
		OnClick(func() {
			st.GitDiffOpen.Set(false)
			if act.OpenGit != nil {
				act.OpenGit()
			}
		})
	btn.OnHover(showDiff)
	btn.Children(func() {
		theme.StaticIconFor(btn, "git-branch", theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.TextIcon(theme.TextMD))
		ui.Text(func() string { return branchDisplay(st.WorkspaceGitSig.Get()) }).Style(
			theme.Text(theme.TextMD),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
			s.MinWidth(0),
			s.MaxWidth(func() float32 {
				if narrow() {
					return footerBranchMaxNarrow
				}
				return footerBranchMaxWide
			}),
		)
		ui.Show(func() bool { return st.WorkspaceGitSig.Get().Worktree }, func() {
			ui.Box().Style(
				s.Padding(0, theme.Space1),
				s.Radius(theme.RadiusXS),
				s.Background(theme.HoverBg),
				s.NoShrink(true),
			).Children(func() {
				ui.Text(locales.ComposerBranchWorktree()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		})
		ui.Show(func() bool { return st.WorkspaceGitSig.Get().Detached }, func() {
			ui.Box().Style(
				s.Padding(0, theme.Space1),
				s.Radius(theme.RadiusXS),
				s.Background(theme.HoverBg),
				s.NoShrink(true),
			).Children(func() {
				ui.Text(locales.ComposerBranchDetached()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		})
	})

	ui.Show(func() bool { return st.GitDiffOpen.Get() && st.GitDiffSig.Get() != nil }, func() {
		ui.AttachTo(btn, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: theme.Space2}, func(panel ui.Element) {
			panel.Key("composer-git-diff-popover").IgnoreInput(true).Style(
				s.Direction(s.Horizontal),
				s.Height(theme.ControlLG),
				s.Padding(0, theme.Space3),
				theme.PopoverSurface(),
				s.Align(s.Center),
				s.Gap(theme.Space2),
			)
			panel.Children(func() {
				ui.DynamicOn(st.GitDiffSig.Get, func(diff *gateway.GitDiff) {
					if diff == nil {
						return
					}
					totals := diff.Totals()
					if totals.Files == 0 {
						ui.Text(locales.ComposerGitNoChanges()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true))
					} else {
						ui.Text(locales.ComposerGitDiffFiles(totals.Files)).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Text), s.SingleLine(true), s.NoShrink(true))
						if totals.Added > 0 || totals.Deleted > 0 {
							kit.DiffPair(ts, func() int { return totals.Added }, func() int { return totals.Deleted })
						}
					}
					if diff.Ahead > 0 {
						ui.Text(fmt.Sprintf("↑%d", diff.Ahead)).
							Label(locales.ComposerGitAhead(diff.Ahead)).
							Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true))
					}
					if diff.Behind > 0 {
						ui.Text(fmt.Sprintf("↓%d", diff.Behind)).
							Label(locales.ComposerGitBehind(diff.Behind)).
							Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true))
					}
				})
			})
		})
	})
}

func viewEditingQueuedBanner(st *State, hub *session.Hub) {
	ui.Show(st.EditingQueueSig.Get, func() {
		ui.Row().Key("composer-editing-queued").Style(
			s.Width(s.Fill),
			s.Padding(theme.Space2, theme.Space4),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(theme.BorderSubtle),
			s.NoShrink(true),
		).Children(func() {
			theme.StaticIcon("square-pen", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
			ui.Text(func() string {
				idx := st.EditingQueueIndexSig.Get()
				if idx <= 0 {
					idx = 1
				}
				return locales.ComposerEditingQueued(idx)
			}).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			ui.Spacer()
			cancel := ui.ButtonBase().Key("composer-cancel-queue-edit").
				Label(locales.CommonCancel()).
				Style(
					s.Gap(theme.Space1),
					s.Padding(0, theme.Space1),
					s.Radius(theme.RadiusXS),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(func() {
				hub.CancelQueueEdit()
			})
			cancel.Children(func() {
				ui.Text(locales.CommonCancel()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				kit.KeyCap("Esc")
			})
		})
	})
}
