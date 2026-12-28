package gateway

import (
	"context"
	"errors"
	"strings"
)

func (c *WSGatewayClient) CreateSession(ctx context.Context, cwd string) (*SessionSnapshot, error) {
	cmd := map[string]any{"command": "create_session"}
	if cwd != "" {
		cmd["cwd"] = cwd
	} else {
		cmd["workspace"] = map[string]any{"access": "write"}
	}
	res, err := c.request(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Session == nil {
		return nil, errors.New("empty session snapshot")
	}
	return res.Session, nil
}

func (c *WSGatewayClient) ForkSession(ctx context.Context, sessionID, entryID string) (*SessionSnapshot, string, error) {
	cmd := map[string]any{"command": "fork_session", "sessionId": sessionID}
	if entryID != "" {
		cmd["entryId"] = entryID
	}
	res, err := c.request(ctx, cmd)
	if err != nil {
		return nil, "", err
	}
	if res == nil || res.Session == nil {
		return nil, "", errors.New("empty session snapshot")
	}
	return res.Session, res.EditorText, nil
}

func (c *WSGatewayClient) CreateSideChat(ctx context.Context, sessionID, entryID string, model *ModelRef, thinkingLevel string) (*SessionSnapshot, *SessionMetadata, error) {
	cmd := map[string]any{"command": "create_sidechat", "sessionId": sessionID}
	if entryID != "" {
		cmd["entryId"] = entryID
	}
	if model != nil && model.ID != "" {
		cmd["model"] = model
	}
	if thinkingLevel != "" {
		cmd["thinkingLevel"] = thinkingLevel
	}
	res, err := c.request(ctx, cmd)
	if err != nil {
		return nil, nil, err
	}
	if res == nil || res.Session == nil || res.Metadata == nil {
		return nil, nil, errors.New("empty side chat result")
	}
	return res.Session, res.Metadata, nil
}

func (c *WSGatewayClient) SessionTree(ctx context.Context, sessionID string) (*SessionTreeView, error) {
	res, err := c.request(ctx, map[string]any{"command": "get_tree", "sessionId": sessionID})
	if err != nil {
		return nil, err
	}
	if res == nil || res.Tree == nil {
		return nil, errors.New("empty session tree")
	}
	return res.Tree, nil
}

func (c *WSGatewayClient) NavigateTree(ctx context.Context, sessionID, entryID string, summarize bool) (*SessionSnapshot, string, error) {
	res, err := c.request(ctx, map[string]any{
		"command":   "navigate_tree",
		"sessionId": sessionID,
		"entryId":   entryID,
		"summarize": summarize,
	})
	if err != nil {
		return nil, "", err
	}
	if res == nil {
		return nil, "", nil
	}
	return res.Session, res.EditorText, nil
}

func (c *WSGatewayClient) AttachSession(ctx context.Context, sessionID, after string) (*SessionSnapshot, error) {
	cmd := map[string]any{"command": "attach_session", "sessionId": sessionID}
	if after != "" {
		cmd["after"] = after
	}
	res, err := c.request(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Session == nil {
		return nil, errors.New("empty session snapshot")
	}
	return res.Session, nil
}

func (c *WSGatewayClient) SyncHistory(ctx context.Context, sessionID, after string) error {
	cmd := map[string]any{"command": "sync_history", "sessionId": sessionID}
	if after != "" {
		cmd["after"] = after
	}
	_, err := c.request(ctx, cmd)
	return err
}

func (c *WSGatewayClient) DetachSession(ctx context.Context, sessionID string) error {
	_, err := c.request(ctx, map[string]any{"command": "detach_session", "sessionId": sessionID})
	return err
}

func (c *WSGatewayClient) Prompt(ctx context.Context, sessionID, message, attachmentBatch, requestID string) (*SessionSnapshot, error) {
	return c.sessionCommand(ctx, sendCommand("prompt", sessionID, message, attachmentBatch, requestID))
}

func (c *WSGatewayClient) Shell(ctx context.Context, sessionID, line string, excludeFromContext bool) (*SessionSnapshot, error) {
	cmd := map[string]any{
		"command":   "shell",
		"sessionId": sessionID,
		"line":      line,
	}
	if excludeFromContext {
		cmd["excludeFromContext"] = true
	}
	res, err := c.request(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	return res.Session, nil
}

func (c *WSGatewayClient) Steer(ctx context.Context, sessionID, message, attachmentBatch, requestID string) (*SessionSnapshot, error) {
	return c.sessionCommand(ctx, sendCommand("steer", sessionID, message, attachmentBatch, requestID))
}

func (c *WSGatewayClient) FollowUp(ctx context.Context, sessionID, message, attachmentBatch, requestID string) (*SessionSnapshot, error) {
	return c.sessionCommand(ctx, sendCommand("follow_up", sessionID, message, attachmentBatch, requestID))
}

func (c *WSGatewayClient) MoveQueued(ctx context.Context, sessionID, queueID string, index int) (*SessionSnapshot, error) {
	return c.sessionCommand(ctx, map[string]any{
		"command":   "move_queued",
		"sessionId": sessionID,
		"queueId":   queueID,
		"index":     index,
	})
}

func (c *WSGatewayClient) EditQueued(ctx context.Context, sessionID, queueID, message string, keepAttachmentIDs []string, attachmentBatch string) (*SessionSnapshot, error) {
	if keepAttachmentIDs == nil {
		keepAttachmentIDs = []string{}
	}
	return c.sessionCommand(ctx, withBatch(map[string]any{
		"command":           "edit_queued",
		"sessionId":         sessionID,
		"queueId":           queueID,
		"message":           message,
		"keepAttachmentIds": keepAttachmentIDs,
	}, attachmentBatch))
}

func (c *WSGatewayClient) RemoveQueued(ctx context.Context, sessionID, queueID string) (*SessionSnapshot, error) {
	return c.sessionCommand(ctx, map[string]any{
		"command":   "remove_queued",
		"sessionId": sessionID,
		"queueId":   queueID,
	})
}

func (c *WSGatewayClient) SteerQueued(ctx context.Context, sessionID, queueID string) (*SessionSnapshot, error) {
	return c.sessionCommand(ctx, map[string]any{
		"command":   "steer_queued",
		"sessionId": sessionID,
		"queueId":   queueID,
	})
}

func (c *WSGatewayClient) InterruptQueued(ctx context.Context, sessionID, queueID string) (*SessionSnapshot, error) {
	return c.sessionCommand(ctx, map[string]any{
		"command":   "interrupt_queued",
		"sessionId": sessionID,
		"queueId":   queueID,
	})
}

func (c *WSGatewayClient) Abort(ctx context.Context, sessionID, attachmentBatch string) (*SessionSnapshot, *RestoredDraft, error) {
	return c.restoringCommand(ctx, withBatch(map[string]any{
		"command":   "abort",
		"sessionId": sessionID,
	}, attachmentBatch))
}

func sendCommand(command, sessionID, message, attachmentBatch, requestID string) map[string]any {
	cmd := withBatch(map[string]any{
		"command":   command,
		"sessionId": sessionID,
		"message":   message,
	}, attachmentBatch)
	if requestID != "" {
		cmd["requestId"] = requestID
	}
	return cmd
}

func withBatch(cmd map[string]any, attachmentBatch string) map[string]any {
	if attachmentBatch != "" {
		cmd["attachmentBatch"] = attachmentBatch
	}
	return cmd
}

func (c *WSGatewayClient) sessionCommand(ctx context.Context, cmd map[string]any) (*SessionSnapshot, error) {
	res, err := c.request(ctx, cmd)
	if err != nil || res == nil {
		return nil, err
	}
	return res.Session, nil
}

func (c *WSGatewayClient) restoringCommand(ctx context.Context, cmd map[string]any) (*SessionSnapshot, *RestoredDraft, error) {
	res, err := c.request(ctx, cmd)
	if err != nil || res == nil {
		return nil, nil, err
	}
	return res.Session, res.Restored, nil
}

func (c *WSGatewayClient) SetModel(ctx context.Context, sessionID string, model ModelRef) (*SessionSnapshot, error) {
	res, err := c.request(ctx, map[string]any{
		"command":   "set_model",
		"sessionId": sessionID,
		"model":     model,
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	return res.Session, nil
}

func (c *WSGatewayClient) SetThinkingLevel(ctx context.Context, sessionID, level string) (*SessionSnapshot, error) {
	res, err := c.request(ctx, map[string]any{
		"command":   "set_thinking_level",
		"sessionId": sessionID,
		"level":     level,
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	return res.Session, nil
}

func (c *WSGatewayClient) Compact(ctx context.Context, sessionID, instructions string) (*SessionSnapshot, error) {
	cmd := map[string]any{
		"command":   "compact",
		"sessionId": sessionID,
	}
	if strings.TrimSpace(instructions) != "" {
		cmd["instructions"] = instructions
	}
	res, err := c.request(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	return res.Session, nil
}

func (c *WSGatewayClient) Reload(ctx context.Context, sessionID string) (*SessionSnapshot, error) {
	res, err := c.request(ctx, map[string]any{
		"command":   "reload",
		"sessionId": sessionID,
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	return res.Session, nil
}

func (c *WSGatewayClient) RecordAskAnswers(ctx context.Context, sessionID, toolCallID string, answers []AskAnswer, text, attachmentBatch string) (*SessionSnapshot, error) {
	cmd := map[string]any{
		"command":    "record_ask_answers",
		"sessionId":  sessionID,
		"toolCallId": toolCallID,
		"answers":    answers,
		"text":       text,
	}
	if attachmentBatch != "" {
		cmd["attachmentBatch"] = attachmentBatch
	}
	res, err := c.request(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	return res.Session, nil
}

func (c *WSGatewayClient) DeclineAsk(ctx context.Context, sessionID, toolCallID string) (*SessionSnapshot, error) {
	res, err := c.request(ctx, map[string]any{
		"command":    "decline_ask",
		"sessionId":  sessionID,
		"toolCallId": toolCallID,
	})
	if err != nil || res == nil {
		return nil, err
	}
	return res.Session, nil
}

func (c *WSGatewayClient) RespondGenui(ctx context.Context, sessionID, toolCallID string, outcome GenuiOutcome, attachmentBatch string) (*SessionSnapshot, error) {
	cmd := map[string]any{
		"command":    "respond_genui",
		"sessionId":  sessionID,
		"toolCallId": toolCallID,
		"outcome":    outcome,
	}
	if attachmentBatch != "" {
		cmd["attachmentBatch"] = attachmentBatch
	}
	res, err := c.request(ctx, cmd)
	if err != nil || res == nil {
		return nil, err
	}
	return res.Session, nil
}

func (c *WSGatewayClient) RespondExtensionUI(ctx context.Context, sessionID string, resp ExtensionUIResponse) error {
	_, err := c.request(ctx, map[string]any{
		"command":   "extension_ui_response",
		"sessionId": sessionID,
		"response":  resp,
	})
	return err
}

func (c *WSGatewayClient) WatchSession(ctx context.Context, sessionID string) error {
	_, err := c.request(ctx, map[string]any{
		"command":   "watch_session",
		"sessionId": sessionID,
	})
	return err
}

func (c *WSGatewayClient) UnwatchSession(ctx context.Context, sessionID string) error {
	_, err := c.request(ctx, map[string]any{
		"command":   "unwatch_session",
		"sessionId": sessionID,
	})
	return err
}

func (c *WSGatewayClient) StopTask(ctx context.Context, sessionID, taskID string) (*SessionSnapshot, error) {
	res, err := c.request(ctx, map[string]any{
		"command":   "stop_task",
		"sessionId": sessionID,
		"taskId":    taskID,
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	return res.Session, nil
}
