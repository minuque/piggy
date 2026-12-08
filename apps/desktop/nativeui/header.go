package nativeui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func (w *Workbench) viewHeader(slotW func() float32) {
	c := ui.Current()
	bar := c.TitleBar()

	ui.Row().Style(
		style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
		style.Padding(func() style.Edges {
			b := bar.Get()
			toggleRight := w.toggleLeft(b) + w.sidebar.ToggleWidth.Get()
			leftPad := max(float32(12), toggleRight+8-(framePad+slotW()+panelBorder))
			return style.Pad(0, b.Right+8, 0, leftPad)
		}),
		style.Gap(8),
		style.Align(style.Center),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(0, 0, 1, 0),
	).DragWindow().Children(func() {
		ui.Row().Style(style.Gap(6), style.Grow(1), style.Align(style.Center)).Children(func() {
			ui.Text(w.headerTitle).Style(style.FontWeight(600), style.FontSize(13.5), style.MaxLines(1))
			ui.Show(func() bool { return w.activeSessionID.Get() != "" }, func() {
				ui.Text(func() string { return "· " + w.headerCwd.Get() }).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.MaxLines(1))
			})
		})

		ui.Show(func() bool { return w.phase.Get() == "turn" }, func() {
			ui.Row().Style(
				style.Padding(3, 8),
				style.Gap(6),
				style.Radius(999),
				style.Background(theme.CyanSubtle),
				style.Align(style.Center),
			).Children(func() {
				ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(theme.Cyan))
				ui.Text("生成中").Style(style.FontSize(11.5), style.TextColor(theme.Cyan), style.FontWeight(500))
			})
		})

		ui.Show(func() bool { return w.showMetrics.Get() && w.metricsText.Get() != "" }, func() {
			ui.Text(w.metricsText).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.MaxLines(1), style.NoShrink(true))
		})

		theme.WindowControls(w.window)
	})
}

func (w *Workbench) viewBanners() {
	ui.Show(func() bool { return w.connError.Get() != "" }, func() {
		ui.Row().Style(
			style.Padding(8, 16),
			style.Gap(8),
			style.Align(style.Center),
			style.Background(theme.DangerSubtle),
			style.BorderColor(style.Palette.Border),
			style.BorderWidth(0, 0, 1, 0),
		).Children(func() {
			ui.Text(w.connError).Style(style.FontSize(12.5), style.TextColor(theme.DangerSolid), style.Grow(1))
			theme.IconButton("rotate-cw", "重试").Key("banner-retry").OnClick(func() {
				w.Start()
			})
		})
	})

	ui.Show(func() bool { return w.noticeText.Get() != "" }, func() {
		isErr := func() bool { return w.noticeKind.Get() == "error" }
		ui.Row().Style(
			style.Padding(6, 16),
			style.Gap(8),
			style.Align(style.Center),
			style.BorderColor(style.Palette.Border),
			style.BorderWidth(0, 0, 1, 0),
			style.Background(func() style.Color {
				if isErr() {
					return theme.DangerSubtle
				}
				return theme.StatusBarBg
			}),
		).Children(func() {
			ui.Text(w.noticeText).Style(
				style.FontSize(12.5),
				style.Grow(1),
				style.TextColor(func() style.Color {
					if isErr() {
						return theme.DangerSolid
					}
					return style.Palette.Text
				}),
			)
			theme.IconButton("x", "关闭").Key("banner-close").OnClick(func() {
				w.noticeText.Set("")
			})
		})
	})
}

func (w *Workbench) viewCloseConfirm() {
	ui.AlertDialog(
		w.closeConfirmOpen,
		"关闭 pig？",
		func() string {
			if w.closeGuarded.Get() {
				return "当前仍有运行中的会话回合，关闭窗口会中断正在进行的回复并退出 pig。"
			}
			return "确认关闭窗口并退出 pig 吗？"
		},
		ui.AlertButton{Label: "取消"},
		ui.AlertButton{
			Label:       "关闭",
			Destructive: true,
			OnClick: func() {
				if w.forceClose != nil {
					w.forceClose()
					return
				}
				if w.win != nil {
					w.win.Close()
				}
			},
		},
	)
}
