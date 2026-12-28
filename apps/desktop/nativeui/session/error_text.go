package session

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

var (
	httpErrorPrefix = regexp.MustCompile(`(?s)^gateway http \d+ on \S+: (.*)$`)
	errorCodePrefix = regexp.MustCompile(`^(?:(?:Terminal|Browser|Board) )?(?:[a-z]+(?:_[a-z]+)+|busy|unavailable|unsupported|timeout|cancelled|forbidden|unauthorized): `)
	mergeConflicts  = regexp.MustCompile(`Merge conflicts in (.+?); the merge was aborted`)
)

var errorReasons = []struct {
	match  *regexp.Regexp
	reason func() string
}{
	{regexp.MustCompile(`could not be aborted in`), locales.ReasonMergeStuck},
	{regexp.MustCompile(`^Could not merge\b`), locales.ReasonMergeFailed},
	{regexp.MustCompile(`^Could not create a worktree`), locales.ReasonWorktreeFailed},
	{regexp.MustCompile(`has uncommitted changes; commit or clear them`), locales.ReasonMainDirty},
	{regexp.MustCompile(`The worktree has uncommitted changes`), locales.ReasonWorktreeDirty},
	{regexp.MustCompile(`The worktree has commits on no branch`), locales.ReasonWorktreeUnmerged},
	{regexp.MustCompile(`The worktree has no commits to merge`), locales.ReasonNothingToMerge},
	{regexp.MustCompile(`is on a detached HEAD`), locales.ReasonDetached},
	{regexp.MustCompile(`A merge is already under way`), locales.ReasonMerging},
	{regexp.MustCompile(`^(?:Task \S+|The session) is still running|^Session is busy`), locales.ReasonStillRunning},
	{regexp.MustCompile(`^Session \S+ is still open in`), locales.ReasonFolderOpen},
	{regexp.MustCompile(`^Files in .+ are in use by another program`), locales.ReasonFilesInUse},
	{regexp.MustCompile(`^Another session is writing in`), locales.ReasonFolderBusy},
	{regexp.MustCompile(`^Not a Git repository|^Git state is unreadable`), locales.ReasonNotGit},
	{regexp.MustCompile(`^The repository has no commits yet`), locales.ReasonNoCommits},
	{regexp.MustCompile(`^Not a directory`), locales.ReasonNoFolder},
	{regexp.MustCompile(`^No such task`), locales.ReasonTaskGone},
	{regexp.MustCompile(`^No such session|^Session \S+ (?:was )?not found|^Session was not found`), locales.ReasonSessionGone},
	{regexp.MustCompile(`^The session already works in a worktree`), locales.ReasonInWorktree},
	{regexp.MustCompile(`has no worktree to merge|there is nothing to clean up|^Not a managed worktree`), locales.ReasonNoWorktree},
	{regexp.MustCompile(`^The board is empty`), locales.ReasonBoardEmpty},
	{regexp.MustCompile(`no element ".*" on the board`), locales.ReasonBoardNoElement},
	{regexp.MustCompile(`^The board changed since it was read`), locales.ReasonBoardChanged},
	{regexp.MustCompile(`the board page did not start|the board window is not attached`), locales.ReasonBoardStart},
	{regexp.MustCompile(`^Mermaid could not be converted`), locales.ReasonMermaid},
	{regexp.MustCompile(`has no credentials for`), locales.ReasonNoCredentials},
	{regexp.MustCompile(`^No (?:image|classifier) model|^Model \S+ is unavailable`), locales.ReasonNoModel},
	{regexp.MustCompile(`does not accept (?:reference )?images`), locales.ReasonNoReferenceImages},
	{regexp.MustCompile(`^Image file not found|^Cannot read image|^Not a supported image|^Image is larger than|^Image path must be`), locales.ReasonImageFile},
	{regexp.MustCompile(`gateway (?:websocket )?(?:is )?not connected|gateway connection closed`), locales.ReasonOffline},
	{regexp.MustCompile(`context deadline exceeded|timed out`), locales.ReasonTimeout},
}

var badArguments = regexp.MustCompile(`^(?:elements|patches|ids|files|children|code|title|prompt|cwd|branch|setup|access|taskIds|state|questions|Images|Unknown thinkingLevel|Invalid branch|Duplicate (?:element )?id|Pass ids|There are no elements|A board holds|Validation failed)\b`)

func rawReason(raw string) string {
	raw = strings.TrimSpace(raw)
	if m := httpErrorPrefix.FindStringSubmatch(raw); m != nil {
		raw = m[1]
		var body struct {
			Message string `json:"message"`
		}
		if json.Unmarshal([]byte(raw), &body) == nil && body.Message != "" {
			raw = body.Message
		}
	}
	return strings.TrimSpace(errorCodePrefix.ReplaceAllString(raw, ""))
}

func ErrorText(raw string) string {
	text := rawReason(raw)
	if m := mergeConflicts.FindStringSubmatch(text); m != nil {
		return locales.ReasonConflicts(m[1])
	}
	for _, r := range errorReasons {
		if r.match.MatchString(text) {
			return r.reason()
		}
	}
	if badArguments.MatchString(text) {
		return locales.ReasonBadArguments()
	}
	return FirstLine(text)
}

func describeToolError(entry *ToolCallEntry) *ToolCallEntry {
	if !entry.IsError || entry.Running || strings.TrimSpace(entry.Output) == "" {
		return entry
	}
	_, dispatch := dispatchVerbs[entry.ToolName]
	_, board := boardVerbs[entry.ToolName]
	_, model := modelToolVerbs[entry.ToolName]
	_, genui := genuiVerbs[entry.ToolName]
	if !dispatch && !board && !model && !genui {
		return entry
	}
	reason := ErrorText(entry.Output)
	switch {
	case reason == "" || strings.Contains(entry.Target, reason):
	case entry.Target == "":
		entry.Target = reason
	default:
		entry.Target += " · " + reason
	}
	return entry
}
