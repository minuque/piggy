package runtime

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCompareNodeSemver(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{"v24.22.1", true},
		{"v22.22.2", true},
		{"v22.22.1", false},
		{"v20.19.0", false},
		{"invalid", false},
	}
	for _, tc := range cases {
		if got := compareNodeSemver(tc.raw, minNodeVersion); got != tc.want {
			t.Fatalf("compareNodeSemver(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestParseChildIPCLine(t *testing.T) {
	msg, ok := parseChildIPCLine(`__PIGGY_IPC__:{"type":"failed","message":"no pi"}`)
	if !ok {
		t.Fatal("expected IPC line to parse")
	}
	if msg.Type != "failed" || msg.Message != "no pi" {
		t.Fatalf("unexpected IPC message: %+v", msg)
	}
	if _, ok := parseChildIPCLine("normal log line"); ok {
		t.Fatal("expected non-IPC line to be ignored")
	}
}

func TestParsePreflightOutput(t *testing.T) {
	raw := []byte("some warning\n{\"ok\":true,\"nodeVersion\":\"v24.22.1\",\"checks\":[{\"id\":\"node\",\"ok\":true,\"summary\":\"ok\"}]}\n")
	report, err := parsePreflightOutput(raw)
	if err != nil {
		t.Fatalf("parsePreflightOutput error: %v", err)
	}
	if !report.OK || report.NodeVersion != "v24.22.1" || len(report.Checks) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestNormalizeInstallTargets(t *testing.T) {
	report := PreflightReport{
		OK: false,
		Checks: []RuntimeCheckItem{
			{ID: "node", OK: false},
		},
	}
	got := normalizeInstallTargets(nil, report)
	if len(got) != 2 || got[0] != "node" || got[1] != "pi" {
		t.Fatalf("unexpected target order: %v", got)
	}
	ordered := normalizeInstallTargets([]string{"pi", "node"}, report)
	if len(ordered) != 2 || ordered[0] != "node" || ordered[1] != "pi" {
		t.Fatalf("expected dependency order node->pi, got %v", ordered)
	}
}

func TestOutdatedPiRoutesToUpgrade(t *testing.T) {
	pi := &PiLocation{Version: "1.6.1", Source: "managed", PackageDir: "/pi"}
	report := PreflightReport{
		Pi: pi,
		Checks: []RuntimeCheckItem{
			{ID: "node", OK: true},
			{ID: "pi", OK: true},
			{ID: "pi-version", OK: false},
		},
	}
	if report.OutdatedPi() != pi {
		t.Fatal("expected outdated managed Pi to be detected")
	}
	if got := normalizeInstallTargets(nil, report); len(got) != 1 || got[0] != "pi" {
		t.Fatalf("expected pi target, got %v", got)
	}
	installer := NewRuntimeInstaller(nil)
	installer.report = report
	if cmd := installer.Snapshot().Commands["pi-version"]; cmd != "pi update self" {
		t.Fatalf("expected managed update command, got %q", cmd)
	}
	report.Checks[2].OK = true
	if report.OutdatedPi() != nil {
		t.Fatal("expected no upgrade when version check passes")
	}
	if (PreflightReport{Checks: []RuntimeCheckItem{{ID: "pi", OK: false}}}).OutdatedPi() != nil {
		t.Fatal("expected missing Pi to install rather than upgrade")
	}
}

func TestInstallCommandsFor(t *testing.T) {
	cmds := installCommandsFor("windows", "cn", "amd64", true)
	if cmds["node"] == "" || cmds["shell"] != "" {
		t.Fatalf("expected windows node command and no shell command: %+v", cmds)
	}
	if !strings.Contains(cmds["pi"], piInstallScriptWindows) || !strings.Contains(cmds["pi"], "npm_config_registry") {
		t.Fatalf("unexpected cn pi command: %q", cmds["pi"])
	}
	if unix := installCommandsFor("linux", "official", "amd64", true)["pi"]; unix != "curl -fsSL "+piInstallScriptUnix+" | sh" {
		t.Fatalf("unexpected linux pi command: %q", unix)
	}

	noWinget := installCommandsFor("windows", "cn", "amd64", false)
	if strings.Contains(noWinget["node"], "winget") {
		t.Fatalf("expected winget-free fallback commands, got %+v", noWinget)
	}
}

func TestPackagedGatewayEntry(t *testing.T) {
	for name, layout := range map[string]struct{ exeDir, resources string }{
		"可执行文件旁边":  {".", "."},
		"macOS 应用包": {"Contents/MacOS", "Contents/Resources"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			exeDir := filepath.Join(root, layout.exeDir)
			if _, ok := packagedGatewayEntry(exeDir); ok {
				t.Fatal("没有 runtime 时不该找到网关入口")
			}
			want := filepath.Join(root, layout.resources, "runtime", gatewayEntryPath)
			if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(want, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			if got, ok := packagedGatewayEntry(exeDir); !ok || got != want {
				t.Fatalf("entry = %q, want %q", got, want)
			}
		})
	}
}

func TestStageRuntimeInto(t *testing.T) {
	src := t.TempDir()
	base := filepath.Join(t.TempDir(), "runtime")
	entry := filepath.Join(src, gatewayEntryPath)
	if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(base, "0.3.0"), 0o755); err != nil {
		t.Fatal(err)
	}

	dst, err := stageRuntimeInto(src, base, "0.3.1")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dst, gatewayEntryPath)); string(got) != "v1" {
		t.Fatalf("staged entry = %q", got)
	}
	if err := os.WriteFile(entry, []byte("v2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := stageRuntimeInto(src, base, "0.3.1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dst, gatewayEntryPath)); string(got) != "v1" {
		t.Fatalf("restaged entry = %q, want the first copy kept", got)
	}
	running := filepath.Join(base, "0.3.0", gatewayEntryPath)
	if err := os.MkdirAll(filepath.Dir(running), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(running, []byte("v0"), 0o644); err != nil {
		t.Fatal(err)
	}
	paths := RuntimePaths{StagedDir: dst}
	paths.RemoveUnused(running)
	if got := dirNames(t, base); !slices.Equal(got, []string{"0.3.0", "0.3.1"}) {
		t.Fatalf("base entries = %v, want the running version kept", got)
	}
	paths.RemoveUnused(filepath.Join(dst, gatewayEntryPath))
	if got := dirNames(t, base); !slices.Equal(got, []string{"0.3.1"}) {
		t.Fatalf("base entries = %v, want only 0.3.1", got)
	}
}

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}
