package gateway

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

type pendingCall struct {
	ch chan ServerMessage
}

type WSGatewayClient struct {
	origin     string
	token      string
	httpClient *http.Client

	mu               sync.Mutex
	conn             *websocket.Conn
	writeMu          sync.Mutex
	pending          map[string]*pendingCall
	onEvent          func(ServerEvent)
	onDisconnect     func(error)
	hostCapabilities []string
	onHostRequest    func(HostRequest) HostResponse
	closed           bool
	seq              atomic.Int64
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

func (c *WSGatewayClient) Address() string {
	u, err := url.Parse(c.origin)
	if err != nil || u.Host == "" {
		return strings.TrimPrefix(strings.TrimPrefix(c.origin, "http://"), "https://")
	}
	return u.Host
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

func (c *WSGatewayClient) SetHostCapabilities(caps []string) {
	c.mu.Lock()
	c.hostCapabilities = append([]string(nil), caps...)
	c.mu.Unlock()
}

func (c *WSGatewayClient) OnHostRequest(fn func(HostRequest) HostResponse) {
	c.mu.Lock()
	c.onHostRequest = fn
	c.mu.Unlock()
}

func (c *WSGatewayClient) SendHostEvent(ev HostEvent) error {
	return c.sendJSON(map[string]any{
		"type":  "host_event",
		"event": ev,
	})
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
	caps := append([]string(nil), c.hostCapabilities...)
	c.mu.Unlock()

	hello := map[string]any{
		"type":    "hello",
		"version": ProtocolVersion,
	}
	if len(caps) > 0 {
		hello["capabilities"] = caps
	}
	if err := c.sendJSON(hello); err != nil {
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
		case "host_request":
			if msg.Call == nil || msg.ID == "" {
				continue
			}
			req := HostRequest{ID: msg.ID, Call: *msg.Call}
			c.mu.Lock()
			fn := c.onHostRequest
			c.mu.Unlock()
			go c.handleHostRequest(req, fn)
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

func (c *WSGatewayClient) handleHostRequest(req HostRequest, fn func(HostRequest) HostResponse) {
	var resp HostResponse
	if fn == nil {
		resp = HostResultErr(req.ID, "unsupported", "No host handler registered")
	} else {
		resp = fn(req)
		if resp.ID == "" {
			resp.ID = req.ID
		}
	}
	payload := map[string]any{
		"type": "host_response",
		"id":   resp.ID,
		"ok":   resp.OK,
	}
	if resp.OK {
		payload["result"] = resp.Result
	} else {
		errObj := resp.Error
		if errObj == nil {
			errObj = &HostError{Code: "internal_error", Message: "Host request failed"}
		}
		payload["error"] = errObj
	}
	_ = c.sendJSON(payload)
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
