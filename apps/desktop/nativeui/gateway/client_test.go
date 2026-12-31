package gateway

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"golang.org/x/net/websocket"
)

func TestCommandFailureKeepsProtocolErrorCode(t *testing.T) {
	server := httptest.NewServer(websocket.Handler(func(conn *websocket.Conn) {
		var frame string
		if websocket.Message.Receive(conn, &frame) != nil {
			return
		}
		_ = websocket.Message.Send(conn, `{"type":"hello","ok":true,"snapshot":{}}`)
		if websocket.Message.Receive(conn, &frame) != nil {
			return
		}
		var request struct {
			ID string `json:"id"`
		}
		if json.Unmarshal([]byte(frame), &request) != nil {
			return
		}
		_ = websocket.Message.Send(conn, `{"type":"response","id":"`+request.ID+`","ok":false,"error":{"code":"session_locked","message":"unfinished turn elsewhere"}}`)
		_ = websocket.Message.Receive(conn, &frame)
	}))
	defer server.Close()
	client := NewWSGatewayClient(server.URL, "")
	if _, err := client.Connect(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	_, err := client.AttachSession(context.Background(), "s1", "")
	if !HasCode(err, CodeSessionLocked) {
		t.Fatalf("callers branch on the error code, got %T: %v", err, err)
	}
}
