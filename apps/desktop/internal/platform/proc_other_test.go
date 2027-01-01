//go:build !windows

package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func fakeShell(t *testing.T, body string) {
	t.Helper()
	shell := filepath.Join(t.TempDir(), "shell")
	if err := os.WriteFile(shell, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", shell)
}

func TestRefreshSystemPathReadsLoginShellWhenLaunchedFromDesktop(t *testing.T) {
	fakeShell(t, `echo welcome; PATH=/opt/node/bin:/usr/bin:/bin; export PATH; eval "$2"`)
	t.Setenv("TERM", "")
	t.Setenv("PATH", "/usr/bin:/bin:/usr/sbin")

	RefreshSystemPath()
	if got := os.Getenv("PATH"); got != "/opt/node/bin:/usr/bin:/bin:/usr/sbin" {
		t.Fatalf("PATH = %q", got)
	}
}

func TestRefreshSystemPathKeepsPathWhenShellFails(t *testing.T) {
	fakeShell(t, "exit 1")
	t.Setenv("TERM", "")
	t.Setenv("PATH", "/usr/bin:/bin")

	RefreshSystemPath()
	if got := os.Getenv("PATH"); got != "/usr/bin:/bin" {
		t.Fatalf("PATH = %q", got)
	}
}

func TestRefreshSystemPathTrustsTerminalEnvironment(t *testing.T) {
	fakeShell(t, `PATH=/opt/node/bin; export PATH; eval "$2"`)
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("PATH", "/usr/bin:/bin")

	RefreshSystemPath()
	if got := os.Getenv("PATH"); got != "/usr/bin:/bin" {
		t.Fatalf("PATH = %q", got)
	}
}
