package inspector

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

const width = 380

func View(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	t := c.Theme()
	bar := c.TitleBar()
	h := max(bar.Height, float32(42))

	ui.Column(c).Key("inspector").Width(width).FillHeight().Background(pal.SidebarBg).
		BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		ui.Row(c).Height(h).Padding(0, bar.Right+8, 0, 14).Gap(6).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow().Children(func() {
			ui.Icon(c, theme.Icon("git-compare")).Size(16, 16).TextColor(t.TextMuted)
			ui.Text(c, "变更").FontSize(13).FontWeight(600)
			if st.Diff != nil && st.Diff.Branch != "" {
				ui.Text(c, st.Diff.Branch).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1).Grow(1)
			} else {
				ui.Spacer(c)
			}
			ui.Toolbar(c, func() {
				if theme.IconButton(c, "rotate-cw", "刷新变更").Key("inspector-refresh").Disabled(st.Loading).Clicked() {
					st.Refresh(hub)
				}
				if theme.IconButton(c, "x", "关闭检查器").Key("inspector-close").Clicked() {
					st.Open = false
				}
			}).Label("检查器").Shrink(0)
		})

		files := 0
		if st.Diff != nil {
			files = len(st.Diff.Files)
		}
		if files == 0 {
			msg := "工作区没有改动"
			switch {
			case st.Loading:
				msg = "正在读取改动…"
			case st.Err != "":
				msg = st.Err
			case st.Diff == nil:
				msg = "当前目录不是 git 仓库"
			}
			ui.Text(c, msg).FontSize(12.5).TextColor(t.TextMuted).Padding(16, 14)
			return
		}

		st.Files.Key = func(i int) any { return st.Diff.Files[i].Path }
		st.Files.Label = func(i int) string { return st.Diff.Files[i].Path }
		st.Files.Selected = &st.Selected
		st.Files.SelectionColor = pal.SelectedBg
		st.Files.SelectionTextColor = t.Text
		c.Key("inspector-files")
		list := ui.List(c, &st.Files, files, func(i int) {
			f := st.Diff.Files[i]
			icon := "file-code"
			if f.Untracked {
				icon = "file-plus"
			}
			ui.Row(c).FillWidth().Padding(5, 10).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, theme.Icon(icon)).Size(14, 14).TextColor(t.TextMuted)
				ui.Text(c, f.Path).FontSize(12.5).MaxLines(1).Grow(1)
				if f.Added != nil && *f.Added > 0 {
					ui.Text(c, fmt.Sprintf("+%d", *f.Added)).FontSize(11.5).TextColor(t.Success)
				}
				if f.Deleted != nil && *f.Deleted > 0 {
					ui.Text(c, fmt.Sprintf("−%d", *f.Deleted)).FontSize(11.5).TextColor(pal.DangerSolid)
				}
			})
		}).FillWidth().MaxHeight(220).Padding(4, 4)
		if list.Changed() {
			st.LoadFile(hub, st.Selected)
		}

		ui.Column(c).FillWidth().Grow(1).BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
			switch {
			case st.FileView != nil && st.File.Omitted:
				ui.Text(c, "文件过大或是二进制，不显示内容").FontSize(12.5).TextColor(t.TextMuted).Padding(16, 14)
			case st.FileView != nil:
				c.Key("inspector-diff:" + st.File.Path)
				editor.DiffView(c, st.FileView).Fill()
			case st.Err != "":
				ui.Text(c, st.Err).FontSize(12.5).TextColor(pal.DangerSolid).Padding(16, 14)
			default:
				ui.Text(c, "选择文件查看改动").FontSize(12.5).TextColor(t.TextMuted).Padding(16, 14)
			}
		})
	})
}
