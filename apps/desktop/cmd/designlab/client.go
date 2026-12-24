package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type labSession struct {
	meta       gateway.SessionMetadata
	startedAt  int64
	history    []gateway.TranscriptItem
	live       []gateway.TranscriptItem
	phase      string
	activity   *gateway.SessionActivity
	tasks      []gateway.TaskInfo
	model      gateway.ModelRef
	thinking   string
	historyErr string
	onAttach   func(c *labClient, id string)
	revision   int
	abort      chan struct{}
	queue      []gateway.QueuedMessage
	usage      *gateway.ContextUsageEstimate
	extUI      *gateway.ExtensionUISnapshot
	readonly   bool
}

type labWorld struct {
	sessions   []*labSession
	prefs      gateway.UserPreferences
	connectErr string
	settings   map[string]any
	blank      bool
	failReads  bool
	archives   map[string]int64
	dispatches []gateway.DispatchRecord
	daily      *labDaily
	boards     map[string]*labBoard
}

var (
	errLabGit      = errors.New("git diff: exit status 128: fatal: unable to read index file")
	errLabReadDir  = errors.New("readdir: context deadline exceeded")
	errLabDenied   = errors.New("open: Access is denied.")
	errLabSettings = errors.New("context deadline exceeded")
)

type labClient struct {
	mu       sync.Mutex
	world    labWorld
	byID     map[string]*labSession
	handlers []func(gateway.ServerEvent)
	seq      int
	staged   map[string][]gateway.QueuedAttachment

	loginProvider string
	loginKind     string

	usageSettings *gateway.UsageSettingsView
	usageQuotas   *gateway.UsageQuotasResponse
	usageRev      int
}

func (c *labClient) Address() string { return "127.0.0.1:41739" }

func newLabClient(w labWorld) *labClient {
	c := &labClient{world: w, byID: map[string]*labSession{}}
	for _, s := range w.sessions {
		if s.phase == "" {
			s.phase = "idle"
		}
		if s.model.ID == "" {
			s.model = labModels[0].ref()
		}
		if s.thinking == "" {
			s.thinking = "medium"
		}
		c.byID[s.meta.ID] = s
	}
	return c
}

func (c *labClient) nextID(prefix string) string {
	c.seq++
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), c.seq)
}

func (c *labClient) emit(ev gateway.ServerEvent) {
	c.mu.Lock()
	hs := slices.Clone(c.handlers)
	c.mu.Unlock()
	for _, h := range hs {
		h(ev)
	}
}

func (c *labClient) snapshotLocked(s *labSession) gateway.SessionSnapshot {
	s.revision++
	return gateway.SessionSnapshot{
		ID:            s.meta.ID,
		Name:          s.meta.SessionName,
		Cwd:           s.meta.Cwd,
		CreatedAt:     s.meta.CreatedAt,
		UpdatedAt:     s.meta.UpdatedAt,
		Phase:         s.phase,
		Activity:      s.activity,
		Model:         s.model,
		ThinkingLevel: s.thinking,
		Attached:      true,
		Revision:      s.revision,
		Transcript:    slices.Clone(s.live),
		Queue:         slices.Clone(s.queue),
		Tasks:         slices.Clone(s.tasks),
		ExtensionUI:   s.extUI,
		Readonly:      s.readonly,
	}
}

func (s *labSession) syncRunning() int64 {
	busy := s.phase != "idle" || slices.ContainsFunc(s.tasks, func(t gateway.TaskInfo) bool {
		return t.Status == "running" || t.Status == "queued"
	})
	if !busy {
		s.startedAt = 0
	} else if s.startedAt == 0 {
		s.startedAt = time.Now().UnixMilli()
	}
	return s.startedAt
}

func (c *labClient) runningLocked() map[string]int64 {
	running := map[string]int64{}
	for _, s := range c.world.sessions {
		if since := s.syncRunning(); since > 0 {
			running[s.meta.ID] = since
		}
	}
	return running
}

func (c *labClient) emitSnapshot(id string) {
	c.mu.Lock()
	s, ok := c.byID[id]
	if !ok {
		c.mu.Unlock()
		return
	}
	raw, _ := json.Marshal(c.snapshotLocked(s))
	since := s.syncRunning()
	c.mu.Unlock()
	events := []gateway.ServerEvent{
		{Type: "session_running_changed", SessionID: id, RunningSince: since},
		{Type: "session_snapshot", SessionID: id, Snapshot: raw},
	}
	if since == 0 {
		slices.Reverse(events)
	}
	for _, ev := range events {
		c.emit(ev)
	}
}

func (c *labClient) emitProgress(id string, p gateway.TranscriptProgress) {
	c.emit(gateway.ServerEvent{Type: "session_progress", SessionID: id, Progress: &p})
}

func (c *labClient) session(id string) (*labSession, error) {
	s, ok := c.byID[id]
	if !ok {
		return nil, fmt.Errorf("session %s not found", id)
	}
	return s, nil
}

func (c *labClient) Connect(context.Context) (*gateway.ServerSnapshot, error) {
	if c.world.connectErr != "" {
		return nil, errors.New(c.world.connectErr)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	metas := make([]gateway.SessionMetadata, 0, len(c.world.sessions))
	for _, s := range c.world.sessions {
		metas = append(metas, s.meta)
	}
	models := make([]gateway.ModelMetadata, 0, len(labModels))
	for _, m := range labModels {
		models = append(models, m.ModelMetadata)
	}
	def := labModels[0].ref()
	return &gateway.ServerSnapshot{
		ServerID:        "design-lab",
		ProtocolVersion: gateway.ProtocolVersion,
		Revision:        1,
		Sessions:        metas,
		RunningSessions: c.runningLocked(),
		Dispatches:      slices.Clone(c.world.dispatches),
		Models:          models,
		DefaultModel:    &gateway.DefaultModelView{Provider: def.Provider, ID: def.ID},
		WorkspaceGit: map[string]gateway.WorkspaceGit{
			labCwdMain:  {Branch: "main"},
			labCwdOther: {Branch: "feat/design-lab", Worktree: true},
		},
	}, nil
}

func (c *labClient) Close() error { return nil }

func (c *labClient) SessionCards(context.Context) ([]gateway.SessionCard, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cards := make([]gateway.SessionCard, 0, len(c.world.sessions))
	for _, s := range c.world.sessions {
		model := s.model
		first := ""
		for _, it := range s.history {
			if it.Role == "user" && len(it.Content) > 0 {
				first = it.Content[0].Text
				break
			}
		}
		cards = append(cards, gateway.SessionCard{ID: s.meta.ID, MessageCount: len(s.history) + len(s.live), Model: &model, FirstMessage: first})
	}
	return cards, nil
}

func (c *labClient) SessionArchives(context.Context) (map[string]int64, error) {
	return c.PatchSessionArchives(context.Background(), nil, nil)
}

func (c *labClient) PatchSessionArchives(_ context.Context, archive, unarchive []string) (map[string]int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	next := map[string]int64{}
	maps.Copy(next, c.world.archives)
	for _, id := range archive {
		next[id] = time.Now().UnixMilli()
	}
	for _, id := range unarchive {
		delete(next, id)
	}
	c.world.archives = next
	return maps.Clone(next), nil
}

func (c *labClient) RenameSession(_ context.Context, id, name string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(id)
	if err != nil {
		return err
	}
	s.meta.SessionName = name
	return nil
}

func (c *labClient) DeleteSession(_ context.Context, id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.byID, id)
	c.world.sessions = slices.DeleteFunc(c.world.sessions, func(s *labSession) bool { return s.meta.ID == id })
	return nil
}

func (c *labClient) TranscriptPage(_ context.Context, sessionID, _, _ string) (*gateway.TranscriptPageResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	if s.historyErr != "" {
		return nil, errors.New(s.historyErr)
	}
	return historyPage(s), nil
}

func historyPage(s *labSession) *gateway.TranscriptPageResponse {
	start := turnWindowStart(s.history, len(s.history), 10)
	return &gateway.TranscriptPageResponse{
		Items:   slices.Clone(s.history[start:]),
		Start:   start,
		HasMore: start > 0,
		Version: fmt.Sprintf("v%d", len(s.history)),
	}
}

func turnWindowStart(items []gateway.TranscriptItem, end, turns int) int {
	for i := end - 1; i > 0; i-- {
		if items[i].Role != "user" {
			continue
		}
		if turns--; turns == 0 {
			return i
		}
	}
	return 0
}

func (c *labClient) TranscriptBefore(_ context.Context, sessionID, before string) (*gateway.TranscriptPageResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	end, _, _ := strings.Cut(before, ":")
	n, err := strconv.Atoi(end)
	if err != nil || n < 0 || n > len(s.history) {
		return historyPage(s), nil
	}
	start := turnWindowStart(s.history, n, 20)
	return &gateway.TranscriptPageResponse{Prepend: slices.Clone(s.history[start:n]), Start: start, HasMore: start > 0}, nil
}

func (c *labClient) SyncHistory(_ context.Context, sessionID, _ string) error {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return err
	}
	page := historyPage(s)
	c.mu.Unlock()
	c.emit(gateway.ServerEvent{Type: "session_history", SessionID: sessionID, Page: page})
	return nil
}

func (c *labClient) TranscriptItem(_ context.Context, sessionID, itemID string) (*gateway.TranscriptItem, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	for _, it := range append(slices.Clone(s.history), s.live...) {
		if it.ID == itemID {
			it.Truncated = false
			return &it, nil
		}
	}
	return nil, fmt.Errorf("item %s not found", itemID)
}

func (c *labClient) FetchBytes(context.Context, string) ([]byte, string, error) {
	return nil, "", errors.ErrUnsupported
}

func (c *labClient) Preferences(context.Context) (*gateway.UserPreferences, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.world.prefs
	return &p, true, nil
}

func (c *labClient) PatchPreferences(_ context.Context, patch map[string]any) (*gateway.UserPreferences, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := mergeJSON(&c.world.prefs, patch); err != nil {
		return nil, err
	}
	p := c.world.prefs
	return &p, nil
}

func (c *labClient) ContextUsage(_ context.Context, id string) (*gateway.ContextUsageEstimate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if sess := c.byID[id]; sess != nil && sess.usage != nil {
		u := *sess.usage
		return &u, nil
	}
	return labUsage(58200, 200000, 16384, true, nil, gateway.ContextUsageSegments{
		SystemPrompt: 6200, Memory: 1800, Skills: 2400, Tools: 9100, McpTools: 3200,
		ToolResults: 14500, Conversation: 21000,
	}), nil
}

func (c *labClient) ContextPreview(_ context.Context, _ string) (*gateway.ContextUsagePreview, error) {
	if c.world.failReads {
		return nil, errLabSettings
	}
	return labContextPreview(), nil
}

func (c *labClient) SearchFiles(_ context.Context, _, query string) ([]gateway.FileSearchEntry, error) {
	var out []gateway.FileSearchEntry
	for _, e := range labFiles {
		if query == "" || strings.Contains(strings.ToLower(e.Path), strings.ToLower(query)) {
			out = append(out, e)
		}
	}
	return out, nil
}

func (c *labClient) WorkspaceCommands(context.Context, string, string) (*gateway.WorkspaceCommandsResponse, error) {
	return &labCommands, nil
}

func (c *labClient) StageAttachment(_ context.Context, batch, name, mimeType string, data []byte) (string, error) {
	time.Sleep(labStageDelay)
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.nextID("att-" + name)
	if c.staged == nil {
		c.staged = make(map[string][]gateway.QueuedAttachment)
	}
	c.staged[batch] = append(c.staged[batch], gateway.QueuedAttachment{ID: id, Name: name, MimeType: mimeType, Size: len(data)})
	return id, nil
}

func (c *labClient) DiscardAttachments(context.Context, string, ...string) error { return nil }

func (c *labClient) GitDiff(ctx context.Context, cwd string) (*gateway.GitDiff, error) {
	return c.GitDiffWithOptions(ctx, cwd, "", "", false)
}

func (c *labClient) GitDiffWithOptions(_ context.Context, _, base, commit string, _ bool) (*gateway.GitDiff, error) {
	switch {
	case c.world.failReads:
		return nil, errLabGit
	case c.world.blank:
		return nil, nil
	}
	ref := "origin/main"
	if commit != "" {
		ref = commit
	} else if base != "" {
		ref = base
	}
	a, d := 42, 7
	return &gateway.GitDiff{
		Branch: "main", Base: &ref, Ahead: 2, Behind: 1,
		Files: []gateway.GitDiffFile{
			{Path: "apps/desktop/nativeui/app.go", Added: &a, Deleted: &d},
			{Path: "docs/DESIGN.md", Untracked: true},
		},
	}, nil
}

func (c *labClient) GitCommits(context.Context, string, int) (*gateway.GitCommitsResponse, error) {
	if c.world.blank || c.world.failReads {
		return &gateway.GitCommitsResponse{}, nil
	}
	now := time.Now().UnixMilli()
	return &gateway.GitCommitsResponse{
		Total: 2,
		Refs:  []string{"origin/main", "HEAD", "main"},
		Commits: []gateway.GitCommit{
			{Hash: "7c8eea95", ShortHash: "7c8eea9", Subject: "feat(desktop): workspace drawer", Body: "左栏改为文件树与提交抽屉并排，提交行悬停显示完整说明。\n\nCo-Authored-By: piggy <piggy@example.com>", Author: "piggy", TimestampMs: now - 4*60*1000},
			{Hash: "362c1344", ShortHash: "362c134", Subject: "docs: DESIGN polish", Author: "piggy", TimestampMs: now - 25*60*1000},
		},
	}, nil
}

func (c *labClient) GitFileDiff(context.Context, string, string, string, string) (*gateway.GitFileDiffResponse, error) {
	return &gateway.GitFileDiffResponse{
		OldContent: "package nativeui\n\nfunc viewMain() {}\n",
		NewContent: "package nativeui\n\nfunc viewMain() {\n\tviewWorkspace()\n}\n",
	}, nil
}

func (c *labClient) ListDirectory(_ context.Context, _, relPath string) ([]gateway.DirectoryEntry, error) {
	switch {
	case c.world.failReads:
		return nil, errLabReadDir
	case c.world.blank:
		return nil, nil
	}
	if relPath == "" || relPath == "." {
		return []gateway.DirectoryEntry{
			{Name: "apps", Kind: "directory"},
			{Name: "docs", Kind: "directory"},
			{Name: "node_modules", Kind: "directory", Ignored: true},
			{Name: "README.md", Kind: "file"},
		}, nil
	}
	return []gateway.DirectoryEntry{
		{Name: "DESIGN.md", Kind: "file"},
		{Name: "PRODUCT.md", Kind: "file"},
	}, nil
}

func (c *labClient) ReadFileText(_ context.Context, _, relPath string) (*gateway.FileTextResponse, error) {
	if c.world.failReads {
		return nil, errLabDenied
	}
	content := "# " + relPath + "\n\nPreview content from designlab.\n"
	return &gateway.FileTextResponse{Content: content, Size: int64(len(content))}, nil
}

func (c *labClient) SearchContent(_ context.Context, _, query string) (*gateway.ContentSearchResponse, error) {
	if strings.TrimSpace(query) == "" {
		return &gateway.ContentSearchResponse{}, nil
	}
	return &gateway.ContentSearchResponse{
		Matches: []gateway.ContentSearchMatch{
			{Path: "apps/desktop/nativeui/app.go", Line: 12, Text: "func viewMain() { // " + query + " }"},
		},
	}, nil
}

func (c *labClient) CreateSession(_ context.Context, cwd string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	if cwd == "" {
		cwd = labCwdMain
	}
	now := time.Now().UnixMilli()
	s := &labSession{
		meta:     gateway.SessionMetadata{ID: c.nextID("new"), CreatedAt: now, UpdatedAt: now, Cwd: cwd},
		phase:    "idle",
		model:    labModels[0].ref(),
		thinking: "medium",
	}
	c.world.sessions = append([]*labSession{s}, c.world.sessions...)
	c.byID[s.meta.ID] = s
	snap := c.snapshotLocked(s)
	metas := make([]gateway.SessionMetadata, 0, len(c.world.sessions))
	for _, x := range c.world.sessions {
		metas = append(metas, x.meta)
	}
	running := c.runningLocked()
	c.mu.Unlock()
	raw, _ := json.Marshal(gateway.ServerSnapshot{ServerID: "design-lab", ProtocolVersion: gateway.ProtocolVersion, Revision: int(now), Sessions: metas, RunningSessions: running})
	go c.emit(gateway.ServerEvent{Type: "server_snapshot", Snapshot: raw})
	return &snap, nil
}

func (c *labClient) AttachSession(_ context.Context, sessionID, _ string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err == nil && s.historyErr != "" {
		err = errors.New(s.historyErr)
	}
	if err != nil {
		c.mu.Unlock()
		return nil, err
	}
	page := historyPage(s)
	snap := c.snapshotLocked(s)
	hook := s.onAttach
	c.mu.Unlock()
	c.emit(gateway.ServerEvent{Type: "session_history", SessionID: sessionID, Page: page})
	if hook != nil {
		go func() {
			time.Sleep(300 * time.Millisecond)
			hook(c, sessionID)
		}()
	}
	return &snap, nil
}

func (c *labClient) DetachSession(context.Context, string) error { return nil }

func (c *labClient) Prompt(_ context.Context, sessionID, message, batch, _ string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	atts := c.takeStagedLocked(batch)
	c.mu.Unlock()
	return c.startTurn(sessionID, message, atts)
}

func (c *labClient) Steer(ctx context.Context, sessionID, message, batch, _ string) (*gateway.SessionSnapshot, error) {
	return c.enqueue(ctx, sessionID, "steer", message, batch)
}

func (c *labClient) FollowUp(ctx context.Context, sessionID, message, batch, _ string) (*gateway.SessionSnapshot, error) {
	return c.enqueue(ctx, sessionID, "follow_up", message, batch)
}

func (c *labClient) enqueue(ctx context.Context, sessionID, kind, message, batch string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return nil, err
	}
	if s.phase == "idle" {
		c.mu.Unlock()
		return c.Prompt(ctx, sessionID, message, batch, "")
	}
	s.queue = append(s.queue, gateway.QueuedMessage{ID: c.nextID("q"), Kind: kind, Text: message, Attachments: c.takeStagedLocked(batch)})
	s.queue = orderQueue(s.queue)
	snap := c.snapshotLocked(s)
	c.mu.Unlock()
	return &snap, nil
}

func orderQueue(queue []gateway.QueuedMessage) []gateway.QueuedMessage {
	slices.SortStableFunc(queue, func(a, b gateway.QueuedMessage) int {
		if a.Kind == b.Kind {
			return 0
		}
		if a.Kind == "steer" {
			return -1
		}
		return 1
	})
	return queue
}

func (c *labClient) editQueue(sessionID, queueID string, change func(s *labSession, i int)) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(s.queue, func(q gateway.QueuedMessage) bool { return q.ID == queueID })
	if i < 0 {
		return nil, fmt.Errorf("queued message %s was already delivered", queueID)
	}
	change(s, i)
	s.queue = orderQueue(s.queue)
	snap := c.snapshotLocked(s)
	return &snap, nil
}

func (c *labClient) MoveQueued(_ context.Context, sessionID, queueID string, index int) (*gateway.SessionSnapshot, error) {
	return c.editQueue(sessionID, queueID, func(s *labSession, i int) {
		q := s.queue[i]
		s.queue = slices.Delete(s.queue, i, i+1)
		steers := 0
		for _, item := range s.queue {
			if item.Kind == "steer" {
				steers++
			}
		}
		at := min(max(steers+index, steers), len(s.queue))
		s.queue = slices.Insert(s.queue, at, q)
	})
}

func (c *labClient) EditQueued(_ context.Context, sessionID, queueID, message string, keep []string, batch string) (*gateway.SessionSnapshot, error) {
	return c.editQueue(sessionID, queueID, func(s *labSession, i int) {
		kept := slices.DeleteFunc(slices.Clone(s.queue[i].Attachments), func(a gateway.QueuedAttachment) bool {
			return !slices.Contains(keep, a.ID)
		})
		if batch != "" {
			kept = append(kept, c.takeStagedLocked(batch)...)
		}
		s.queue[i].Text = message
		s.queue[i].Attachments = kept
	})
}

func (c *labClient) RemoveQueued(_ context.Context, sessionID, queueID string) (*gateway.SessionSnapshot, error) {
	return c.editQueue(sessionID, queueID, func(s *labSession, i int) {
		s.queue = slices.Delete(s.queue, i, i+1)
	})
}

func (c *labClient) SteerQueued(_ context.Context, sessionID, queueID string) (*gateway.SessionSnapshot, error) {
	return c.editQueue(sessionID, queueID, func(s *labSession, i int) {
		s.queue[i].Kind = "steer"
	})
}

func (c *labClient) InterruptQueued(_ context.Context, sessionID, queueID string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return nil, err
	}
	i := slices.IndexFunc(s.queue, func(q gateway.QueuedMessage) bool { return q.ID == queueID })
	if i < 0 {
		c.mu.Unlock()
		return nil, fmt.Errorf("queued message %s was already delivered", queueID)
	}
	if s.queue[i].Kind == "steer" {
		c.mu.Unlock()
		return nil, errors.New("cannot interrupt with a steer message")
	}
	target := s.queue[i]
	s.queue = slices.Delete(s.queue, i, i+1)
	if s.abort != nil {
		close(s.abort)
		s.abort = nil
	}
	s.history = append(s.history, s.live...)
	s.live = nil
	s.phase = "idle"
	s.activity = nil
	c.mu.Unlock()
	return c.startTurn(sessionID, target.Text, target.Attachments)
}

func (c *labClient) Abort(_ context.Context, sessionID, _ string) (*gateway.SessionSnapshot, *gateway.RestoredDraft, error) {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return nil, nil, err
	}
	var restored *gateway.RestoredDraft
	if len(s.queue) > 0 {
		texts := make([]string, 0, len(s.queue))
		for _, q := range s.queue {
			texts = append(texts, q.Text)
		}
		restored = &gateway.RestoredDraft{Text: strings.Join(texts, "\n\n")}
		s.queue = nil
	}
	if s.abort != nil {
		close(s.abort)
		s.abort = nil
		c.mu.Unlock()
		return nil, restored, nil
	}
	s.history = append(s.history, s.live...)
	s.live = nil
	s.phase = "idle"
	s.activity = nil
	snap := c.snapshotLocked(s)
	c.mu.Unlock()
	return &snap, restored, nil
}

func (c *labClient) SetModel(_ context.Context, sessionID string, model gateway.ModelRef) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	s.model = model
	snap := c.snapshotLocked(s)
	return &snap, nil
}

func (c *labClient) SetThinkingLevel(_ context.Context, sessionID, level string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	s.thinking = level
	snap := c.snapshotLocked(s)
	return &snap, nil
}

func (c *labClient) Compact(_ context.Context, sessionID, _ string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return nil, err
	}
	s.phase = "compacting"
	s.activity = &gateway.SessionActivity{Kind: "compaction", Reason: "手动压缩"}
	snap := c.snapshotLocked(s)
	c.mu.Unlock()
	go func() {
		time.Sleep(2 * time.Second)
		c.mu.Lock()
		s.phase = "idle"
		s.activity = nil
		s.history = append(s.history, systemItem(c.nextID("compact"), gateway.SystemEvent{Kind: "compaction", TokensBefore: 128400, Summary: "已压缩早期对话：保留需求、决策与未完成事项。"}))
		c.mu.Unlock()
		c.emitSnapshot(sessionID)
	}()
	return &snap, nil
}

func (c *labClient) Reload(_ context.Context, sessionID string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	snap := c.snapshotLocked(s)
	return &snap, nil
}

func (c *labClient) RecordAskAnswers(_ context.Context, sessionID, toolCallID string, answers []gateway.AskAnswer, text, _ string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return nil, err
	}
	details, _ := json.Marshal(map[string]any{"answers": answers})
	for i := range s.history {
		if s.history[i].ToolCallID == toolCallID && s.history[i].Role == "tool" {
			s.history[i].Details = details
			s.history[i].Status = "complete"
			s.history[i].Content = []gateway.ContentPart{{Type: "text", Text: text}}
		}
	}
	s.phase = "idle"
	s.meta.AwaitingAnswer = false
	snap := c.snapshotLocked(s)
	c.mu.Unlock()
	return &snap, nil
}

func (c *labClient) DeclineAsk(_ context.Context, sessionID, toolCallID string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	details, _ := json.Marshal(map[string]any{"answers": []gateway.AskAnswer{}, "cancelled": true})
	for i := range s.history {
		if s.history[i].ToolCallID == toolCallID && s.history[i].Role == "tool" {
			s.history[i].Details = details
			s.history[i].Status = "complete"
		}
	}
	s.phase = "idle"
	s.meta.AwaitingAnswer = false
	snap := c.snapshotLocked(s)
	return &snap, nil
}

func (c *labClient) RespondExtensionUI(context.Context, string, gateway.ExtensionUIResponse) error {
	return nil
}

func (c *labClient) WatchSession(context.Context, string) error   { return nil }
func (c *labClient) UnwatchSession(context.Context, string) error { return nil }

func (c *labClient) StopTask(_ context.Context, sessionID, taskID string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	for i := range s.tasks {
		if s.tasks[i].ID == taskID {
			s.tasks[i].Status = "stopped"
			s.tasks[i].CompletedAt = time.Now().UnixMilli()
		}
	}
	snap := c.snapshotLocked(s)
	return &snap, nil
}

func (c *labClient) DoJSON(_ context.Context, method, path string, body any, out any) error {
	route := path
	if i := strings.IndexByte(route, '?'); i >= 0 {
		route = route[:i]
	}
	if strings.HasPrefix(route, labBoardPath) {
		return c.boardRoute(method, path, body, out)
	}
	if strings.HasPrefix(route, labDailyPath) {
		return c.dailyRoute(method, path, body, out)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if route == "/api/v1/platform/preferences" {
		if method == http.MethodPatch {
			if patch, ok := body.(map[string]any); ok {
				if err := mergeJSON(&c.world.prefs, patch); err != nil {
					return err
				}
			}
		}
		return roundTrip(gateway.PreferencesResponse{Preferences: c.world.prefs, Exists: true}, out)
	}
	if route == "/api/v1/platform/keybindings" && method == http.MethodPatch {
		view, _ := c.world.settings[route].(gateway.KeybindingsView)
		patch, _ := body.(map[string]any)
		key, _ := patch["key"].(string)
		bindings := slices.Clone(view.Bindings)
		for i, b := range bindings {
			if b.ID == patch["id"] {
				bindings[i].Key = b.Default
				if _, ok := patch["key"].(string); ok {
					bindings[i].Key = key
				}
			}
		}
		view.Bindings = bindings
		c.world.settings[route] = view
		return roundTrip(view, out)
	}
	if route == "/api/v1/platform/keybindings" && method == http.MethodDelete {
		view, _ := c.world.settings[route].(gateway.KeybindingsView)
		bindings := slices.Clone(view.Bindings)
		for i := range bindings {
			bindings[i].Key = bindings[i].Default
		}
		view.Bindings = bindings
		c.world.settings[route] = view
		return roundTrip(view, out)
	}
	if handled, err := c.providerRoute(method, route, body, out); handled && method != http.MethodGet {
		return err
	}
	if handled, err := c.usageRoute(method, route, path, body, out); handled {
		return err
	}
	if method != http.MethodGet || out == nil {
		return nil
	}
	if c.world.failReads {
		return errLabSettings
	}
	u, parseErr := url.Parse(path)
	switch data := c.world.settings[route].(type) {
	case map[string]gateway.ExtensionDetailPayload:
		if parseErr != nil {
			return parseErr
		}
		return roundTrip(data[u.Query().Get("path")], out)
	case map[string]gateway.SkillFilePayload:
		if parseErr != nil {
			return parseErr
		}
		return roundTrip(data[u.Query().Get("path")], out)
	case map[string]gateway.PromptFilePayload:
		if parseErr != nil {
			return parseErr
		}
		return roundTrip(data[u.Query().Get("path")], out)
	case map[string]gateway.FileTextResponse:
		if parseErr != nil {
			return parseErr
		}
		return roundTrip(data[u.Query().Get("path")+"|"+u.Query().Get("file")], out)
	}
	if v, ok := c.world.settings[route]; ok {
		return roundTrip(v, out)
	}
	return nil
}

func (c *labClient) OnEvent(fn func(gateway.ServerEvent)) {
	c.mu.Lock()
	c.handlers = append(c.handlers, fn)
	c.mu.Unlock()
}

func (c *labClient) ExportSession(_ context.Context, _, _ string) ([]byte, error) {
	return []byte("{}\n"), nil
}

func (c *labClient) OnDisconnect(func(error)) {}

func (c *labClient) SetHostCapabilities([]string) {}

func (c *labClient) OnHostRequest(func(gateway.HostRequest) gateway.HostResponse) {}

func (c *labClient) SendHostEvent(gateway.HostEvent) error { return nil }

func roundTrip(v any, out any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func mergeJSON(dst any, patch map[string]any) error {
	raw, err := json.Marshal(dst)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	for k, v := range patch {
		m[k] = v
	}
	return roundTrip(m, dst)
}

var _ gateway.GatewayClient = (*labClient)(nil)
