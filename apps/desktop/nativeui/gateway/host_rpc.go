package gateway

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

type HostCall struct {
	Op         string `json:"op"`
	SessionID  string `json:"sessionId"`
	TerminalID string `json:"terminalId,omitempty"`
	Cwd        string `json:"cwd,omitempty"`
	Title      string `json:"title,omitempty"`
	Command    string `json:"command,omitempty"`
	Reveal     *bool  `json:"reveal,omitempty"`
	Data       string `json:"data,omitempty"`
	Enter      bool   `json:"enter,omitempty"`
	Lines      int    `json:"lines,omitempty"`
	Pattern    string `json:"pattern,omitempty"`
	ForExit    bool   `json:"forExit,omitempty"`
	TimeoutMs  int    `json:"timeoutMs,omitempty"`
}

type HostCallResult struct {
	Op        string            `json:"op"`
	Terminals []TerminalSummary `json:"terminals,omitempty"`
	Terminal  *TerminalSummary  `json:"terminal,omitempty"`
	Output    string            `json:"output,omitempty"`
	Matched   bool              `json:"matched,omitempty"`
	Exited    bool              `json:"exited,omitempty"`
	Closed    *bool             `json:"closed,omitempty"`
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
	Type       string `json:"type"`
	SessionID  string `json:"sessionId"`
	TerminalID string `json:"terminalId"`
	Title      string `json:"title,omitempty"`
	ExitCode   *int   `json:"exitCode,omitempty"`
	ByAgent    bool   `json:"byAgent,omitempty"`
	Tail       string `json:"tail,omitempty"`
	Ports      []int  `json:"ports,omitempty"`
}

func HostResultOK(id string, res HostCallResult) HostResponse {
	return HostResponse{ID: id, OK: true, Result: &res}
}

func HostResultErr(id, code, message string) HostResponse {
	return HostResponse{ID: id, OK: false, Error: &HostError{Code: code, Message: message}}
}
