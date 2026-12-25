package session

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type WaitingQuestion struct {
	CallID   string
	Question string
}

func waitingGenui(items []gateway.TranscriptItem) WaitingQuestion {
	for i := len(items) - 1; i >= 0; i-- {
		item := &items[i]
		if item.Role == "assistant" || item.Role == "user" {
			break
		}
		if item.Role != "tool" || item.ToolName != gateway.AskWithUIToolName || item.Status != "running" {
			continue
		}
		var details struct {
			Genui *struct {
				Question string `json:"question"`
			} `json:"genui"`
		}
		if json.Unmarshal(item.Details, &details) == nil && details.Genui != nil {
			return WaitingQuestion{CallID: item.ToolCallID, Question: details.Genui.Question}
		}
	}
	return WaitingQuestion{}
}

func waitingQuestion(items []gateway.TranscriptItem) WaitingQuestion {
	if ask := AskBoard(items); ask != nil {
		return WaitingQuestion{CallID: ask.ID, Question: ask.Questions[0].Question}
	}
	return waitingGenui(items)
}

func (h *Hub) noteWaiting(b *Bucket) {
	var waiting WaitingQuestion
	if h.IsSessionRunning(b.ID) {
		waiting = waitingQuestion(b.Items())
	}
	if waiting.CallID == b.waitingAsk {
		return
	}
	b.waitingAsk = waiting.CallID
	if waiting.CallID != "" {
		h.emitSessionEvent("input", b.ID, h.sessionNotificationTitle(b.ID), waiting.Question)
	}
	h.emitStateChanged()
}

func (h *Hub) WaitingGenui() WaitingQuestion {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil || h.CurrentPhase() == "idle" {
		return WaitingQuestion{}
	}
	waiting := waitingGenui(h.TranscriptItems)
	if waiting.CallID == b.answeringGenui {
		return WaitingQuestion{}
	}
	return waiting
}

func (h *Hub) AnsweringGenui() string {
	if b := h.PeekBucket(h.ActiveSessionID); b != nil {
		return b.answeringGenui
	}
	return ""
}

func (h *Hub) RespondGenui(callID string, outcome gateway.GenuiOutcome) {
	h.respondGenui(callID, outcome, "", nil)
}

func (h *Hub) replyGenui(callID, text string) {
	sessionID := h.ActiveSessionID
	pasted := h.Pasted
	atts := slices.Clone(h.Attachments)
	batch := ""
	if len(atts) > 0 {
		batch = h.AttachmentBatch
	}
	message := strings.TrimSpace(strings.Join(append([]string{text}, pasted...), "\n\n"))
	if message == "" && batch == "" {
		return
	}
	h.PushPromptHistory(sessionID, message)
	h.Draft = ""
	h.Pasted = nil
	h.emitComposerReset()
	if batch != "" {
		h.ClearAttachments(false)
	}
	h.SaveActiveToBucket()
	h.respondGenui(callID, gateway.GenuiOutcome{Status: gateway.GenuiReplied, Text: message}, batch, &genuiReply{
		text: text, pasted: pasted, attachments: atts, uploads: h.pendingUploads(atts),
	})
}

type genuiReply struct {
	text        string
	pasted      []string
	attachments []StagedAttachment
	uploads     []*stagedUpload
}

func (h *Hub) respondGenui(callID string, outcome gateway.GenuiOutcome, batch string, reply *genuiReply) {
	b := h.PeekBucket(h.ActiveSessionID)
	if h.Client == nil || b == nil || b.answeringGenui == callID {
		return
	}
	sessionID := h.ActiveSessionID
	b.answeringGenui = callID
	h.emitStateChanged()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var (
			sent []StagedAttachment
			snap *gateway.SessionSnapshot
			err  error
		)
		if reply != nil {
			sent, err = awaitUploads(ctx, reply.attachments, reply.uploads)
		}
		if err == nil {
			snap, err = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.RespondGenui(ctx, sessionID, callID, outcome, batch)
			})
		}
		h.RunUI(func() {
			if err != nil {
				h.failGenui(sessionID, callID, batch, reply, sent, err)
				return
			}
			if reply != nil {
				h.releaseStagedBytes(stagedKeys(reply.attachments)...)
			}
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
		})
	}()
}

func (h *Hub) failGenui(sessionID, callID, batch string, reply *genuiReply, sent []StagedAttachment, err error) {
	if b := h.PeekBucket(sessionID); b != nil && b.answeringGenui == callID {
		b.answeringGenui = ""
	}
	if reply != nil {
		if len(sent) < len(reply.attachments) {
			sent = reply.attachments
		}
		h.restorePasted(sessionID, reply.pasted)
		h.restoreDraftAttachments(sessionID, reply.text, batch, sent)
	}
	h.Notify("error", locales.ErrBoardSubmit(err.Error()))
	h.emitStateChanged()
}

func (h *Hub) restorePasted(sessionID string, pasted []string) {
	if sessionID == h.ActiveSessionID {
		h.Pasted = slices.Concat(pasted, h.Pasted)
	} else if b := h.PeekBucket(sessionID); b != nil {
		b.Pasted = slices.Concat(pasted, b.Pasted)
	}
}
