package gateway

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/net/websocket"
)

func benchReadLoop(b *testing.B, frame string) {
	b.Helper()
	start := make(chan struct{})
	server := httptest.NewServer(websocket.Handler(func(conn *websocket.Conn) {
		var hello string
		if websocket.Message.Receive(conn, &hello) != nil {
			return
		}
		_ = websocket.Message.Send(conn, `{"type":"hello","ok":true,"snapshot":{}}`)
		<-start
		for range b.N {
			if websocket.Message.Send(conn, frame) != nil {
				return
			}
		}
		_ = websocket.Message.Receive(conn, &hello)
	}))
	defer server.Close()
	client := NewWSGatewayClient(server.URL, "")
	done := make(chan struct{})
	seen := 0
	client.OnEvent(func(ServerEvent) {
		if seen++; seen == b.N {
			close(done)
		}
	})
	if _, err := client.Connect(context.Background()); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(frame)))
	b.ReportAllocs()
	b.ResetTimer()
	close(start)
	<-done
	b.StopTimer()
	_ = client.Close()
}

func BenchmarkReadLoopDelta(b *testing.B) {
	benchReadLoop(b, `{"type":"event","event":{"type":"session_progress","sessionId":"s1","progress":{"type":"assistant_delta","messageId":"a1","contentIndex":0,"kind":"text","delta":"incremental text"}}}`)
}

func BenchmarkReadLoopSnapshot(b *testing.B) {
	items := make([]string, 200)
	for i := range items {
		items[i] = fmt.Sprintf(`{"id":"a%d","role":"assistant","timestamp":1,"content":[{"type":"text","text":%q}]}`, i, strings.Repeat("resolver output ", 300))
	}
	benchReadLoop(b, `{"type":"event","event":{"type":"session_snapshot","snapshot":{"id":"s1","phase":"idle","transcript":[`+strings.Join(items, ",")+`]}}}`)
}
