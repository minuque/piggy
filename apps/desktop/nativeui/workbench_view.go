package nativeui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (w *Workbench) viewMain(c *ui.Context, pal Palette) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		w.viewHeader(c, pal)

		if w.connError != "" {
			ui.Row(c).Padding(8, 16).Gap(8).AlignItems(ui.Center).Background(pal.DangerSubtle).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
				ui.Text(c, w.connError).FontSize(12.5).TextColor(pal.DangerSolid).Grow(1)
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

		w.viewTranscript(c, pal)

		if board, ext := w.activeBoard(); board != nil {
			w.viewQuestionBoard(c, pal, board, ext)
		} else {
			w.viewComposerPopup(c, pal)
		}

		w.viewExtensionStatus(c, pal)
		w.viewComposer(c, pal)
	})
}

func (w *Workbench) viewHeader(c *ui.Context, pal Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	h := max(bar.Height, float32(42))

	ui.Row(c).Height(h).Padding(0, bar.Right+14, 0, 12).Gap(10).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow().Children(func() {
		toggleLabel := "收起侧栏"
		if !w.sidebarOpen {
			toggleLabel = "展开侧栏"
		}
		if ui.Button(c, toggleLabel).Key("toggle-sidebar").Padding(4, 8).Clicked() {
			w.sidebarOpen = !w.sidebarOpen
		}

		title := "未选择会话"
		sub := ""
		if w.transcript != nil {
			if w.transcript.Snapshot.Name != "" {
				title = w.transcript.Snapshot.Name
			} else {
				for _, s := range w.sessions {
					if s.ID == w.activeSessionID {
						title = w.sessionTitle(s)
						break
					}
				}
			}
			if w.transcript.Snapshot.Model.ID != "" {
				sub = w.transcript.Snapshot.Model.Provider + " / " + w.transcript.Snapshot.Model.ID
			}
		} else if w.activeSessionID != "" {
			for _, s := range w.sessions {
				if s.ID == w.activeSessionID {
					title = w.sessionTitle(s)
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

		if w.currentPhase() == "turn" {
			ui.Row(c).Padding(3, 8).Gap(6).Radius(999).Background(pal.CyanSubtle).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
				ui.Text(c, "生成中").FontSize(11.5).TextColor(pal.Cyan).FontWeight(500)
			})
		}

		if w.showMetrics {
			metric := fmt.Sprintf("Heap %.1fMB · Sys %.1fMB · %.1fms", w.heapMB, w.sysMB, w.lastFrameMs)
			ui.Text(c, metric).FontSize(11).TextColor(t.TextMuted)
		}

		fileLabel := "文件与差异"
		if w.filePane.Open {
			fileLabel = "收起文件"
		}
		if ui.Button(c, fileLabel).Key("toggle-filepane").Padding(4, 8).Clicked() {
			w.toggleFilePane()
		}

		themeLabel := "暗色"
		if t.Dark {
			themeLabel = "亮色"
		}
		if ui.Button(c, themeLabel).Key("toggle-theme").Padding(4, 8).Clicked() {
			if t.Dark {
				w.themeOverride = 1
			} else {
				w.themeOverride = 2
			}
		}
	})
}

func (w *Workbench) viewComposer(c *ui.Context, pal Palette) {
	t := c.Theme()
	phase := w.currentPhase()
	streaming := phase == "turn"
	disabled := w.activeSessionID == "" || !w.connected

	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 16, 24).Children(func() {
		ui.Column(c).MaxWidth(w.chatMaxWidth()).FillWidth().Padding(10, 12).Gap(8).Radius(12).
			Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
			if len(w.attachments) > 0 {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					for i, att := range w.attachments {
						ui.Row(c).Padding(3, 8).Gap(6).Radius(6).Background(t.Surface).
							Border(1, pal.BorderSubtle).AlignItems(ui.Center).Children(func() {
							ui.Text(c, att.Name).FontSize(12).MaxLines(1)
							if i == len(w.attachments)-1 {
								if ui.Button(c, "清空").Key("clear-attachments").Padding(1, 5).Clicked() {
									w.clearAttachments(true)
								}
							}
						})
					}
				})
			}
			ph := "输入消息，@ 引用文件，/ 触发命令，Enter 发送…"
			if streaming {
				ph = "回复进行中，输入可插队发送，Esc 停止…"
			} else if disabled {
				ph = "先选择或新建一个会话…"
			}
			c.Key(fmt.Sprintf("composer-%d", w.composerKey))
			area := ui.TextArea(c, &w.draft).
				Placeholder(ph).
				Label("消息输入框").
				Lines(1, 8).
				FillWidth().
				Disabled(disabled).
				OnPaste(w.handleComposerPaste).
				OnTextKey(func(k ui.TextKey) bool {
					switch {
					case k.Key == ui.KeyEnter && k.Mods == 0:
						if strings.TrimSpace(k.Text()) != "" || (!streaming && len(w.attachments) > 0) {
							w.submitText(k.Text())
							k.SetText("")
						}
						return true
					case k.Key == ui.KeyEscape && k.Mods == 0:
						if w.composerTrigger != nil {
							w.composerTrigger = nil
							w.mentionResults = nil
							return true
						}
						if streaming {
							w.abortTurn()
							return true
						}
					}
					return false
				})
			if area.Changed() {
				w.saveActiveToBucket()
				w.updateComposerTrigger()
			}

			w.viewComposerControls(c, pal, streaming, disabled)
		})
	})
}
