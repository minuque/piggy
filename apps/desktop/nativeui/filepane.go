package nativeui

import (
	"context"
	"fmt"
	"os/exec"
	"path"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type FilePaneState struct {
	Open         bool
	Tab          int
	DirPath      string
	Entries      []DirectoryEntry
	LoadingDir   bool
	Diff         *GitDiff
	LoadingDiff  bool
	SearchQuery  string
	SearchHits   []ContentSearchMatch
	Searching    bool
	SelectedFile string
	FileContent  *FileTextResponse
	LoadingFile  bool
	DiffMode     bool
	SplitDiff    bool
	EditorState  editor.State
	DiffState    *editor.DiffState
}

func (w *Workbench) toggleFilePane() {
	w.filePane.Open = !w.filePane.Open
	if w.filePane.Open {
		w.refreshFilePane()
	}
}

func (w *Workbench) refreshFilePane() {
	cwd := w.activeCwd()
	if cwd == "" || w.client == nil {
		return
	}
	w.loadDirectory(cwd, w.filePane.DirPath)
	w.loadGitDiff(cwd)
}

func (w *Workbench) loadDirectory(cwd, relPath string) {
	if w.client == nil || cwd == "" {
		return
	}
	w.filePane.LoadingDir = true
	w.filePane.DirPath = relPath
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		entries, err := w.client.ListDirectory(ctx, cwd, relPath)
		w.runUI(func() {
			w.filePane.LoadingDir = false
			if err == nil {
				w.filePane.Entries = entries
			}
		})
	}()
}

func (w *Workbench) loadGitDiff(cwd string) {
	if w.client == nil || cwd == "" {
		return
	}
	w.filePane.LoadingDiff = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		diff, err := w.client.GitDiff(ctx, cwd)
		w.runUI(func() {
			w.filePane.LoadingDiff = false
			if err == nil {
				w.filePane.Diff = diff
			}
		})
	}()
}

func (w *Workbench) runContentSearch() {
	cwd := w.activeCwd()
	q := strings.TrimSpace(w.filePane.SearchQuery)
	if cwd == "" || q == "" || w.client == nil {
		w.filePane.SearchHits = nil
		return
	}
	w.filePane.Searching = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		resp, err := w.client.SearchContent(ctx, cwd, q)
		w.runUI(func() {
			w.filePane.Searching = false
			if err == nil && resp != nil {
				w.filePane.SearchHits = resp.Matches
			}
		})
	}()
}

func readGitBaseFile(cwd, relPath, baseRef string) string {
	ref := strings.TrimSpace(baseRef)
	if ref == "" {
		ref = "HEAD"
	}
	spec := ref + ":" + strings.ReplaceAll(relPath, "\\", "/")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", cwd, "show", spec)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func (w *Workbench) openPaneFile(relPath string, asDiff bool) {
	cwd := w.activeCwd()
	if cwd == "" || relPath == "" || w.client == nil {
		return
	}
	w.filePane.SelectedFile = relPath
	w.filePane.LoadingFile = true
	w.filePane.DiffMode = asDiff
	w.filePane.FileContent = nil
	baseRef := "HEAD"
	if w.filePane.Diff != nil && w.filePane.Diff.Base != nil && *w.filePane.Diff.Base != "" {
		baseRef = *w.filePane.Diff.Base
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		resp, err := w.client.ReadFileText(ctx, cwd, relPath)
		var oldText string
		if asDiff {
			oldText = readGitBaseFile(cwd, relPath, baseRef)
		}
		w.runUI(func() {
			w.filePane.LoadingFile = false
			if err != nil {
				w.noticeText = "读取文件失败：" + err.Error()
				w.noticeKind = "error"
				return
			}
			w.filePane.FileContent = resp
			if resp == nil || resp.Binary || resp.TooLarge {
				return
			}
			lang := editor.LanguageFor(relPath)
			if asDiff {
				oldBuf := editor.NewBuffer(oldText)
				newBuf := editor.NewBuffer(resp.Content)
				oldBuf.SetLanguage(lang)
				newBuf.SetLanguage(lang)
				layout := editor.DiffUnified
				if w.filePane.SplitDiff {
					layout = editor.DiffSplit
				}
				w.filePane.DiffState = &editor.DiffState{
					Old:    oldBuf,
					New:    newBuf,
					Layout: layout,
				}
			} else {
				buf := editor.NewBuffer(resp.Content)
				buf.SetLanguage(lang)
				w.filePane.EditorState = editor.State{
					Buffer:   buf,
					ReadOnly: true,
					SoftWrap: true,
				}
			}
		})
	}()
}

func (w *Workbench) viewFilePane(c *ui.Context, pal Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	h := max(bar.Height, float32(42))

	ui.Column(c).Width(420).FillHeight().Background(pal.SidebarBg).
		BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		ui.Row(c).Height(h).Padding(0, 12).Gap(8).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			c.Key("filepane-tabs")
			if ui.Segmented(c, &w.filePane.Tab, "变更", "文件", "搜索").Changed() {
				if w.filePane.Tab == 0 {
					w.loadGitDiff(w.activeCwd())
				} else if w.filePane.Tab == 1 && len(w.filePane.Entries) == 0 {
					w.loadDirectory(w.activeCwd(), w.filePane.DirPath)
				}
			}
			ui.Spacer(c)
			if ui.Button(c, "刷新").Key("filepane-refresh").Padding(3, 8).Clicked() {
				w.refreshFilePane()
			}
			if ui.Button(c, "关闭").Key("filepane-close").Padding(3, 8).Clicked() {
				w.filePane.Open = false
			}
		})

		if w.filePane.SelectedFile != "" {
			w.viewFilePaneDetail(c, pal)
			return
		}

		switch w.filePane.Tab {
		case 0:
			w.viewDiffList(c, pal)
		case 1:
			w.viewDirBrowser(c, pal)
		case 2:
			w.viewContentSearch(c, pal)
		}
	})
}

func (w *Workbench) viewDiffList(c *ui.Context, pal Palette) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(8, 10).Gap(6).Children(func() {
		if w.filePane.LoadingDiff {
			ui.Text(c, "正在读取 Git 变更…").FontSize(12.5).TextColor(t.TextMuted).Padding(8)
			return
		}
		if w.filePane.Diff == nil || len(w.filePane.Diff.Files) == 0 {
			ui.Text(c, "当前工作区无未合并变更").FontSize(12.5).TextColor(t.TextMuted).Padding(8)
			return
		}
		ui.Row(c).Padding(2, 6).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "分支 "+w.filePane.Diff.Branch).FontSize(12).FontWeight(600)
			ui.Text(c, fmt.Sprintf("%d 个文件", len(w.filePane.Diff.Files))).FontSize(11.5).TextColor(t.TextMuted)
		})
		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Gap(3).Children(func() {
				for _, f := range w.filePane.Diff.Files {
					row := ui.Row(c).Key("diff:" + f.Path).FillWidth().Padding(6, 8).Radius(6).
						Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if row.Hovered() {
							p.Fill(r, pal.HoverBg, 6)
						}
					})
					row.Children(func() {
						ui.Text(c, f.Path).FontSize(12.5).MaxLines(1).Grow(1)
						if f.Untracked {
							ui.Text(c, "新增").FontSize(11).TextColor(t.Success)
						} else {
							if f.Added != nil && *f.Added > 0 {
								ui.Text(c, fmt.Sprintf("+%d", *f.Added)).FontSize(11).TextColor(t.Success)
							}
							if f.Deleted != nil && *f.Deleted > 0 {
								ui.Text(c, fmt.Sprintf("-%d", *f.Deleted)).FontSize(11).TextColor(pal.DangerSolid)
							}
						}
					})
					if row.Clicked() {
						w.openPaneFile(f.Path, true)
					}
				}
			})
		})
	})
}

func (w *Workbench) viewDirBrowser(c *ui.Context, pal Palette) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(8, 10).Gap(6).Children(func() {
		ui.Row(c).Padding(2, 4).Gap(6).AlignItems(ui.Center).Children(func() {
			if w.filePane.DirPath != "" {
				if ui.Button(c, "上级").Key("dir-up").Padding(2, 8).Clicked() {
					parent := path.Dir(w.filePane.DirPath)
					if parent == "." {
						parent = ""
					}
					w.loadDirectory(w.activeCwd(), parent)
				}
			}
			label := "/"
			if w.filePane.DirPath != "" {
				label = w.filePane.DirPath
			}
			ui.Text(c, label).FontSize(12).TextColor(t.TextMuted).MaxLines(1).Grow(1)
		})
		if w.filePane.LoadingDir {
			ui.Text(c, "加载目录…").FontSize(12.5).TextColor(t.TextMuted).Padding(8)
			return
		}
		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				for _, entry := range w.filePane.Entries {
					rel := entry.Name
					if w.filePane.DirPath != "" {
						rel = w.filePane.DirPath + "/" + entry.Name
					}
					row := ui.Row(c).Key("dir:" + rel).FillWidth().Padding(6, 8).Radius(6).
						Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if row.Hovered() {
							p.Fill(r, pal.HoverBg, 6)
						}
					})
					row.Children(func() {
						tag := "文件"
						if entry.Kind == "directory" {
							tag = "目录"
						}
						ui.Text(c, tag).FontSize(11).TextColor(t.TextMuted)
						ui.Text(c, entry.Name).FontSize(12.5).MaxLines(1).Grow(1)
					})
					if row.Clicked() {
						if entry.Kind == "directory" {
							w.loadDirectory(w.activeCwd(), rel)
						} else {
							w.openPaneFile(rel, false)
						}
					}
				}
			})
		})
	})
}

func (w *Workbench) viewContentSearch(c *ui.Context, pal Palette) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(8, 10).Gap(8).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			c.Key("filepane-search")
			in := ui.TextInput(c, &w.filePane.SearchQuery).Placeholder("在工作区中搜索文本…").Grow(1)
			if in.Submitted() {
				w.runContentSearch()
			}
			if ui.PrimaryButton(c, "搜索").Padding(4, 10).Clicked() {
				w.runContentSearch()
			}
		})
		if w.filePane.Searching {
			ui.Text(c, "搜索中…").FontSize(12.5).TextColor(t.TextMuted).Padding(6)
			return
		}
		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				for idx, hit := range w.filePane.SearchHits {
					row := ui.Column(c).Key(fmt.Sprintf("hit:%d:%s:%d", idx, hit.Path, hit.Line)).
						FillWidth().Padding(6, 8).Radius(6).Gap(2).Cursor(ui.CursorPointer)
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if row.Hovered() {
							p.Fill(r, pal.HoverBg, 6)
						}
					})
					row.Children(func() {
						ui.Text(c, fmt.Sprintf("%s:%d", hit.Path, hit.Line)).FontSize(11.5).FontWeight(600).TextColor(t.Accent).MaxLines(1)
						ui.Text(c, strings.TrimSpace(hit.Text)).FontSize(12).TextColor(t.TextMuted).MaxLines(1)
					})
					if row.Clicked() {
						w.openPaneFile(hit.Path, false)
					}
				}
			})
		})
	})
}

func (w *Workbench) viewFilePaneDetail(c *ui.Context, pal Palette) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Children(func() {
		ui.Row(c).Padding(6, 10).Gap(6).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(pal.BorderSubtle).Children(func() {
			if ui.Button(c, "返回").Key("file-back").Padding(3, 8).Clicked() {
				w.filePane.SelectedFile = ""
				w.filePane.DiffState = nil
			}
			ui.Text(c, w.filePane.SelectedFile).FontSize(12).FontWeight(600).MaxLines(1).Grow(1)
			if w.filePane.DiffMode && w.filePane.DiffState != nil {
				modeText := "分栏"
				if w.filePane.SplitDiff {
					modeText = "合并"
				}
				if ui.Button(c, modeText).Key("diff-layout-toggle").Padding(3, 8).Clicked() {
					w.filePane.SplitDiff = !w.filePane.SplitDiff
					if w.filePane.SplitDiff {
						w.filePane.DiffState.Layout = editor.DiffSplit
					} else {
						w.filePane.DiffState.Layout = editor.DiffUnified
					}
				}
			}
		})

		if w.filePane.LoadingFile {
			ui.Text(c, "正在读取内容…").FontSize(12.5).TextColor(t.TextMuted).Padding(12)
			return
		}
		if w.filePane.FileContent == nil {
			return
		}
		if w.filePane.FileContent.Binary {
			ui.Text(c, "二进制文件暂不支持文本预览").FontSize(12.5).TextColor(t.TextMuted).Padding(12)
			return
		}
		if w.filePane.FileContent.TooLarge {
			ui.Text(c, "文件超过文本预览大小上限").FontSize(12.5).TextColor(t.TextMuted).Padding(12)
			return
		}
		if w.filePane.DiffMode && w.filePane.DiffState != nil {
			editor.DiffView(c, w.filePane.DiffState).Grow(1).FillWidth()
			return
		}
		editor.View(c, &w.filePane.EditorState).Grow(1).FillWidth()
	})
}
