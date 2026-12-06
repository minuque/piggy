package nativeui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/net/websocket"
)

type GatewayClient interface {
	Connect(ctx context.Context) (*ServerSnapshot, error)
	Close() error
	SessionCards(ctx context.Context) ([]SessionCard, error)
	SessionArchives(ctx context.Context) (map[string]int64, error)
	PatchSessionArchives(ctx context.Context, archive, unarchive []string) (map[string]int64, error)
	RenameSession(ctx context.Context, id, name string) error
	DeleteSession(ctx context.Context, id string) error
	TranscriptPage(ctx context.Context, sessionID, known, after string) (*TranscriptPageResponse, error)
	TranscriptItem(ctx context.Context, sessionID, itemID string) (*TranscriptItem, error)
	FetchBytes(ctx context.Context, path string) ([]byte, string, error)
	Preferences(ctx context.Context) (*UserPreferences, bool, error)
	PatchPreferences(ctx context.Context, patch map[string]any) (*UserPreferences, error)
	ContextUsage(ctx context.Context, sessionID string) (*ContextUsageEstimate, error)
	SearchFiles(ctx context.Context, cwd, query string) ([]FileSearchEntry, error)
	WorkspaceCommands(ctx context.Context, cwd, sessionID string) (*WorkspaceCommandsResponse, error)
	StageAttachment(ctx context.Context, batch, name, mimeType string, data []byte) (string, error)
	DiscardAttachments(ctx context.Context, batch string) error
	GitDiff(ctx context.Context, cwd string) (*GitDiff, error)
	ListDirectory(ctx context.Context, cwd, relPath string) ([]DirectoryEntry, error)
	ReadFileText(ctx context.Context, cwd, relPath string) (*FileTextResponse, error)
	SearchContent(ctx context.Context, cwd, query string) (*ContentSearchResponse, error)
	CreateSession(ctx context.Context, cwd string) (*SessionSnapshot, error)
	AttachSession(ctx context.Context, sessionID string, takeover bool) (*SessionSnapshot, error)
	DetachSession(ctx context.Context, sessionID string) error
	Prompt(ctx context.Context, sessionID, message, attachmentBatch string) (*SessionSnapshot, error)
	Steer(ctx context.Context, sessionID, message string) (*SessionSnapshot, error)
	Abort(ctx context.Context, sessionID string) (*SessionSnapshot, error)
	SetModel(ctx context.Context, sessionID string, model ModelRef) (*SessionSnapshot, error)
	SetThinkingLevel(ctx context.Context, sessionID, level string) (*SessionSnapshot, error)
	Compact(ctx context.Context, sessionID, instructions string) (*SessionSnapshot, error)
	Reload(ctx context.Context, sessionID string) (*SessionSnapshot, error)
	RecordAskAnswers(ctx context.Context, sessionID, toolCallID string, answers []AskAnswer) (*SessionSnapshot, error)
	RespondExtensionUI(ctx context.Context, sessionID string, resp ExtensionUIResponse) error
	WatchSession(ctx context.Context, sessionID string) error
	UnwatchSession(ctx context.Context, sessionID string) error
	StopTask(ctx context.Context, sessionID, taskID string) (*SessionSnapshot, error)
	RefreshWorkspaceGit(ctx context.Context) error
	DoJSON(ctx context.Context, method, path string, body any, out any) error
	OnEvent(fn func(ServerEvent))
	OnDisconnect(fn func(error))
}

type pendingCall struct {
	ch chan ServerMessage
}

type WSGatewayClient struct {
	origin     string
	token      string
	httpClient *http.Client

	mu           sync.Mutex
	conn         *websocket.Conn
	writeMu      sync.Mutex
	pending      map[string]*pendingCall
	onEvent      func(ServerEvent)
	onDisconnect func(error)
	closed       bool
	seq          atomic.Int64
}

func NewWSGatewayClient(origin, token string) *WSGatewayClient {
	return &WSGatewayClient{
		origin: strings.TrimRight(origin, "/"),
		token:  token,
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
		pending: make(map[string]*pendingCall),
	}
}

func (c *WSGatewayClient) OnEvent(fn func(ServerEvent)) {
	c.mu.Lock()
	c.onEvent = fn
	c.mu.Unlock()
}

func (c *WSGatewayClient) OnDisconnect(fn func(error)) {
	c.mu.Lock()
	c.onDisconnect = fn
	c.mu.Unlock()
}

func (c *WSGatewayClient) wsURL() (string, error) {
	u, err := url.Parse(c.origin)
	if err != nil {
		return "", err
	}
	if u.Scheme == "https" {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}
	u.Path = WebSocketPath
	u.RawQuery = ""
	return u.String(), nil
}

func (c *WSGatewayClient) Connect(ctx context.Context) (*ServerSnapshot, error) {
	rawURL, err := c.wsURL()
	if err != nil {
		return nil, err
	}
	cfg, err := websocket.NewConfig(rawURL, c.origin)
	if err != nil {
		return nil, err
	}
	if c.token != "" {
		cfg.Header.Set("Authorization", "Bearer "+c.token)
	}
	conn, err := websocket.DialConfig(cfg)
	if err != nil {
		return nil, err
	}
	conn.MaxPayloadBytes = 16 * 1024 * 1024

	c.mu.Lock()
	c.conn = conn
	c.closed = false
	c.mu.Unlock()

	if err := c.sendJSON(map[string]any{
		"type":    "hello",
		"version": ProtocolVersion,
	}); err != nil {
		_ = conn.Close()
		return nil, err
	}

	var raw string
	if err := websocket.Message.Receive(conn, &raw); err != nil {
		_ = conn.Close()
		return nil, err
	}
	var msg ServerMessage
	if err := json.Unmarshal([]byte(raw), &msg); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if msg.Type == "hello_error" && msg.Error != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("%s: %s", msg.Error.Code, msg.Error.Message)
	}
	if msg.Type != "hello" || msg.Snapshot == nil {
		_ = conn.Close()
		return nil, fmt.Errorf("unexpected handshake frame: %s", msg.Type)
	}

	go c.readLoop(conn)
	return msg.Snapshot, nil
}

func (c *WSGatewayClient) readLoop(conn *websocket.Conn) {
	var readErr error
	for {
		var raw string
		if err := websocket.Message.Receive(conn, &raw); err != nil {
			readErr = err
			break
		}
		var msg ServerMessage
		if err := json.Unmarshal([]byte(raw), &msg); err != nil {
			continue
		}
		switch msg.Type {
		case "response":
			c.mu.Lock()
			call := c.pending[msg.ID]
			delete(c.pending, msg.ID)
			c.mu.Unlock()
			if call != nil {
				select {
				case call.ch <- msg:
				default:
				}
			}
		case "event":
			if msg.Event == nil {
				continue
			}
			c.mu.Lock()
			fn := c.onEvent
			c.mu.Unlock()
			if fn != nil {
				fn(*msg.Event)
			}
		}
	}

	c.mu.Lock()
	closed := c.closed
	onDisc := c.onDisconnect
	for id, call := range c.pending {
		close(call.ch)
		delete(c.pending, id)
	}
	c.mu.Unlock()

	if !closed && onDisc != nil {
		onDisc(readErr)
	}
}

func (c *WSGatewayClient) Close() error {
	c.mu.Lock()
	c.closed = true
	conn := c.conn
	c.conn = nil
	c.mu.Unlock()
	if conn != nil {
		return conn.Close()
	}
	return nil
}

func (c *WSGatewayClient) sendJSON(v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	c.mu.Lock()
	conn := c.conn
	c.mu.Unlock()
	if conn == nil {
		return errors.New("gateway websocket not connected")
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return websocket.Message.Send(conn, string(payload))
}

func (c *WSGatewayClient) request(ctx context.Context, command map[string]any) (*CommandResult, error) {
	id := fmt.Sprintf("req-%d", c.seq.Add(1))
	call := &pendingCall{ch: make(chan ServerMessage, 1)}
	c.mu.Lock()
	if c.conn == nil {
		c.mu.Unlock()
		return nil, errors.New("gateway websocket not connected")
	}
	c.pending[id] = call
	c.mu.Unlock()

	if err := c.sendJSON(map[string]any{
		"type":    "request",
		"id":      id,
		"command": command,
	}); err != nil {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
		return nil, err
	}

	select {
	case msg, ok := <-call.ch:
		if !ok {
			return nil, errors.New("gateway connection closed")
		}
		if !msg.OK {
			if msg.Error != nil {
				return nil, fmt.Errorf("%s: %s", msg.Error.Code, msg.Error.Message)
			}
			return nil, errors.New("gateway command failed")
		}
		return msg.Result, nil
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
		return nil, ctx.Err()
	}
}

func (c *WSGatewayClient) DoJSON(ctx context.Context, method, path string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.origin+path, bodyReader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msgBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("gateway http %d on %s: %s", resp.StatusCode, path, strings.TrimSpace(string(msgBytes)))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *WSGatewayClient) SessionCards(ctx context.Context) ([]SessionCard, error) {
	var resp SessionCardsResponse
	if err := c.DoJSON(ctx, http.MethodGet, "/api/v1/platform/session-cards", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Cards, nil
}

func (c *WSGatewayClient) SessionArchives(ctx context.Context) (map[string]int64, error) {
	var resp SessionArchivesResponse
	if err := c.DoJSON(ctx, http.MethodGet, "/api/v1/platform/session-archives", nil, &resp); err != nil {
		return nil, err
	}
	if resp.Archives == nil {
		return map[string]int64{}, nil
	}
	return resp.Archives, nil
}

func (c *WSGatewayClient) PatchSessionArchives(ctx context.Context, archive, unarchive []string) (map[string]int64, error) {
	patch := map[string]any{}
	if len(archive) > 0 {
		patch["archive"] = archive
	}
	if len(unarchive) > 0 {
		patch["unarchive"] = unarchive
	}
	var resp SessionArchivesResponse
	if err := c.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/session-archives", patch, &resp); err != nil {
		return nil, err
	}
	return resp.Archives, nil
}

func (c *WSGatewayClient) RenameSession(ctx context.Context, id, name string) error {
	return c.DoJSON(ctx, http.MethodPost, "/api/v1/platform/rename-session", map[string]string{
		"id":   id,
		"name": name,
	}, nil)
}

func (c *WSGatewayClient) DeleteSession(ctx context.Context, id string) error {
	return c.DoJSON(ctx, http.MethodPost, "/api/v1/platform/delete-session", map[string]string{
		"id": id,
	}, nil)
}

func (c *WSGatewayClient) TranscriptPage(ctx context.Context, sessionID, known, after string) (*TranscriptPageResponse, error) {
	var resp TranscriptPageResponse
	q := url.Values{}
	q.Set("sessionId", sessionID)
	if known != "" {
		q.Set("known", known)
	}
	if after != "" {
		q.Set("after", after)
	}
	path := "/api/v1/platform/transcript?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) TranscriptItem(ctx context.Context, sessionID, itemID string) (*TranscriptItem, error) {
	var resp TranscriptItemResponse
	q := url.Values{}
	q.Set("sessionId", sessionID)
	q.Set("id", itemID)
	path := "/api/v1/platform/transcript/item?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Item, nil
}

func (c *WSGatewayClient) FetchBytes(ctx context.Context, path string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.origin+path, nil)
	if err != nil {
		return nil, "", err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msgBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, "", fmt.Errorf("gateway http %d on %s: %s", resp.StatusCode, path, strings.TrimSpace(string(msgBytes)))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 20*1024*1024))
	if err != nil {
		return nil, "", err
	}
	return data, resp.Header.Get("Content-Type"), nil
}

func (c *WSGatewayClient) Preferences(ctx context.Context) (*UserPreferences, bool, error) {
	var resp PreferencesResponse
	if err := c.DoJSON(ctx, http.MethodGet, "/api/v1/platform/preferences", nil, &resp); err != nil {
		return nil, false, err
	}
	return &resp.Preferences, resp.Exists, nil
}

func (c *WSGatewayClient) PatchPreferences(ctx context.Context, patch map[string]any) (*UserPreferences, error) {
	var resp PreferencesResponse
	if err := c.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/preferences", patch, &resp); err != nil {
		return nil, err
	}
	return &resp.Preferences, nil
}

func (c *WSGatewayClient) ContextUsage(ctx context.Context, sessionID string) (*ContextUsageEstimate, error) {
	var resp ContextUsageResponse
	path := "/api/v1/platform/context-usage?sessionId=" + url.QueryEscape(sessionID)
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Usage, nil
}

func (c *WSGatewayClient) SearchFiles(ctx context.Context, cwd, query string) ([]FileSearchEntry, error) {
	var resp FileSearchResponse
	path := fmt.Sprintf("/api/v1/platform/files?cwd=%s&q=%s", url.QueryEscape(cwd), url.QueryEscape(query))
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Entries, nil
}

func (c *WSGatewayClient) WorkspaceCommands(ctx context.Context, cwd, sessionID string) (*WorkspaceCommandsResponse, error) {
	var resp WorkspaceCommandsResponse
	path := fmt.Sprintf("/api/v1/platform/skills?cwd=%s", url.QueryEscape(cwd))
	if sessionID != "" {
		path += "&sessionId=" + url.QueryEscape(sessionID)
	}
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) StageAttachment(ctx context.Context, batch, name, mimeType string, data []byte) (string, error) {
	path := fmt.Sprintf("/api/v1/platform/attachments/stage?batch=%s&name=%s&mimeType=%s",
		url.QueryEscape(batch), url.QueryEscape(name), url.QueryEscape(mimeType))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.origin+path, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mimeType)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msgBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("stage attachment http %d: %s", resp.StatusCode, strings.TrimSpace(string(msgBytes)))
	}
	var out StageAttachmentResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return out.ID, nil
}

func (c *WSGatewayClient) DiscardAttachments(ctx context.Context, batch string) error {
	return c.DoJSON(ctx, http.MethodPost, "/api/v1/platform/attachments/discard", map[string]string{
		"batch": batch,
	}, nil)
}

func (c *WSGatewayClient) GitDiff(ctx context.Context, cwd string) (*GitDiff, error) {
	var resp GitDiffResponse
	path := "/api/v1/platform/git/diff?cwd=" + url.QueryEscape(cwd)
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Diff, nil
}

func (c *WSGatewayClient) ListDirectory(ctx context.Context, cwd, relPath string) ([]DirectoryEntry, error) {
	var resp DirectoryListResponse
	path := fmt.Sprintf("/api/v1/platform/fs/list?cwd=%s&path=%s", url.QueryEscape(cwd), url.QueryEscape(relPath))
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Entries, nil
}

func (c *WSGatewayClient) ReadFileText(ctx context.Context, cwd, relPath string) (*FileTextResponse, error) {
	var resp FileTextResponse
	path := fmt.Sprintf("/api/v1/platform/fs/text?cwd=%s&path=%s", url.QueryEscape(cwd), url.QueryEscape(relPath))
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) SearchContent(ctx context.Context, cwd, query string) (*ContentSearchResponse, error) {
	var resp ContentSearchResponse
	path := fmt.Sprintf("/api/v1/platform/fs/search?cwd=%s&q=%s", url.QueryEscape(cwd), url.QueryEscape(query))
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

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
