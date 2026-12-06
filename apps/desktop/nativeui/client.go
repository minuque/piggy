package nativeui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	TranscriptPage(ctx context.Context, sessionID string) (*TranscriptPageResponse, error)
	CreateSession(ctx context.Context, cwd string) (*SessionSnapshot, error)
	AttachSession(ctx context.Context, sessionID string, takeover bool) (*SessionSnapshot, error)
	DetachSession(ctx context.Context, sessionID string) error
	Prompt(ctx context.Context, sessionID, message string) (*SessionSnapshot, error)
	Steer(ctx context.Context, sessionID, message string) (*SessionSnapshot, error)
	Abort(ctx context.Context, sessionID string) (*SessionSnapshot, error)
	RecordAskAnswers(ctx context.Context, sessionID, toolCallID string, answers []AskAnswer) (*SessionSnapshot, error)
	RespondExtensionUI(ctx context.Context, sessionID string, resp ExtensionUIResponse) error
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
			Timeout: 15 * time.Second,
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

func (c *WSGatewayClient) getJSON(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.origin+path, nil)
	if err != nil {
		return err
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
		return fmt.Errorf("gateway http %d on %s", resp.StatusCode, path)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *WSGatewayClient) SessionCards(ctx context.Context) ([]SessionCard, error) {
	var resp SessionCardsResponse
	if err := c.getJSON(ctx, "/api/v1/platform/session-cards", &resp); err != nil {
		return nil, err
	}
	return resp.Cards, nil
}

func (c *WSGatewayClient) TranscriptPage(ctx context.Context, sessionID string) (*TranscriptPageResponse, error) {
	var resp TranscriptPageResponse
	path := "/api/v1/platform/transcript?sessionId=" + url.QueryEscape(sessionID)
	if err := c.getJSON(ctx, path, &resp); err != nil {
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

func (c *WSGatewayClient) Prompt(ctx context.Context, sessionID, message string) (*SessionSnapshot, error) {
	res, err := c.request(ctx, map[string]any{
		"command":   "prompt",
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
