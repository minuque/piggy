//go:build !windows

package platform

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	loginPathMark    = "__PIGGY_PATH__"
	loginPathTimeout = 5 * time.Second
)

func ConfigureChildProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}

func KillProcessTree(pid int) {
	if pid <= 0 {
		return
	}
	_ = syscall.Kill(-pid, syscall.SIGTERM)
}

func RefreshSystemPath() {
	if os.Getenv("TERM") != "" {
		return
	}
	if merged := mergePaths(loginShellPath(), os.Getenv("PATH")); merged != "" {
		_ = os.Setenv("PATH", merged)
	}
}

func loginShellPath() string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
		if runtime.GOOS == "darwin" {
			shell = "/bin/zsh"
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), loginPathTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, "-ilc", "echo "+loginPathMark+"; printenv PATH; echo "+loginPathMark)
	cmd.Env = append(os.Environ(), "DISABLE_AUTO_UPDATE=true")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	out, _ := cmd.Output()
	parts := strings.Split(string(out), loginPathMark)
	if len(parts) != 3 {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func mergePaths(lists ...string) string {
	var merged []string
	for _, list := range lists {
		for _, dir := range strings.Split(list, ":") {
			if dir != "" && !slices.Contains(merged, dir) {
				merged = append(merged, dir)
			}
		}
	}
	return strings.Join(merged, ":")
}
