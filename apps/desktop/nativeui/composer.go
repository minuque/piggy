package nativeui

import (
	"context"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type StagedAttachment struct {
	ID       string
	Name     string
	MimeType string
	Size     int
}

type MentionTrigger struct {
	Kind      string
	Query     string
	StartRune int
	EndRune   int
}

func DetectComposerTrigger(text string) *MentionTrigger {
	if text == "" {
		return nil
	}
	if strings.HasPrefix(text, "/") && !strings.ContainsAny(text, " \t\n\r") {
		return &MentionTrigger{
			Kind:      "slash",
			Query:     strings.TrimPrefix(text, "/"),
			StartRune: 0,
			EndRune:   utf8.RuneCountInString(text),
		}
	}
	runes := []rune(text)
	for i := len(runes) - 1; i >= 0; i-- {
		r := runes[i]
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return nil
		}
		if r == '@' {
			if i == 0 || runes[i-1] == ' ' || runes[i-1] == '\t' || runes[i-1] == '\n' {
				return &MentionTrigger{
					Kind:      "file",
					Query:     string(runes[i+1:]),
					StartRune: i,
					EndRune:   len(runes),
				}
			}
			return nil
		}
	}
	return nil
}

func ReplaceRuneRange(text string, start, end int, replacement string) string {
	runes := []rune(text)
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start > end {
		start = end
	}
	return string(runes[:start]) + replacement + string(runes[end:])
}

func (w *Workbench) refreshWorkspaceCommands(cwd, sessionID string) {
	if w.client == nil || strings.TrimSpace(cwd) == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		resp, err := w.client.WorkspaceCommands(ctx, cwd, sessionID)
		if err != nil || resp == nil {
			return
		}
		w.runUI(func() {
			w.workspaceSkills = resp.Skills
			w.workspacePrompts = resp.Prompts
		})
	}()
}

func (w *Workbench) refreshContextUsage(sessionID string) {
	if w.client == nil || sessionID == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		usage, err := w.client.ContextUsage(ctx, sessionID)
		if err != nil {
			return
		}
		w.runUI(func() {
			if b := w.peekBucket(sessionID); b != nil {
				b.ContextUsage = usage
			}
			if w.activeSessionID == sessionID {
				w.contextUsage = usage
			}
		})
	}()
}

func (w *Workbench) updateComposerTrigger() {
	trig := DetectComposerTrigger(w.draft)
	w.composerTrigger = trig
	if trig == nil {
		w.mentionResults = nil
		w.lastMentionQuery = ""
		return
	}
	if trig.Kind == "file" {
		cwd := w.activeCwd()
		key := cwd + "\x00" + trig.Query
		if key == w.lastMentionQuery || cwd == "" || w.client == nil {
			return
		}
		w.lastMentionQuery = key
		query := trig.Query
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			entries, err := w.client.SearchFiles(ctx, cwd, query)
			if err != nil {
				return
			}
			w.runUI(func() {
				if w.lastMentionQuery == key {
					if len(entries) > 8 {
						entries = entries[:8]
					}
					w.mentionResults = entries
				}
			})
		}()
	}
}

func (w *Workbench) activeCwd() string {
	if w.transcript != nil && w.transcript.Snapshot.Cwd != "" {
		return w.transcript.Snapshot.Cwd
	}
	for _, s := range w.sessions {
		if s.ID == w.activeSessionID && s.Cwd != "" {
			return s.Cwd
		}
	}
	return w.defaultCwd
}

func (w *Workbench) slashCandidates(query string) []ComposerCommand {
	q := strings.ToLower(strings.TrimSpace(query))
	all := []ComposerCommand{
		{Name: "compact", Description: "压缩当前会话上下文"},
		{Name: "reload", Description: "重新加载扩展、技能和提示词"},
		{Name: "new", Description: "在当前目录新建会话"},
	}
	for _, s := range w.workspaceSkills {
		all = append(all, ComposerCommand{
			Name:        "skill:" + s.Name,
			Description: s.Description,
		})
	}
	for _, p := range w.workspacePrompts {
		all = append(all, p)
	}
	out := make([]ComposerCommand, 0, 8)
	for _, cmd := range all {
		if q == "" || strings.Contains(strings.ToLower(cmd.Name), q) || strings.Contains(strings.ToLower(cmd.Description), q) {
			out = append(out, cmd)
			if len(out) >= 8 {
				break
			}
		}
	}
	return out
}

func (w *Workbench) stageBytes(name, mimeType string, data []byte) {
	if w.client == nil || len(data) == 0 {
		return
	}
	if w.attachmentBatch == "" {
		w.attachmentBatch = fmt.Sprintf("batch-%d", time.Now().UnixNano())
	}
	batch := w.attachmentBatch
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		id, err := w.client.StageAttachment(ctx, batch, name, mimeType, data)
		if err != nil {
			w.runUI(func() {
				w.noticeText = "附件暂存失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		w.runUI(func() {
			if w.attachmentBatch == batch {
				w.attachments = append(w.attachments, StagedAttachment{
					ID:       id,
					Name:     name,
					MimeType: mimeType,
					Size:     len(data),
				})
				w.saveActiveToBucket()
			}
		})
	}()
}

func (w *Workbench) stageFilePaths(paths []string) {
	if len(paths) == 0 {
		return
	}
	go func() {
		for _, p := range paths {
			data, readErr := os.ReadFile(p)
			if readErr != nil || len(data) == 0 {
				continue
			}
			ext := filepath.Ext(p)
			mimeType := mime.TypeByExtension(ext)
			if mimeType == "" {
				mimeType = "application/octet-stream"
			}
			name := filepath.Base(p)
			w.runUI(func() {
				w.stageBytes(name, mimeType, data)
			})
		}
	}()
}

func (w *Workbench) pickAndStageFiles() {
	if w.pickFiles == nil {
		return
	}
	go func() {
		paths, err := w.pickFiles()
		if err != nil || len(paths) == 0 {
			return
		}
		w.stageFilePaths(paths)
	}()
}

func (w *Workbench) removeAttachmentAt(idx int) {
	if idx < 0 || idx >= len(w.attachments) {
		return
	}
	w.attachments = append(w.attachments[:idx], w.attachments[idx+1:]...)
	if len(w.attachments) == 0 {
		w.clearAttachments(true)
		return
	}
	w.saveActiveToBucket()
}

func formatAttachmentSize(n int) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(n)/1024.0)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1024.0*1024.0))
}

func (w *Workbench) clearAttachments(discard bool) {
	batch := w.attachmentBatch
	w.attachmentBatch = ""
	w.attachments = nil
	w.saveActiveToBucket()
	if discard && batch != "" && w.client != nil {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = w.client.DiscardAttachments(ctx, batch)
		}()
	}
}

func (w *Workbench) setModel(model ModelRef) {
	if w.activeSessionID == "" || w.client == nil {
		return
	}
	sessionID := w.activeSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := w.client.SetModel(ctx, sessionID, model)
		if err != nil {
			w.runUI(func() {
				w.noticeText = "切换模型失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				w.applySessionSnapshot(*snap)
				if w.activeSessionID == sessionID {
					w.refreshContextUsage(sessionID)
				}
			})
		}
	}()
}

func (w *Workbench) setThinkingLevel(level string) {
	if w.activeSessionID == "" || w.client == nil {
		return
	}
	sessionID := w.activeSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := w.client.SetThinkingLevel(ctx, sessionID, level)
		if err != nil {
			w.runUI(func() {
				w.noticeText = "切换思考档位失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				if w.activeSessionID == sessionID {
					w.applySessionSnapshot(*snap)
				}
			})
		}
	}()
}

func (w *Workbench) runCompact(instructions string) {
	if w.activeSessionID == "" || w.client == nil {
		return
	}
	sessionID := w.activeSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		snap, err := w.client.Compact(ctx, sessionID, instructions)
		if err != nil {
			w.runUI(func() {
				w.noticeText = "压缩上下文失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				w.applySessionSnapshot(*snap)
				if w.activeSessionID == sessionID {
					w.refreshContextUsage(sessionID)
				}
			})
		}
	}()
}

func (w *Workbench) runReload() {
	if w.activeSessionID == "" || w.client == nil {
		return
	}
	sessionID := w.activeSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		snap, err := w.client.Reload(ctx, sessionID)
		if err != nil {
			w.runUI(func() {
				w.noticeText = "重新加载失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				if w.activeSessionID == sessionID {
					w.applySessionSnapshot(*snap)
					w.refreshWorkspaceCommands(snap.Cwd, sessionID)
					w.noticeText = "已重新加载扩展与技能"
					w.noticeKind = "info"
				}
			})
		}
	}()
}

func (w *Workbench) viewComposerPopup(c *ui.Context, pal Palette) {
	trig := w.composerTrigger
	if trig == nil {
		return
	}
	t := c.Theme()
	if trig.Kind == "file" {
		if len(w.mentionResults) == 0 {
			return
		}
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 6, 24).Children(func() {
			ui.Column(c).MaxWidth(w.chatMaxWidth()).FillWidth().Padding(6, 8).Gap(2).Radius(10).
				Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
				ui.Text(c, "引用文件").FontSize(11).TextColor(t.TextMuted).Padding(2, 6)
				for idx, entry := range w.mentionResults {
					row := ui.Row(c).Key(fmt.Sprintf("mention:%d:%s", idx, entry.Path)).
						FillWidth().Padding(5, 8).Radius(6).Gap(8).AlignItems(ui.Center).
						Cursor(ui.CursorPointer)
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if row.Hovered() {
							p.Fill(r, pal.HoverBg, 6)
						}
					})
					row.Children(func() {
						badge := "文件"
						if entry.Kind == "directory" {
							badge = "目录"
						}
						ui.Text(c, badge).FontSize(11).TextColor(t.TextMuted)
						ui.Text(c, entry.Path).FontSize(12.5).MaxLines(1)
					})
					if row.Clicked() {
						w.draft = ReplaceRuneRange(w.draft, trig.StartRune, trig.EndRune, "@"+entry.Path+" ")
						w.composerKey++
						w.composerTrigger = nil
						w.mentionResults = nil
					}
				}
			})
		})
		return
	}

	if trig.Kind == "slash" {
		cmds := w.slashCandidates(trig.Query)
		if len(cmds) == 0 {
			return
		}
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 6, 24).Children(func() {
			ui.Column(c).MaxWidth(w.chatMaxWidth()).FillWidth().Padding(6, 8).Gap(2).Radius(10).
				Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
				ui.Text(c, "命令与技能").FontSize(11).TextColor(t.TextMuted).Padding(2, 6)
				for idx, cmd := range cmds {
					row := ui.Row(c).Key(fmt.Sprintf("slash:%d:%s", idx, cmd.Name)).
						FillWidth().Padding(5, 8).Radius(6).Gap(10).AlignItems(ui.Center).
						Cursor(ui.CursorPointer)
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if row.Hovered() {
							p.Fill(r, pal.HoverBg, 6)
						}
					})
					row.Children(func() {
						ui.Text(c, "/"+cmd.Name).FontSize(12.5).FontWeight(600).TextColor(t.Accent)
						if cmd.Description != "" {
							ui.Text(c, cmd.Description).FontSize(12).TextColor(t.TextMuted).MaxLines(1).Grow(1)
						}
					})
					if row.Clicked() {
						switch cmd.Name {
						case "compact":
							w.draft = ""
							w.composerKey++
							w.composerTrigger = nil
							w.runCompact("")
						case "reload":
							w.draft = ""
							w.composerKey++
							w.composerTrigger = nil
							w.runReload()
						case "new":
							w.draft = ""
							w.composerKey++
							w.composerTrigger = nil
							w.createSession("")
						default:
							w.draft = "/" + cmd.Name + " "
							w.composerKey++
							w.composerTrigger = nil
						}
					}
				}
			})
		})
	}
}

func (w *Workbench) availableModels() []ModelMetadata {
	out := make([]ModelMetadata, 0, len(w.models))
	for _, m := range w.models {
		if m.Authenticated {
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		return w.models
	}
	return out
}

func (w *Workbench) thinkingOptionsForActive() []string {
	if w.transcript == nil {
		return nil
	}
	cur := w.transcript.Snapshot.Model
	for _, m := range w.models {
		if m.Provider == cur.Provider && m.ID == cur.ID {
			if len(m.SupportedThinkingLevels) > 0 {
				return m.SupportedThinkingLevels
			}
			if m.Reasoning {
				return []string{"off", "low", "medium", "high"}
			}
			return nil
		}
	}
	return []string{"off", "low", "medium", "high"}
}

func (w *Workbench) viewComposerControls(c *ui.Context, pal Palette, streaming, disabled bool) {
	t := c.Theme()

	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		if w.pickFiles != nil && !disabled {
			if ui.Button(c, "+ 附件").Key("add-attachment").Padding(4, 8).Clicked() {
				w.pickAndStageFiles()
			}
		}

		ui.Spacer(c)

		if w.contextUsage != nil && w.contextUsage.Window > 0 {
			pct := int(float64(w.contextUsage.Used) / float64(w.contextUsage.Window) * 100)
			ctxText := fmt.Sprintf("上下文 %dk/%dk (%d%%)", w.contextUsage.Used/1000, w.contextUsage.Window/1000, pct)
			ctxBtn := ui.Button(c, ctxText).Key("context-usage-btn").
				Padding(3, 8).Radius(6).Background(ui.Transparent).
				Border(0, ui.Transparent).TextColor(t.TextMuted).FontSize(11.5)
			if ctxBtn.Clicked() {
				w.contextMenuOpen = !w.contextMenuOpen
			}
			ui.Popover(c, ctxBtn, &w.contextMenuOpen, func() {
				ui.Column(c).Width(260).Padding(10, 12).Gap(8).Children(func() {
					ui.Text(c, fmt.Sprintf("上下文占用 %d%%", pct)).FontSize(13).FontWeight(600)
					ui.Text(c, fmt.Sprintf("%d / %d tokens", w.contextUsage.Used, w.contextUsage.Window)).
						FontSize(12).TextColor(t.TextMuted)
					if w.contextUsage.Tokens != nil {
						tok := w.contextUsage.Tokens
						ui.Text(c, fmt.Sprintf("输入 %d · 输出 %d · 缓存 %d", tok.Input, tok.Output, tok.CacheRead)).
							FontSize(11.5).TextColor(t.TextMuted)
						if tok.Cost > 0 {
							ui.Text(c, fmt.Sprintf("累计费用 $%.4f", tok.Cost)).FontSize(11.5).TextColor(t.TextMuted)
						}
					}
					if ui.Button(c, "压缩上下文").Key("popover-compact").Disabled(streaming || disabled).FillWidth().Padding(5, 10).Clicked() {
						w.contextMenuOpen = false
						w.runCompact("")
					}
				})
			})
		}

		models := w.availableModels()
		if len(models) > 0 && w.transcript != nil && !streaming {
			curLabel := w.transcript.Snapshot.Model.Provider + "/" + w.transcript.Snapshot.Model.ID
			btn := ui.Button(c, curLabel).Key("model-picker").Padding(4, 8)
			if btn.Clicked() {
				w.modelMenuOpen = !w.modelMenuOpen
			}
			ui.Popover(c, btn, &w.modelMenuOpen, func() {
				ui.Column(c).Width(340).MaxHeight(360).Padding(8).Gap(6).Children(func() {
					c.Key("model-filter")
					ui.TextInput(c, &w.modelFilter).Placeholder("筛选模型…").FillWidth()
					q := strings.ToLower(strings.TrimSpace(w.modelFilter))
					var favs, others []ModelMetadata
					for _, m := range models {
						label := m.Provider + "/" + m.ID
						if q != "" && !strings.Contains(strings.ToLower(label), q) && !strings.Contains(strings.ToLower(m.Name), q) {
							continue
						}
						if w.isFavoriteModel(m.Provider, m.ID) {
							favs = append(favs, m)
						} else {
							others = append(others, m)
						}
					}
					renderModelRow := func(prefix string, m ModelMetadata) {
						label := m.Provider + "/" + m.ID
						active := m.Provider == w.transcript.Snapshot.Model.Provider && m.ID == w.transcript.Snapshot.Model.ID
						fav := w.isFavoriteModel(m.Provider, m.ID)
						bg := ui.Transparent
						if active {
							bg = pal.SelectedBg
						}
						row := ui.Row(c).Key(prefix+label).FillWidth().Padding(5, 8).Radius(6).
							Background(bg).Gap(6).AlignItems(ui.Center)
						row.Children(func() {
							starLabel := "☆"
							starColor := t.TextMuted
							if fav {
								starLabel = "★"
								starColor = t.Accent
							}
							if ui.Button(c, starLabel).Key("fav:"+prefix+label).
								Padding(1, 4).Background(ui.Transparent).Border(0, ui.Transparent).
								TextColor(starColor).FontSize(12).Clicked() {
								w.toggleFavoriteModel(m.Provider, m.ID)
							}
							pick := ui.Row(c).Key("pick:"+prefix+label).Grow(1).AlignItems(ui.Center).
								Gap(6).Cursor(ui.CursorPointer)
							pick.Children(func() {
								ui.Text(c, label).FontSize(12.5).MaxLines(1).Grow(1)
								if active {
									ui.Text(c, "当前").FontSize(11).TextColor(t.Accent)
								}
							})
							if pick.Clicked() {
								w.modelMenuOpen = false
								w.setModel(ModelRef{Provider: m.Provider, ID: m.ID})
							}
						})
					}
					ui.Scroll(c).MaxHeight(280).FillWidth().Children(func() {
						ui.Column(c).FillWidth().Gap(2).Children(func() {
							if len(favs) > 0 {
								ui.Text(c, "收藏").FontSize(11).TextColor(t.TextMuted).Padding(2, 6)
								for _, m := range favs {
									renderModelRow("f:", m)
								}
							}
							if len(others) > 0 {
								if len(favs) > 0 {
									ui.Text(c, "全部模型").FontSize(11).TextColor(t.TextMuted).Padding(4, 6, 2, 6)
								}
								for _, m := range others {
									renderModelRow("m:", m)
								}
							}
						})
					})
				})
			})
		}

		if levels := w.thinkingOptionsForActive(); len(levels) > 0 && w.transcript != nil && !streaming {
			selected := w.transcript.Snapshot.ThinkingLevel
			if selected == "" {
				selected = levels[0]
			}
			c.Key("thinking-select")
			if ui.Select(c, &selected, levels).Padding(4, 8).Changed() {
				w.setThinkingLevel(selected)
			}
		}

		hasPayload := strings.TrimSpace(w.draft) != "" || len(w.attachments) > 0
		if w.editingQueueID != "" {
			if ui.Button(c, "取消编辑").Key("cancel-queue-edit").Padding(5, 10).Clicked() {
				w.cancelEditQueuedPrompt()
			}
			if ui.PrimaryButton(c, "保存修改").Key("send-btn").Disabled(disabled).Padding(5, 14).Clicked() {
				w.submitTextWithMode(w.draft, false)
			}
		} else if streaming {
			if hasPayload {
				if ui.PrimaryButton(c, "排队").Key("send-btn").Disabled(disabled).Padding(5, 12).Clicked() {
					w.submitTextWithMode(w.draft, false)
				}
			}
			if ui.Button(c, "停止").Key("stop-turn").
				Background(pal.DangerSolid).TextColor(t.AccentText).
				Padding(5, 12).Clicked() {
				w.abortTurn()
			}
		} else {
			if ui.PrimaryButton(c, "发送").Key("send-btn").
				Disabled(disabled || !hasPayload).
				Padding(5, 14).Clicked() {
				w.submitTextWithMode(w.draft, false)
			}
		}
	})
}

func (w *Workbench) handleComposerPaste(text string) bool {
	if text == "" {
		if png := mygo.Clipboard.ReadImage(); len(png) > 0 {
			name := fmt.Sprintf("clipboard-%d.png", time.Now().Unix())
			w.stageBytes(name, "image/png", png)
			return true
		}
	}
	return false
}
