package nativeui

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestMain(m *testing.M) {
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	home, err := os.MkdirTemp("", "piggy-nativeui-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("PIGGY_HOME", home)
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

type promptCaptureClient struct {
	gateway.GatewayClient
	mu       sync.Mutex
	prompts  []string
	aborts   int
	snapshot *gateway.ServerSnapshot
}

func (c *promptCaptureClient) Prompt(_ context.Context, _, message, _, _ string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.prompts = append(c.prompts, message)
	c.mu.Unlock()
	return nil, nil
}

func (c *promptCaptureClient) CreateSession(_ context.Context, cwd string) (*gateway.SessionSnapshot, error) {
	return &gateway.SessionSnapshot{
		ID:       "created-s1",
		Name:     "新会话",
		Cwd:      cwd,
		Phase:    "idle",
		Attached: true,
		Revision: 1,
	}, nil
}

func (c *promptCaptureClient) WorkspaceCommands(_ context.Context, _, _ string) (*gateway.WorkspaceCommandsResponse, error) {
	return &gateway.WorkspaceCommandsResponse{}, nil
}

func (c *promptCaptureClient) GitDiffWithOptions(_ context.Context, _, _, _ string, _ bool) (*gateway.GitDiff, error) {
	return &gateway.GitDiff{}, nil
}

func (c *promptCaptureClient) ContextUsage(context.Context, string) (*gateway.ContextUsageEstimate, error) {
	return nil, nil
}

func (c *promptCaptureClient) Abort(_ context.Context, _, _ string) (*gateway.SessionSnapshot, *gateway.RestoredDraft, error) {
	c.mu.Lock()
	c.aborts++
	c.mu.Unlock()
	return nil, nil, nil
}

func (c *promptCaptureClient) Connect(_ context.Context) (*gateway.ServerSnapshot, error) {
	if c.snapshot != nil {
		return c.snapshot, nil
	}
	return &gateway.ServerSnapshot{}, nil
}

func (c *promptCaptureClient) SessionCards(_ context.Context) ([]gateway.SessionCard, error) {
	if c.snapshot == nil {
		return nil, nil
	}
	cards := make([]gateway.SessionCard, 0, len(c.snapshot.Sessions))
	for _, s := range c.snapshot.Sessions {
		cards = append(cards, gateway.SessionCard{ID: s.ID})
	}
	return cards, nil
}

func (c *promptCaptureClient) SessionArchives(_ context.Context) (map[string]int64, error) {
	return map[string]int64{}, nil
}

func (c *promptCaptureClient) Preferences(_ context.Context) (*gateway.UserPreferences, bool, error) {
	return nil, false, nil
}

func (c *promptCaptureClient) DoJSON(_ context.Context, _, _ string, _ any, _ any) error {
	return errors.New("stub: no JSON endpoints")
}

func (c *promptCaptureClient) RespondExtensionUI(_ context.Context, _ string, _ gateway.ExtensionUIResponse) error {
	return nil
}

func (c *promptCaptureClient) SetHostCapabilities(_ []string) {}

func (c *promptCaptureClient) OnHostRequest(_ func(gateway.HostRequest) gateway.HostResponse) {}

func (c *promptCaptureClient) OnEvent(_ func(gateway.ServerEvent)) {}

func (c *promptCaptureClient) OnDisconnect(_ func(error)) {}

func newDropWorkbench(t *testing.T) (*Workbench, *ui.Tester) {
	t.Helper()
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{BetaEntries: true})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "当前会话", Cwd: dropCwd, UpdatedAt: 2000},
			{ID: "s2", SessionName: "目标会话", Cwd: dropCwd, UpdatedAt: 1000},
		},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.sidebar.SyncStatus(wb.hub)
	wb.sidebar.Rebuild(wb.hub)
	return wb, ui.NewTester(wb.View, 1100, 720)
}
