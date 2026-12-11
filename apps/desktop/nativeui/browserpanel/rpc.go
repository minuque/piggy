package browserpanel

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const defaultBrowseTimeout = 12 * time.Second

func (s *State) findTab(sessionID, tabID string) *Tab {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tabs[sessionID] {
		if t.ID == tabID {
			return t
		}
	}
	for _, list := range s.tabs {
		for _, t := range list {
			if t.ID == tabID {
				return t
			}
		}
	}
	return nil
}

func (s *State) findReusableAgentTab(sessionID string) *Tab {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tabs[sessionID] {
		if t.ByAgent && !t.HumanControl {
			return t
		}
	}
	return nil
}

func checkAgentWrite(tab *Tab, id string) *gateway.HostResponse {
	if tab.HumanControl {
		r := gateway.HostResultErr(
			id,
			"human_control",
			"A human currently controls this browser tab. You can still read it with browser_snapshot or browser_console, and act again after control is released.",
		)
		return &r
	}
	return nil
}

func (s *State) HandleHostRequest(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	switch call.Op {
	case "browser.list":
		s.mu.Lock()
		list := s.tabs[call.SessionID]
		out := make([]gateway.BrowserTabSummary, 0, len(list))
		for _, t := range list {
			out = append(out, t.summaryLocked())
		}
		s.mu.Unlock()
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{
			Op:   call.Op,
			Tabs: out,
		})

	case "browser.open":
		return s.handleOpen(req)

	case "browser.navigate":
		return s.handleNavigate(req)

	case "browser.snapshot":
		return s.handleSnapshot(req)

	case "browser.act":
		return s.handleAct(req)

	case "browser.wait":
		return s.handleWait(req)

	case "browser.console":
		return s.handleConsole(req)

	case "browser.eval":
		return s.handleEval(req)

	case "browser.close":
		tab := s.findTab(call.SessionID, call.TabID)
		if tab == nil {
			closed := false
			return gateway.HostResultOK(req.ID, gateway.HostCallResult{Op: call.Op, Closed: &closed})
		}
		if denied := checkAgentWrite(tab, req.ID); denied != nil {
			return *denied
		}
		closed := s.CloseTab(tab.SessionID, tab.ID)
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{Op: call.Op, Closed: &closed})

	default:
		return gateway.HostResultErr(req.ID, "unsupported", "Unsupported browser operation: "+call.Op)
	}
}

func resolveTargetURL(urlStr string, port int) string {
	if port > 0 {
		return urlFromPort(port)
	}
	return normalizeURL(urlStr)
}

func (s *State) handleOpen(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	target := resolveTargetURL(call.URL, call.Port)
	reveal := false
	if call.Reveal != nil {
		reveal = *call.Reveal
	}
	reuse := true
	if call.ReuseExisting != nil {
		reuse = *call.ReuseExisting
	}
	var (
		tab    *Tab
		loadCh <-chan error
		err    error
	)
	if reuse {
		if existing := s.findReusableAgentTab(call.SessionID); existing != nil {
			tab = existing
			if target != BlankURL {
				loadCh = s.NavigateTab(tab, target)
			}
			if reveal {
				s.runUI(func() {
					s.Open.Set(true)
					if s.ActiveSession.Peek() == call.SessionID {
						s.SelectTab(call.SessionID, tab.ID)
					}
				})
			}
		}
	}
	if tab == nil {
		tab, loadCh, err = s.OpenTab(call.SessionID, target, true, reveal)
		if err != nil {
			return gateway.HostResultErr(req.ID, "internal_error", err.Error())
		}
	}
	if tab.View != nil && loadCh != nil {
		_ = settleLoad(tab.View.Page(), loadCh, defaultBrowseTimeout)
	}
	s.mu.Lock()
	sum := tab.summaryLocked()
	s.mu.Unlock()
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op:  call.Op,
		Tab: &sum,
	})
}

func (s *State) handleNavigate(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	tab := s.findTab(call.SessionID, call.TabID)
	if tab == nil {
		return gateway.HostResultErr(req.ID, "not_found", "Browser tab not found: "+call.TabID)
	}
	if denied := checkAgentWrite(tab, req.ID); denied != nil {
		return *denied
	}
	if err := s.resume(tab, defaultBrowseTimeout); err != nil {
		return gateway.HostResultErr(req.ID, "unavailable", err.Error())
	}
	page := tab.View.Page()
	var loadCh <-chan error
	switch call.Action {
	case "back":
		if !page.CanGoBack() {
			return gateway.HostResultErr(req.ID, "invalid_request", "No previous page in history")
		}
		s.mu.Lock()
		tab.Loading = true
		loadCh = tab.nextLoadLocked()
		s.mu.Unlock()
		page.GoBack()
	case "forward":
		if !page.CanGoForward() {
			return gateway.HostResultErr(req.ID, "invalid_request", "No forward page in history")
		}
		s.mu.Lock()
		tab.Loading = true
		loadCh = tab.nextLoadLocked()
		s.mu.Unlock()
		page.GoForward()
	case "reload":
		s.mu.Lock()
		tab.Loading = true
		loadCh = tab.nextLoadLocked()
		s.mu.Unlock()
		page.Reload()
	default:
		target := resolveTargetURL(call.URL, call.Port)
		if target == BlankURL {
			return gateway.HostResultErr(req.ID, "invalid_request", "Provide url, port, or action")
		}
		loadCh = s.NavigateTab(tab, target)
	}
	if err := settleLoad(page, loadCh, defaultBrowseTimeout); err != nil {
		return gateway.HostResultErr(req.ID, "internal_error", err.Error())
	}
	s.mu.Lock()
	sum := tab.summaryLocked()
	s.mu.Unlock()
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{Op: call.Op, Tab: &sum})
}

func (s *State) handleSnapshot(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	tab := s.findTab(call.SessionID, call.TabID)
	if tab == nil {
		return gateway.HostResultErr(req.ID, "not_found", "Browser tab not found: "+call.TabID)
	}
	if err := s.resume(tab, defaultBrowseTimeout); err != nil {
		return gateway.HostResultErr(req.ID, "unavailable", err.Error())
	}
	val, err := evalPage(tab.View.Page(), buildActionScript(pageActionParams{
		Op:       "snapshot",
		Selector: call.Selector,
		Timeout:  8000,
	}), defaultBrowseTimeout)
	if err != nil {
		return gateway.HostResultErr(req.ID, "internal_error", err.Error())
	}
	var parsed struct {
		Snapshot string                        `json:"snapshot"`
		Errors   []gateway.BrowserConsoleEntry `json:"errors"`
	}
	if raw, mErr := json.Marshal(val); mErr == nil {
		_ = json.Unmarshal(raw, &parsed)
	}
	s.mu.Lock()
	tab.ErrorCount = len(parsed.Errors)
	sum := tab.summaryLocked()
	s.mu.Unlock()
	s.bump()

	var shot string
	if call.Screenshot {
		if png, capErr := s.capturePNG(tab); capErr == nil && len(png) > 0 {
			shot = base64.StdEncoding.EncodeToString(png)
		}
	}
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op:               call.Op,
		Tab:              &sum,
		Snapshot:         parsed.Snapshot,
		Errors:           parsed.Errors,
		ScreenshotBase64: shot,
	})
}

func (s *State) handleAct(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	tab := s.findTab(call.SessionID, call.TabID)
	if tab == nil {
		return gateway.HostResultErr(req.ID, "not_found", "Browser tab not found: "+call.TabID)
	}
	if denied := checkAgentWrite(tab, req.ID); denied != nil {
		return *denied
	}
	if err := s.resume(tab, defaultBrowseTimeout); err != nil {
		return gateway.HostResultErr(req.ID, "unavailable", err.Error())
	}
	timeout := time.Duration(call.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	val, err := evalPage(tab.View.Page(), buildActionScript(pageActionParams{
		Op:       "act",
		Action:   call.Action,
		Ref:      call.Ref,
		Selector: call.Selector,
		Text:     call.Text,
		Key:      call.Key,
		Enter:    call.Enter,
		DeltaY:   call.DeltaY,
		Timeout:  int(timeout.Milliseconds()),
	}), timeout)
	if err != nil {
		return gateway.HostResultErr(req.ID, "internal_error", err.Error())
	}
	var parsed struct {
		Output string `json:"output"`
	}
	if raw, mErr := json.Marshal(val); mErr == nil {
		_ = json.Unmarshal(raw, &parsed)
	}
	s.mu.Lock()
	sum := tab.summaryLocked()
	s.mu.Unlock()
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op:     call.Op,
		Tab:    &sum,
		Output: parsed.Output,
	})
}

func (s *State) handleWait(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	tab := s.findTab(call.SessionID, call.TabID)
	if tab == nil {
		return gateway.HostResultErr(req.ID, "not_found", "Browser tab not found: "+call.TabID)
	}
	if err := s.resume(tab, defaultBrowseTimeout); err != nil {
		return gateway.HostResultErr(req.ID, "unavailable", err.Error())
	}
	timeout := time.Duration(call.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	if call.Text == "" && call.Selector == "" && call.Ref == "" {
		err := settleLoad(tab.View.Page(), nil, timeout)
		s.mu.Lock()
		sum := tab.summaryLocked()
		s.mu.Unlock()
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{
			Op:      call.Op,
			Tab:     &sum,
			Matched: err == nil,
		})
	}
	val, err := evalPage(tab.View.Page(), buildActionScript(pageActionParams{
		Op:       "wait",
		Text:     call.Text,
		Selector: call.Selector,
		Ref:      call.Ref,
		Timeout:  int(timeout.Milliseconds()),
	}), timeout)
	if err != nil {
		return gateway.HostResultErr(req.ID, "internal_error", err.Error())
	}
	var parsed struct {
		Matched bool `json:"matched"`
	}
	if raw, mErr := json.Marshal(val); mErr == nil {
		_ = json.Unmarshal(raw, &parsed)
	}
	s.mu.Lock()
	sum := tab.summaryLocked()
	s.mu.Unlock()
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op:      call.Op,
		Tab:     &sum,
		Matched: parsed.Matched,
	})
}

func (s *State) handleConsole(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	tab := s.findTab(call.SessionID, call.TabID)
	if tab == nil {
		return gateway.HostResultErr(req.ID, "not_found", "Browser tab not found: "+call.TabID)
	}
	if err := s.resume(tab, defaultBrowseTimeout); err != nil {
		return gateway.HostResultErr(req.ID, "unavailable", err.Error())
	}
	val, err := evalPage(tab.View.Page(), buildActionScript(pageActionParams{
		Op:    "console",
		Clear: call.Clear,
	}), defaultBrowseTimeout)
	if err != nil {
		return gateway.HostResultErr(req.ID, "internal_error", err.Error())
	}
	var parsed struct {
		Entries []gateway.BrowserConsoleEntry `json:"entries"`
	}
	if raw, mErr := json.Marshal(val); mErr == nil {
		_ = json.Unmarshal(raw, &parsed)
	}
	s.mu.Lock()
	if call.Clear {
		tab.ErrorCount = 0
	} else {
		tab.ErrorCount = len(parsed.Entries)
	}
	sum := tab.summaryLocked()
	s.mu.Unlock()
	s.bump()
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op:      call.Op,
		Tab:     &sum,
		Entries: parsed.Entries,
	})
}

func (s *State) handleEval(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	tab := s.findTab(call.SessionID, call.TabID)
	if tab == nil {
		return gateway.HostResultErr(req.ID, "not_found", "Browser tab not found: "+call.TabID)
	}
	if denied := checkAgentWrite(tab, req.ID); denied != nil {
		return *denied
	}
	if err := s.resume(tab, defaultBrowseTimeout); err != nil {
		return gateway.HostResultErr(req.ID, "unavailable", err.Error())
	}
	if strings.TrimSpace(call.Expression) == "" {
		return gateway.HostResultErr(req.ID, "invalid_request", "Empty expression")
	}
	timeout := time.Duration(call.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = defaultBrowseTimeout
	}
	val, err := evalPage(tab.View.Page(), call.Expression, timeout)
	if err != nil {
		return gateway.HostResultErr(req.ID, "internal_error", err.Error())
	}
	text := formatEvalValue(val)
	s.mu.Lock()
	sum := tab.summaryLocked()
	s.mu.Unlock()
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op:    call.Op,
		Tab:   &sum,
		Value: text,
	})
}

func formatEvalValue(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return fmt.Sprint(x)
		}
		return string(b)
	}
}

func evalPage(page *mygo.Page, script string, timeout time.Duration) (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout+3*time.Second)
	defer cancel()
	v, err := page.EvalContext(ctx, script)
	if err != nil {
		var jsErr *mygo.EvalError
		if errors.As(err, &jsErr) {
			return nil, errors.New(jsErr.Message)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errors.New("the page did not answer in time")
		}
		return nil, err
	}
	return v, nil
}

func (s *State) capturePNG(tab *Tab) ([]byte, error) {
	png, err := tab.View.CapturePage()
	if err == nil && len(png) > 0 {
		return png, nil
	}
	s.mu.Lock()
	tab.Staged = true
	s.mu.Unlock()
	s.bump()
	defer func() {
		s.mu.Lock()
		tab.Staged = false
		s.mu.Unlock()
		s.bump()
	}()
	for range 16 {
		time.Sleep(50 * time.Millisecond)
		if png, err = tab.View.CapturePage(); err != nil || len(png) > 0 {
			return png, err
		}
	}
	return png, err
}

func settleLoad(page *mygo.Page, done <-chan error, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	tick := time.NewTicker(80 * time.Millisecond)
	defer tick.Stop()
	start := time.Now()
	for {
		select {
		case err := <-done:
			return err
		case <-deadline.C:
			return errors.New("timed out waiting for page load")
		case <-tick.C:
			if page.IsLoading() {
				continue
			}
			if done == nil {
				return nil
			}
			if time.Since(start) > 600*time.Millisecond {
				select {
				case err := <-done:
					return err
				case <-time.After(120 * time.Millisecond):
					return nil
				}
			}
		}
	}
}
