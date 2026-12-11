package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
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
	msg, ok := parseChildIPCLine(`__PIGGY_IPC__:{"type":"ready","port":41739,"launchToken":"tok","piVersion":"1.8.0"}`)
	if !ok {
		t.Fatal("expected IPC line to parse")
	}
	if msg.Type != "ready" || msg.Port != 41739 || msg.LaunchToken != "tok" || msg.PiVersion != "1.8.0" {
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

func TestValidationHelpers(t *testing.T) {
	if !validateExternalURL("https://example.com") || validateExternalURL("file:///etc/passwd") {
		t.Fatal("unexpected external URL validation result")
	}
}

func TestNormalizeInstallTargets(t *testing.T) {
	report := PreflightReport{
		OK: false,
		Checks: []RuntimeCheckItem{
			{ID: "node", OK: false},
			{ID: "shell", OK: false},
		},
	}
	got := normalizeInstallTargets(nil, report)
	if len(got) != 3 || got[0] != "node" || got[1] != "pi" || got[2] != "shell" {
		t.Fatalf("unexpected target order: %v", got)
	}
	ordered := normalizeInstallTargets([]string{"shell", "pi", "node"}, report)
	if len(ordered) != 3 || ordered[0] != "node" || ordered[1] != "pi" || ordered[2] != "shell" {
		t.Fatalf("expected dependency order node->pi->shell, got %v", ordered)
	}
}

func TestInstallCommandsFor(t *testing.T) {
	cmds := installCommandsFor("windows", "cn")
	if cmds["node"] == "" || cmds["shell"] == "" {
		t.Fatalf("expected windows node and shell commands: %+v", cmds)
	}
	if cmds["pi"] != "npm install -g @earendil-works/pi-coding-agent --registry="+cnNpmRegistry {
		t.Fatalf("unexpected cn pi command: %q", cmds["pi"])
	}

	noWinget := installCommandsForEnv("windows", "cn", "amd64", false)
	if strings.Contains(noWinget["node"], "winget") || strings.Contains(noWinget["shell"], "winget") {
		t.Fatalf("expected winget-free fallback commands, got %+v", noWinget)
	}
	if !strings.Contains(noWinget["shell"], "registry.npmmirror.com") || !strings.Contains(noWinget["shell"], "/CURRENTUSER") {
		t.Fatalf("unexpected winget-free cn git command: %q", noWinget["shell"])
	}
}

func TestGitForWindowsDownloadURL(t *testing.T) {
	official64 := gitForWindowsDownloadURL("amd64", "official")
	if !strings.HasPrefix(official64, "https://github.com/git-for-windows/git/releases/download/") || !strings.HasSuffix(official64, "-64-bit.exe") {
		t.Fatalf("unexpected official x64 git url: %q", official64)
	}
	cnArm := gitForWindowsDownloadURL("arm64", "cn")
	if !strings.HasPrefix(cnArm, "https://registry.npmmirror.com/-/binary/git-for-windows/") || !strings.HasSuffix(cnArm, "-arm64.exe") {
		t.Fatalf("unexpected cn arm64 git url: %q", cnArm)
	}
}

func TestEmbeddedAppIconPNG(t *testing.T) {
	pngSig := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	if !bytes.HasPrefix(appIconPNG, pngSig) {
		t.Fatalf("expected embedded appIconPNG to be a valid PNG (%d bytes)", len(appIconPNG))
	}
	scaled := scaleIconPNG(appIconPNG, 48)
	cfg, err := png.DecodeConfig(bytes.NewReader(scaled))
	if err != nil {
		t.Fatalf("decode scaled PNG: %v", err)
	}
	if cfg.Width != 48 || cfg.Height != 48 {
		t.Fatalf("expected 48x48 scaled icon, got %dx%d", cfg.Width, cfg.Height)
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
	entries, _ := os.ReadDir(base)
	if len(entries) != 1 || entries[0].Name() != "0.3.1" {
		t.Fatalf("base entries = %v, want only 0.3.1", entries)
	}
}
