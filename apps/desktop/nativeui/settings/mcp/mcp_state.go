package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type Actions = shared.Actions

type State struct {
	*shared.Host
	Scope  gateway.McpScopePayload
	Probes map[string]gateway.McpProbeItem
	UI     *UIState
}

func NewState() *State {
	return &State{Probes: make(map[string]gateway.McpProbeItem), UI: newUIState()}
}

const defaultNewMcpJSON = "{\n  \"mcpServers\": {\n    \"my-server\": {\n      \"url\": \"https://example.com/mcp\"\n    }\n  }\n}"

type McpLoginState struct {
	Phase           string
	ServerName      string
	LoginID         string
	StatusText      string
	AuthURL         string
	Instructions    string
	DeviceCode      string
	VerificationURI string
	Error           string
	cancel          context.CancelFunc
}

type UIState struct {
	Search          *ui.Signal[string]
	SelectedName    *ui.Signal[string]
	SelectedKind    *ui.Signal[string]
	Creating        *ui.Signal[bool]
	CreateMode      *ui.Signal[int]
	SubTab          *ui.Signal[int]
	ConfigMode      *ui.Signal[int]
	ToolSearch      *ui.Signal[string]
	ToolFilter      *ui.Signal[int]
	Probing         *ui.Signal[bool]
	Saving          *ui.Signal[bool]
	DeleteConfirm   *ui.Signal[bool]
	DeleteTarget    *ui.Signal[string]
	DraftSourceName string
	DraftName       *ui.Signal[string]
	DraftTransport  *ui.Signal[string]
	DraftURL        *ui.Signal[string]
	DraftCommand    *ui.Signal[string]
	DraftArgs       *ui.Signal[string]
	DraftEnv        *ui.Signal[string]
	DraftHeaders    *ui.Signal[string]
	DraftJSON       *ui.Signal[string]
	CreateJSON      *ui.Signal[string]
	LoginRev        *ui.Signal[uint64]
	Login           McpLoginState
}

func newUIState() *UIState {
	return &UIState{
		Search:         ui.NewSignal(""),
		SelectedName:   ui.NewSignal(""),
		SelectedKind:   ui.NewSignal(""),
		Creating:       ui.NewSignal(false),
		CreateMode:     ui.NewSignal(0),
		SubTab:         ui.NewSignal(0),
		ConfigMode:     ui.NewSignal(0),
		ToolSearch:     ui.NewSignal(""),
		ToolFilter:     ui.NewSignal(0),
		Probing:        ui.NewSignal(false),
		Saving:         ui.NewSignal(false),
		DeleteConfirm:  ui.NewSignal(false),
		DeleteTarget:   ui.NewSignal(""),
		DraftName:      ui.NewSignal(""),
		DraftTransport: ui.NewSignal("http"),
		DraftURL:       ui.NewSignal(""),
		DraftCommand:   ui.NewSignal(""),
		DraftArgs:      ui.NewSignal(""),
		DraftEnv:       ui.NewSignal(""),
		DraftHeaders:   ui.NewSignal(""),
		DraftJSON:      ui.NewSignal("{}"),
		CreateJSON:     ui.NewSignal(defaultNewMcpJSON),
		LoginRev:       ui.NewSignal(uint64(0)),
		Login:          McpLoginState{Phase: "idle"},
	}
}

func (m *UIState) bumpLogin() {
	m.LoginRev.Update(func(v uint64) uint64 { return v + 1 })
}

func syncMcpSelection(st *State) {
	mui := st.UI
	if mui == nil || mui.Creating.Peek() {
		return
	}
	curName := mui.SelectedName.Peek()
	curKind := mui.SelectedKind.Peek()
	if curName != "" {
		switch curKind {
		case "own":
			if srv := findMcpServer(st.Scope.Servers, curName); srv != nil {
				loadMcpDraft(mui, *srv)
				return
			}
		case "inherited":
			if findMcpServer(st.Scope.Inherited, curName) != nil {
				return
			}
		case "invalid":
			if findMcpInvalid(st.Scope.Invalid, curName) != nil {
				return
			}
		}
		if srv := findMcpServer(st.Scope.Servers, curName); srv != nil {
			mui.SelectedKind.Set("own")
			loadMcpDraft(mui, *srv)
			return
		}
		if findMcpServer(st.Scope.Inherited, curName) != nil {
			mui.SelectedKind.Set("inherited")
			return
		}
		if findMcpInvalid(st.Scope.Invalid, curName) != nil {
			mui.SelectedKind.Set("invalid")
			return
		}
	}
	switch {
	case len(st.Scope.Servers) > 0:
		mui.SelectedName.Set(st.Scope.Servers[0].Name)
		mui.SelectedKind.Set("own")
		loadMcpDraft(mui, st.Scope.Servers[0])
	case len(st.Scope.Inherited) > 0:
		mui.SelectedName.Set(st.Scope.Inherited[0].Name)
		mui.SelectedKind.Set("inherited")
	case len(st.Scope.Invalid) > 0:
		mui.SelectedName.Set(st.Scope.Invalid[0].Name)
		mui.SelectedKind.Set("invalid")
	default:
		mui.SelectedName.Set("")
		mui.SelectedKind.Set("")
	}
}

func findMcpServer(list []gateway.McpServerItem, name string) *gateway.McpServerItem {
	for i := range list {
		if list[i].Name == name {
			return &list[i]
		}
	}
	return nil
}

func findMcpInvalid(list []gateway.McpInvalidEntry, name string) *gateway.McpInvalidEntry {
	for i := range list {
		if list[i].Name == name {
			return &list[i]
		}
	}
	return nil
}

func loadMcpDraft(mui *UIState, srv gateway.McpServerItem) {
	mui.DraftSourceName = srv.Name
	mui.DraftName.Set(srv.Name)
	tr := srv.Transport
	if tr != "stdio" {
		tr = "http"
	}
	mui.DraftTransport.Set(tr)
	mui.DraftURL.Set(stringField(srv.Config, "url"))
	mui.DraftCommand.Set(stringField(srv.Config, "command"))
	mui.DraftArgs.Set(joinStringSlice(srv.Config["args"]))
	mui.DraftEnv.Set(formatKVLines(srv.Config["env"], "="))
	mui.DraftHeaders.Set(formatKVLines(srv.Config["headers"], ": "))
	if raw, err := json.MarshalIndent(srv.Config, "", "  "); err == nil {
		mui.DraftJSON.Set(string(raw))
	} else {
		mui.DraftJSON.Set("{}")
	}
}

func clearMcpCreateDraft(mui *UIState) {
	mui.DraftSourceName = ""
	mui.DraftName.Set("")
	mui.DraftTransport.Set("http")
	mui.DraftURL.Set("")
	mui.DraftCommand.Set("")
	mui.DraftArgs.Set("")
	mui.DraftEnv.Set("")
	mui.DraftHeaders.Set("")
	mui.CreateJSON.Set(defaultNewMcpJSON)
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, _ := m[key].(string)
	return v
}

func joinStringSlice(raw any) string {
	arr, ok := raw.([]any)
	if !ok || len(arr) == 0 {
		return ""
	}
	out := make([]string, 0, len(arr))
	for _, it := range arr {
		if s, ok := it.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, "\n")
}

func formatKVLines(raw any, sep string) string {
	obj, ok := raw.(map[string]any)
	if !ok || len(obj) == 0 {
		return ""
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		if v, ok := obj[k].(string); ok {
			lines = append(lines, k+sep+v)
		}
	}
	return strings.Join(lines, "\n")
}

func parseKVLines(text, sep string) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, sep)
		if !ok && sep == ":" {
			k, v, ok = strings.Cut(line, "=")
		}
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		out[k] = strings.TrimSpace(v)
	}
	return out
}

func parseArgsText(text string) []string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil
	}
	if strings.Contains(trimmed, "\n") {
		var out []string
		for _, line := range strings.Split(trimmed, "\n") {
			if s := strings.TrimSpace(line); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return strings.Fields(trimmed)
}

func buildMcpFormConfig(mui *UIState, base map[string]any) map[string]any {
	cfg := make(map[string]any)
	if base != nil {
		maps.Copy(cfg, base)
	}
	delete(cfg, "url")
	delete(cfg, "headers")
	delete(cfg, "command")
	delete(cfg, "args")
	delete(cfg, "env")
	if mui.DraftTransport.Peek() == "stdio" {
		if cmd := strings.TrimSpace(mui.DraftCommand.Peek()); cmd != "" {
			cfg["command"] = cmd
		}
		if args := parseArgsText(mui.DraftArgs.Peek()); len(args) > 0 {
			cfg["args"] = args
		}
		if env := parseKVLines(mui.DraftEnv.Peek(), "="); len(env) > 0 {
			cfg["env"] = env
		}
	} else {
		if u := strings.TrimSpace(mui.DraftURL.Peek()); u != "" {
			cfg["url"] = u
		}
		if headers := parseKVLines(mui.DraftHeaders.Peek(), ":"); len(headers) > 0 {
			cfg["headers"] = headers
		}
	}
	return cfg
}

type parsedMcpEntry struct {
	Name   string
	Config map[string]any
}

func parseMcpJsonEntries(raw, fallbackName string) ([]parsedMcpEntry, error) {
	var obj map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &obj); err != nil {
		return nil, err
	}
	if serversRaw, ok := obj["mcpServers"].(map[string]any); ok {
		return mapToMcpEntries(serversRaw)
	}
	if _, hasURL := obj["url"]; hasURL {
		name := strings.TrimSpace(fallbackName)
		if name == "" {
			return nil, fmt.Errorf("missing server name")
		}
		return []parsedMcpEntry{{Name: name, Config: obj}}, nil
	}
	if _, hasCmd := obj["command"]; hasCmd {
		name := strings.TrimSpace(fallbackName)
		if name == "" {
			return nil, fmt.Errorf("missing server name")
		}
		return []parsedMcpEntry{{Name: name, Config: obj}}, nil
	}
	return mapToMcpEntries(obj)
}

func mapToMcpEntries(m map[string]any) ([]parsedMcpEntry, error) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]parsedMcpEntry, 0, len(keys))
	for _, k := range keys {
		cfg, ok := m[k].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("server %q must be an object", k)
		}
		out = append(out, parsedMcpEntry{Name: strings.TrimSpace(k), Config: cfg})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no servers found")
	}
	return out, nil
}

func toolExposureOf(srv gateway.McpServerItem, toolName string) string {
	if srv.Config == nil {
		return ""
	}
	te, ok := srv.Config["toolExposure"].(map[string]any)
	if !ok {
		return ""
	}
	v, _ := te[toolName].(string)
	return v
}
