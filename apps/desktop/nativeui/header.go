package nativeui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func (w *Workbench) viewHeader(c *ui.Context, pal theme.Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	h := max(bar.Height, float32(42))

	ui.Row(c).Height(h).Padding(0, bar.Right+14, 0, 12).Gap(10).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow().Children(func() {
		toggleLabel := "收起侧栏"
		if !w.sidebar.Open {
			toggleLabel = "展开侧栏"
		}
		if ui.Button(c, toggleLabel).Key("toggle-sidebar").Padding(4, 8).Clicked() {
			w.sidebar.Open = !w.sidebar.Open
		}

		title := "未选择会话"
		sub := ""
		if w.hub.Transcript != nil {
			if w.hub.Transcript.Snapshot.Name != "" {
				title = w.hub.Transcript.Snapshot.Name
			} else {
				for _, s := range w.hub.Sessions {
					if s.ID == w.hub.ActiveSessionID {
						title = w.hub.SessionTitle(s)
						break
					}
				}
			}
			if w.hub.Transcript.Snapshot.Model.ID != "" {
				sub = w.hub.Transcript.Snapshot.Model.Provider + " / " + w.hub.Transcript.Snapshot.Model.ID
			}
		} else if w.hub.ActiveSessionID != "" {
			for _, s := range w.hub.Sessions {
				if s.ID == w.hub.ActiveSessionID {
					title = w.hub.SessionTitle(s)
					break
				}
			}
		}

		ui.Column(c).Gap(1).Grow(1).Children(func() {
			ui.Text(c, title).FontWeight(600).FontSize(13.5).MaxLines(1)
			if sub != "" {
				ui.Text(c, sub).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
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

		themeLabel := "暗色"
		if t.Dark {
			themeLabel = "亮色"
		}
		if ui.Button(c, themeLabel).Key("toggle-theme").Padding(4, 8).Clicked() {
			if t.Dark {
				w.hub.ThemeOverride = 1
			} else {
				w.hub.ThemeOverride = 2
			}
		}
	})
}

func (w *Workbench) viewBanners(c *ui.Context, pal theme.Palette) {
	t := c.Theme()
	if w.hub.ConnError != "" {
		ui.Row(c).Padding(8, 16).Gap(8).AlignItems(ui.Center).Background(pal.DangerSubtle).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			ui.Text(c, w.hub.ConnError).FontSize(12.5).TextColor(pal.DangerSolid).Grow(1)
			if ui.Button(c, "重试").Padding(2, 10).Clicked() {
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
			if ui.Button(c, "关闭").Padding(2, 8).Clicked() {
				w.noticeText = ""
			}
		})
	}
}
