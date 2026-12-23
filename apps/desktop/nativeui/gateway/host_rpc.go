package gateway

import "encoding/json"

type HostError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type TerminalSummary struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Title     string `json:"title"`
	Cwd       string `json:"cwd"`
	Status    string `json:"status"`
	ExitCode  *int   `json:"exitCode,omitempty"`
	Command   string `json:"command,omitempty"`
	ByAgent   bool   `json:"byAgent,omitempty"`
	Ports     []int  `json:"ports,omitempty"`
}

type BrowserTabSummary struct {
	ID           string `json:"id"`
	SessionID    string `json:"sessionId"`
	URL          string `json:"url"`
	Title        string `json:"title"`
	Loading      bool   `json:"loading"`
	CanGoBack    bool   `json:"canGoBack"`
	CanGoForward bool   `json:"canGoForward"`
	ByAgent      bool   `json:"byAgent,omitempty"`
	HumanControl bool   `json:"humanControl"`
	Epoch        int64  `json:"epoch"`
	ErrorCount   int    `json:"errorCount"`
}

type BrowserConsoleEntry struct {
	Level     string `json:"level"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
	Source    string `json:"source,omitempty"`
}

type HostCall struct {
	Op            string   `json:"op"`
	SessionID     string   `json:"sessionId"`
	TerminalID    string   `json:"terminalId,omitempty"`
	TabID         string   `json:"tabId,omitempty"`
	Cwd           string   `json:"cwd,omitempty"`
	Title         string   `json:"title,omitempty"`
	Command       string   `json:"command,omitempty"`
	URL           string   `json:"url,omitempty"`
	Port          int      `json:"port,omitempty"`
	ReuseExisting *bool    `json:"reuseExisting,omitempty"`
	Reveal        *bool    `json:"reveal,omitempty"`
	Action        string   `json:"action,omitempty"`
	Ref           string   `json:"ref,omitempty"`
	Selector      string   `json:"selector,omitempty"`
	Text          string   `json:"text,omitempty"`
	Key           string   `json:"key,omitempty"`
	DeltaY        int      `json:"deltaY,omitempty"`
	Screenshot    bool     `json:"screenshot,omitempty"`
	Expression    string   `json:"expression,omitempty"`
	Clear         bool     `json:"clear,omitempty"`
	Data          string   `json:"data,omitempty"`
	Enter         bool     `json:"enter,omitempty"`
	Keys          []string `json:"keys,omitempty"`
	Wait          string   `json:"wait,omitempty"`
	Match         string   `json:"match,omitempty"`
	IgnoreCase    bool     `json:"ignoreCase,omitempty"`
	Scrollback    *int     `json:"scrollback,omitempty"`
	TimeoutMs     int      `json:"timeoutMs,omitempty"`
	GridStep      int      `json:"gridStep,omitempty"`
	Code          string   `json:"code,omitempty"`
}

type HostCallResult struct {
	Op               string                `json:"op"`
	Terminals        []TerminalSummary     `json:"terminals,omitzero"`
	Terminal         *TerminalSummary      `json:"terminal,omitempty"`
	Tabs             []BrowserTabSummary   `json:"tabs,omitempty"`
	Tab              *BrowserTabSummary    `json:"tab,omitempty"`
	Snapshot         string                `json:"snapshot,omitempty"`
	Errors           []BrowserConsoleEntry `json:"errors,omitempty"`
	Entries          []BrowserConsoleEntry `json:"entries,omitempty"`
	ScreenshotBase64 string                `json:"screenshotBase64,omitempty"`
	Value            string                `json:"value,omitempty"`
	Output           *string               `json:"output,omitempty"`
	Skipped          *int                  `json:"skipped,omitempty"`
	Waited           string                `json:"waited,omitempty"`
	Matched          bool                  `json:"matched,omitempty"`
	Closed           *bool                 `json:"closed,omitempty"`
	PNGBase64        string                `json:"pngBase64,omitempty"`
	Width            int                   `json:"width,omitempty"`
	Height           int                   `json:"height,omitempty"`
	GridStep         int                   `json:"gridStep,omitempty"`
	Bounds           *BoardBounds          `json:"bounds,omitempty"`
	Elements         json.RawMessage       `json:"elements,omitempty"`
	Files            json.RawMessage       `json:"files,omitempty"`
	SelectedIDs      []string              `json:"selectedIds,omitzero"`
}

type HostRequest struct {
	ID   string
	Call HostCall
}

type HostResponse struct {
	ID     string
	OK     bool
	Result *HostCallResult
	Error  *HostError
}

type HostEvent struct {
	Type         string `json:"type"`
	SessionID    string `json:"sessionId"`
	TerminalID   string `json:"terminalId,omitempty"`
	TabID        string `json:"tabId,omitempty"`
	Title        string `json:"title,omitempty"`
	ExitCode     *int   `json:"exitCode,omitempty"`
	ByAgent      bool   `json:"byAgent,omitempty"`
	Tail         string `json:"tail,omitempty"`
	Ports        []int  `json:"ports,omitempty"`
	HumanControl bool   `json:"humanControl,omitempty"`
	Epoch        int64  `json:"epoch,omitempty"`
}

func HostResultOK(id string, res HostCallResult) HostResponse {
	return HostResponse{ID: id, OK: true, Result: &res}
}

func HostResultErr(id, code, message string) HostResponse {
	return HostResponse{ID: id, OK: false, Error: &HostError{Code: code, Message: message}}
}
