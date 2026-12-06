package main

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/egoist/mygo"
)

var hexColorPattern = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

var (
	eventWindowMaximized      = mygo.NewEvent[bool]("pig:window:maximized")
	eventWindowCloseRequested = mygo.NewEvent[struct{}]("pig:window:close-requested")
)

func parseThemeColor(value string) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if !hexColorPattern.MatchString(trimmed) {
		return "", false
	}
	return trimmed, true
}

func validateDirectoryPath(target string) bool {
	if !filepath.IsAbs(target) {
		return false
	}
	info, err := os.Stat(target)
	return err == nil && info.IsDir()
}

func validateExternalURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

type DesktopService struct {
	mu           sync.Mutex
	win          func() *mygo.Window
	updater      *UpdaterController
	closeGuarded bool
	closeAllowed bool
	preflight    PreflightReport
	onRetry      func() PreflightReport
}

func (s *DesktopService) SetThemeColor(color string) {
	parsed, ok := parseThemeColor(color)
	if !ok {
		return
	}
	if w := s.win(); w != nil && !w.IsDestroyed() {
		_ = w.SetBackgroundColor(parsed)
	}
}

func (s *DesktopService) OpenPath(target string) bool {
	if !validateDirectoryPath(target) {
		return false
	}
	return mygo.Shell.OpenPath(target) == nil
}

func (s *DesktopService) OpenExternal(raw string) bool {
	if !validateExternalURL(raw) {
		return false
	}
	return mygo.Shell.OpenExternal(raw) == nil
}

func (s *DesktopService) WindowMinimize() {
	if w := s.win(); w != nil && !w.IsDestroyed() {
		w.Minimize()
	}
}

func (s *DesktopService) WindowToggleMaximize() {
	if w := s.win(); w != nil && !w.IsDestroyed() {
		w.ToggleMaximize()
	}
}

func (s *DesktopService) WindowClose() {
	if w := s.win(); w != nil && !w.IsDestroyed() {
		w.Close()
	}
}

func (s *DesktopService) WindowForceClose() {
	s.mu.Lock()
	s.closeAllowed = true
	s.mu.Unlock()
	if w := s.win(); w != nil && !w.IsDestroyed() {
		w.Close()
	}
}

func (s *DesktopService) WindowSetCloseGuard(guarded bool) {
	s.mu.Lock()
	s.closeGuarded = guarded
	s.mu.Unlock()
}

func (s *DesktopService) WindowIsMaximized() bool {
	if w := s.win(); w != nil && !w.IsDestroyed() {
		return w.IsMaximized()
	}
	return false
}

func (s *DesktopService) ShouldBlockClose() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closeGuarded && !s.closeAllowed
}

func (s *DesktopService) UpdateGetState() UpdateState {
	return s.updater.State()
}

func (s *DesktopService) UpdateCheck(ctx context.Context) {
	s.updater.Check(ctx)
}

func (s *DesktopService) UpdateDownload(ctx context.Context) {
	s.updater.Download(ctx)
}

func (s *DesktopService) UpdateInstall() {
	s.updater.Install()
}

func (s *DesktopService) UpdateSetAuto(auto bool) {
	s.updater.SetAuto(auto)
}

func (s *DesktopService) PreflightState() PreflightReport {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.preflight
}

func (s *DesktopService) SetPreflightState(report PreflightReport) {
	s.mu.Lock()
	s.preflight = report
	s.mu.Unlock()
}

func (s *DesktopService) RetryPreflight() PreflightReport {
	if s.onRetry == nil {
		return s.PreflightState()
	}
	report := s.onRetry()
	s.SetPreflightState(report)
	return report
}
