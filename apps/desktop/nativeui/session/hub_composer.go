package session

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (h *Hub) RefreshWorkspaceCommands(cwd, sessionID string) {
	if h.Client == nil || strings.TrimSpace(cwd) == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		resp, err := h.Client.WorkspaceCommands(ctx, cwd, sessionID)
		if err != nil || resp == nil {
			return
		}
		h.RunUI(func() {
			h.WorkspaceSkills = resp.Skills
			h.WorkspacePrompts = resp.Prompts
			h.WorkspaceExtensions = resp.Extensions
			h.emitStateChanged()
		})
	}()
}

func (h *Hub) RefreshContextUsage(sessionID string) {
	if h.Client == nil || sessionID == "" {
		return
	}
	if _, busy := h.contextFetch[sessionID]; busy {
		h.contextFetch[sessionID] = true
		return
	}
	h.contextFetch[sessionID] = false
	client := h.Client
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		usage, err := client.ContextUsage(ctx, sessionID)
		h.RunUI(func() {
			again := h.contextFetch[sessionID]
			delete(h.contextFetch, sessionID)
			if err == nil {
				if b := h.PeekBucket(sessionID); b != nil {
					b.ContextUsage = usage
				}
				if h.ActiveSessionID == sessionID {
					h.ContextUsage = usage
					h.emitStateChanged()
				}
			}
			if again {
				h.RefreshContextUsage(sessionID)
			}
		})
	}()
}

func (h *Hub) LoadContextPreview(done func(*gateway.ContextUsagePreview, error)) {
	if h.Client == nil || h.ActiveSessionID == "" {
		return
	}
	sessionID := h.ActiveSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		preview, err := h.Client.ContextPreview(ctx, sessionID)
		h.RunUI(func() { done(preview, err) })
	}()
}

func (h *Hub) LoadFullToolOutput(itemID string) {
	if h.Client == nil || h.ActiveSessionID == "" || itemID == "" {
		return
	}
	sessionID := h.ActiveSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		full, err := h.Client.TranscriptItem(ctx, sessionID, itemID)
		if err != nil || full == nil {
			h.RunUI(func() {
				if err != nil {
					h.Notify("error", locales.ErrLoadFullOutput(err.Error()))
				}
			})
			return
		}
		h.RunUI(func() {
			if b := h.PeekBucket(sessionID); b != nil {
				b.FullToolOutputs[itemID] = *full
				if h.ActiveSessionID == sessionID {
					h.emitTimelineChanged()
				}
			}
		})
	}()
}

func (h *Hub) StageBytes(name, mimeType string, data []byte) {
	if h.Client == nil || len(data) == 0 {
		return
	}
	if h.AttachmentBatch == "" {
		h.AttachmentBatch = fmt.Sprintf("batch-%d", time.Now().UnixNano())
	}
	batch := h.AttachmentBatch
	owner := ""
	if h.Hooks.AttachmentOwner != nil {
		owner = h.Hooks.AttachmentOwner()
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		id, err := h.Client.StageAttachment(ctx, batch, name, mimeType, data)
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrAttachment(err.Error()))
			})
			return
		}
		h.RunUI(func() {
			if h.AttachmentBatch == batch {
				h.Attachments = append(h.Attachments, StagedAttachment{
					ID:       id,
					Name:     name,
					MimeType: mimeType,
					Size:     len(data),
					Owner:    owner,
				})
				h.SaveActiveToBucket()
				h.emitStateChanged()
			}
		})
	}()
}

func (h *Hub) StageFilePaths(paths []string) {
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
			h.RunUI(func() {
				h.StageBytes(name, mimeType, data)
			})
		}
	}()
}

func (h *Hub) AddPasted(text string) {
	h.Pasted = append(h.Pasted, text)
	h.SaveActiveToBucket()
	h.emitStateChanged()
}

func (h *Hub) RemovePastedAt(idx int) {
	if idx < 0 || idx >= len(h.Pasted) {
		return
	}
	h.Pasted = slices.Delete(h.Pasted, idx, idx+1)
	h.SaveActiveToBucket()
	h.emitStateChanged()
}

func (h *Hub) RemoveAttachments(ids ...string) {
	if len(ids) == 0 {
		return
	}
	h.Attachments = slices.DeleteFunc(h.Attachments, func(a StagedAttachment) bool {
		return slices.Contains(ids, a.ID)
	})
	if len(h.Attachments) == 0 {
		h.ClearAttachments(true)
		return
	}
	h.SaveActiveToBucket()
	h.emitStateChanged()
	h.discardStaged(h.AttachmentBatch, ids)
}

func (h *Hub) ClearAttachments(discard bool) {
	batch := h.AttachmentBatch
	h.AttachmentBatch = ""
	h.Attachments = nil
	h.SaveActiveToBucket()
	h.emitStateChanged()
	if discard {
		h.discardStaged(batch, nil)
	}
}

func (h *Hub) discardStaged(batch string, ids []string) {
	if batch == "" || h.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Client.DiscardAttachments(ctx, batch, ids...)
	}()
}

func (h *Hub) ActiveModel() (gateway.ModelRef, string, bool) {
	if h.Transcript != nil {
		return h.Transcript.Snapshot.Model, h.Transcript.Snapshot.ThinkingLevel, true
	}
	if !IsDraftSessionID(h.ActiveSessionID) {
		return gateway.ModelRef{}, "", false
	}
	model, thinking := h.DefaultModel, h.DefaultThinking
	if b := h.PeekBucket(h.ActiveSessionID); b != nil {
		if b.DraftModel.ID != "" {
			model = b.DraftModel
		}
		if b.DraftThinking != "" {
			thinking = b.DraftThinking
		}
	}
	return model, thinking, model.ID != ""
}

func (h *Hub) SetModel(model gateway.ModelRef) {
	if IsDraftSessionID(h.ActiveSessionID) {
		h.Bucket(h.ActiveSessionID).DraftModel = model
		h.emitStateChanged()
		return
	}
	if h.ActiveSessionID == "" || h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.SetModel(ctx, sessionID, model)
		})
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrSwitchModel(err.Error()))
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				h.ApplySessionSnapshot(*snap)
				h.LoadSessionHistory(sessionID, true)
				if h.ActiveSessionID == sessionID {
					h.RefreshContextUsage(sessionID)
				}
			})
		}
	}()
}

func (h *Hub) IsDefaultModel(model gateway.ModelRef, thinking string) bool {
	return h.DefaultModel.ID == "" || model == h.DefaultModel && (h.DefaultThinking == "" || thinking == h.DefaultThinking)
}

func (h *Hub) ResetModelToDefault() {
	model, thinking := h.DefaultModel, h.DefaultThinking
	if model.ID == "" {
		return
	}
	if IsDraftSessionID(h.ActiveSessionID) {
		b := h.Bucket(h.ActiveSessionID)
		b.DraftModel, b.DraftThinking = gateway.ModelRef{}, ""
		h.emitStateChanged()
		return
	}
	if h.ActiveSessionID == "" || h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			snap, err := h.Client.SetModel(ctx, sessionID, model)
			if err != nil || thinking == "" {
				return snap, err
			}
			return h.Client.SetThinkingLevel(ctx, sessionID, thinking)
		})
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrSwitchModel(err.Error()))
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				h.ApplySessionSnapshot(*snap)
				h.LoadSessionHistory(sessionID, true)
				if h.ActiveSessionID == sessionID {
					h.RefreshContextUsage(sessionID)
				}
			})
		}
	}()
}

func (h *Hub) SetThinkingLevel(level string) {
	if IsDraftSessionID(h.ActiveSessionID) {
		h.Bucket(h.ActiveSessionID).DraftThinking = level
		h.emitStateChanged()
		return
	}
	if h.ActiveSessionID == "" || h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.SetThinkingLevel(ctx, sessionID, level)
		})
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrSwitchThinking(err.Error()))
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				if h.ActiveSessionID == sessionID {
					h.ApplySessionSnapshot(*snap)
					h.LoadSessionHistory(sessionID, true)
				}
			})
		}
	}()
}

func (h *Hub) RunCompact(instructions string) {
	if h.ActiveSessionID == "" || h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.Compact(ctx, sessionID, instructions)
		})
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrCompact(err.Error()))
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				h.ApplySessionSnapshot(*snap)
				if h.ActiveSessionID == sessionID {
					h.RefreshContextUsage(sessionID)
				}
			})
		}
	}()
}

func (h *Hub) RunReload() {
	h.ReloadSession(h.ActiveSessionID)
}

func (h *Hub) ReloadSession(sessionID string) {
	if sessionID == "" || h.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.Reload(ctx, sessionID)
		})
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrReload(err.Error()))
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				h.ApplySessionSnapshot(*snap)
				if h.ActiveSessionID == sessionID {
					h.RefreshWorkspaceCommands(snap.Cwd, sessionID)
					h.Notify("info", locales.Reloaded())
				}
			})
		}
	}()
}

func (h *Hub) PatchPreferences(patch map[string]any, onResult func(err error)) {
	if h.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp struct {
			Preferences gateway.UserPreferences `json:"preferences"`
		}
		err := h.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/preferences", patch, &resp)
		h.RunUI(func() {
			if err == nil {
				h.ApplyPreferences(resp.Preferences)
			}
			if onResult != nil {
				onResult(err)
			}
		})
	}()
}

func (h *Hub) ToggleFavoriteModel(provider, id string) {
	key := ModelFavoriteKey(provider, id)
	next := slices.Clone(h.Prefs.FavoriteModels)
	if idx := slices.Index(next, key); idx >= 0 {
		next = append(next[:idx], next[idx+1:]...)
	} else {
		next = append(next, key)
	}
	h.Prefs.FavoriteModels = next
	if h.Hooks.OnPrefsChange != nil {
		h.Hooks.OnPrefsChange(h.Prefs)
	}
	h.PatchPreferences(map[string]any{"favoriteModels": next}, nil)
}

func (h *Hub) AvailableModels() []gateway.ModelMetadata {
	out := make([]gateway.ModelMetadata, 0, len(h.Models))
	for _, m := range h.Models {
		if m.Authenticated {
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		return h.Models
	}
	return out
}

func (h *Hub) ThinkingOptionsForActive() []string {
	cur, _, ok := h.ActiveModel()
	if !ok {
		return nil
	}
	for _, m := range h.Models {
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
