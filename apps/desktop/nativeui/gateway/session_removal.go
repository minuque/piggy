package gateway

type SessionRemoval struct {
	Files     int    `json:"files"`
	Folder    string `json:"folder"`
	Subagents int    `json:"subagents"`
	SideChats int    `json:"sideChats"`
}

type SessionFailure struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

type DeleteSessionsResponse struct {
	Deleted []string         `json:"deleted"`
	Failed  []SessionFailure `json:"failed"`
}
