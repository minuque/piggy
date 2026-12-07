package nativeui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func (w *Workbench) viewHeader(c *ui.Context, pal theme.Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	h := max(bar.Height, float32(42))

	rightPad := bar.Right + 8
	if w.inspector.Open {
		rightPad = 8
	}

	ui.Row(c).Height(h).Padding(0, rightPad, 0, 12).Gap(8).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow().Children(func() {
		if !w.sidebar.Open {
			ui.Toolbar(c, func() {
				if theme.IconButton(c, "panel-left-open", "展开侧栏").Key("toggle-sidebar").Clicked() {
					w.sidebar.Open = true
				}
			}).Label("侧栏").Shrink(0)
		}

		title := "未选择会话"
		if w.hub.Transcript != nil && w.hub.Transcript.Snapshot.Name != "" {
			title = w.hub.Transcript.Snapshot.Name
		} else {
			for _, s := range w.hub.Sessions {
				if s.ID == w.hub.ActiveSessionID {
					title = w.hub.SessionTitle(s)
					break
				}
			}
		}

		ui.Row(c).Gap(6).Grow(1).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontWeight(600).FontSize(13.5).MaxLines(1)
			if w.hub.ActiveSessionID != "" {
				ui.Text(c, "· "+session.ProjectName(w.hub.ActiveCwd())).FontSize(12).TextColor(t.TextMuted).MaxLines(1)
			}
		})

		if w.hub.CurrentPhase() == "turn" {
			ui.Row(c).Padding(3, 8).Gap(6).Radius(999).Background(pal.CyanSubtle).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
				ui.Text(c, "生成中").FontSize(11.5).TextColor(pal.Cyan).FontWeight(500)
			})
		}

		if w.showMetrics {
			metric := fmt.Sprintf("Heap %.1fMB · Sys %.1fMB · %.1fms", w.heapMB, w.sysMB, w.lastFrameMs)
			ui.Text(c, metric).FontSize(11).TextColor(t.TextMuted)
		}

		if !w.inspector.Open {
			ui.Toolbar(c, func() {
				if theme.IconButton(c, "panel-right", "打开检查器").Key("toggle-inspector").Clicked() {
					w.inspector.Open = true
					w.inspector.Refresh(w.hub)
				}
			}).Label("检查器").Shrink(0)
		}
	})
}

func (w *Workbench) viewBanners(c *ui.Context, pal theme.Palette) {
	t := c.Theme()
	if w.hub.ConnError != "" {
		ui.Row(c).Padding(8, 16).Gap(8).AlignItems(ui.Center).Background(pal.DangerSubtle).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			ui.Text(c, w.hub.ConnError).FontSize(12.5).TextColor(pal.DangerSolid).Grow(1)
			if theme.IconButton(c, "rotate-cw", "重试").Key("banner-retry").Clicked() {
				w.Start()
			}
		})
	}

	if w.noticeText != "" {
		bg := pal.StatusBarBg
		fg := t.Text
		if w.noticeKind == "error" {
			bg = pal.DangerSubtle
			fg = pal.DangerSolid
		}
		ui.Row(c).Padding(6, 16).Gap(8).AlignItems(ui.Center).Background(bg).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			ui.Text(c, w.noticeText).FontSize(12.5).TextColor(fg).Grow(1)
			if theme.IconButton(c, "x", "关闭").Key("banner-close").Clicked() {
				w.noticeText = ""
			}
		})
	}
}
