//go:build windows

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

func ConfigureChildProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
}

func KillProcessTree(pid int) {
	if pid <= 0 {
		return
	}
	kill := exec.Command("taskkill", "/pid", strconv.Itoa(pid), "/T", "/F")
	ConfigureChildProcess(kill)
	_ = kill.Run()
}

func RefreshSystemPath() {
	var parts []string
	seen := map[string]bool{}
	addList := func(raw string) {
		for _, entry := range strings.Split(raw, ";") {
			trimmed := strings.TrimSpace(entry)
			if trimmed == "" {
				continue
			}
			key := strings.ToLower(trimmed)
			if seen[key] {
				continue
			}
			seen[key] = true
			parts = append(parts, trimmed)
		}
	}
	readRegPath := func(root registry.Key, subkey string) {
		k, err := registry.OpenKey(root, subkey, registry.QUERY_VALUE)
		if err != nil {
			return
		}
		defer k.Close()
		val, _, err := k.GetStringValue("Path")
		if err != nil {
			return
		}
		expanded, err := registry.ExpandString(val)
		if err == nil && expanded != "" {
			addList(expanded)
		} else {
			addList(val)
		}
	}
	readRegPath(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`)
	readRegPath(registry.CURRENT_USER, `Environment`)
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		userGitCmd := filepath.Join(local, "Programs", "Git", "cmd")
		if info, err := os.Stat(filepath.Join(userGitCmd, "git.exe")); err == nil && !info.IsDir() {
			addList(userGitCmd)
		}
	}
	addList(os.Getenv("PATH"))
	if len(parts) > 0 {
		_ = os.Setenv("PATH", strings.Join(parts, ";"))
	}
}
