package main

import (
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
	msg, ok := parseChildIPCLine(`__PIG_IPC__:{"type":"ready","port":41739,"launchToken":"tok","piVersion":"1.8.0"}`)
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
	if color, ok := parseThemeColor(" #121216 "); !ok || color != "#121216" {
		t.Fatalf("parseThemeColor failed: %q %v", color, ok)
	}
	if _, ok := parseThemeColor("javascript:alert(1)"); ok {
		t.Fatal("expected invalid color to be rejected")
	}
	dir := t.TempDir()
	if !validateDirectoryPath(dir) {
		t.Fatalf("expected temp dir %q to validate", dir)
	}
	file := filepath.Join(dir, "f.txt")
	_ = os.WriteFile(file, []byte("x"), 0o600)
	if validateDirectoryPath(file) {
		t.Fatal("expected file path to fail directory validation")
	}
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
