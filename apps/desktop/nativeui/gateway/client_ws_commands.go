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

func (c *WSGatewayClient) AttachSession(ctx context.Context, sessionID string, takeover bool) (*SessionSnapshot, error) {
	cmd := map[string]any{"command": "attach_session", "sessionId": sessionID}
	if takeover {
		cmd["takeover"] = true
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

func (c *WSGatewayClient) DetachSession(ctx context.Context, sessionID string) error {
	_, err := c.request(ctx, map[string]any{"command": "detach_session", "sessionId": sessionID})
	return err
}

func (c *WSGatewayClient) Prompt(ctx context.Context, sessionID, message, attachmentBatch string) (*SessionSnapshot, error) {
	cmd := map[string]any{
		"command":   "prompt",
		"sessionId": sessionID,
		"message":   message,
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

func (c *WSGatewayClient) Steer(ctx context.Context, sessionID, message string) (*SessionSnapshot, error) {
	res, err := c.request(ctx, map[string]any{
		"command":   "steer",
		"sessionId": sessionID,
		"message":   message,
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	return res.Session, nil
}

func (c *WSGatewayClient) Abort(ctx context.Context, sessionID string) (*SessionSnapshot, error) {
	res, err := c.request(ctx, map[string]any{
		"command":   "abort",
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

func (c *WSGatewayClient) RecordAskAnswers(ctx context.Context, sessionID, toolCallID string, answers []AskAnswer) (*SessionSnapshot, error) {
	res, err := c.request(ctx, map[string]any{
		"command":    "record_ask_answers",
		"sessionId":  sessionID,
		"toolCallId": toolCallID,
		"answers":    answers,
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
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

func (c *WSGatewayClient) RefreshWorkspaceGit(ctx context.Context) error {
	_, err := c.request(ctx, map[string]any{
		"command": "refresh_workspace_git",
	})
	return err
}
