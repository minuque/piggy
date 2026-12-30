package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type unreadableClient struct{ *stubCreateClient }

func (unreadableClient) TranscriptPage(context.Context, string, string, string) (*gateway.TranscriptPageResponse, error) {
	return nil, errors.New("unreadable")
}

func (unreadableClient) AttachSession(context.Context, string, string) (*gateway.SessionSnapshot, error) {
	return nil, errors.New("unreadable")
}

func (unreadableClient) WatchSession(context.Context, string) error { return nil }

func (unreadableClient) WorkspaceCommands(context.Context, string, string) (*gateway.WorkspaceCommandsResponse, error) {
	return &gateway.WorkspaceCommandsResponse{}, nil
}

func TestHistoryFailurePageIsNotRepeatedByNotice(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	tasks := make(chan func(), 16)
	var notices []string
	h := NewHub(unreadableClient{&stubCreateClient{}}, "", HubHooks{
		RunUI:    func(fn func()) { tasks <- fn },
		OnNotice: func(_, text string) { notices = append(notices, text) },
	})
	h.SelectSession("s1")
	for {
		select {
		case fn := <-tasks:
			fn()
			continue
		case <-time.After(200 * time.Millisecond):
		}
		break
	}
	if !h.Bucket("s1").HistoryFailed {
		t.Fatal("setup: history should have failed")
	}
	if len(notices) != 0 {
		t.Fatalf("页面已经说了读取失败，不该再弹提示: %v", notices)
	}
}
