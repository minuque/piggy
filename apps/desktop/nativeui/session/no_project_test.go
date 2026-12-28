package session

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func projectSession(id, cwd string) gateway.SessionMetadata {
	return gateway.SessionMetadata{ID: id, Cwd: cwd, UpdatedAt: 5}
}

func TestFirstUseWithoutProjectsStartsNoProjectChat(t *testing.T) {
	h := newStoreHub(nil)
	if id := h.EnsureHomeDraftSilent(); !IsNoProjectDraft(id) {
		t.Fatalf("home draft = %q, want the no-project draft so the first message can be sent", id)
	}
	if h.ActiveCwd() != "" || !h.ActiveNoProject() {
		t.Fatalf("cwd = %q, a no-project draft must not borrow a folder", h.ActiveCwd())
	}
}

func TestNewSessionInheritsNoProject(t *testing.T) {
	h := newStoreHub(nil)
	h.Sessions = []gateway.SessionMetadata{
		projectSession("p", "/repo/piggy"),
		{ID: "chat", Cwd: "/home/.piggy/scratch/chat", Ephemeral: true, UpdatedAt: 9},
	}
	h.ActiveSessionID = "chat"
	if id := h.OpenDraftSession(""); !IsNoProjectDraft(id) {
		t.Fatalf("draft = %q, new session from a no-project chat must not reuse its folder", id)
	}
	h.ActiveSessionID = "p"
	if id := h.OpenDraftSession(""); id != DraftSessionID("/repo/piggy") {
		t.Fatalf("draft = %q, new session from a project must stay in it", id)
	}
	if id := h.OpenProjectDraft(""); !IsNoProjectDraft(id) {
		t.Fatalf("draft = %q, an explicit no-project choice must not fall back to a project", id)
	}
}

func TestAdoptedNoProjectSessionStaysNoProject(t *testing.T) {
	h := newStoreHub(nil)
	id := h.OpenProjectDraft("")
	h.adoptCreatedDraft(id, &gateway.SessionSnapshot{ID: "real", Cwd: "/home/.piggy/scratch/real", Attached: true, Revision: 1})
	if h.ActiveSessionID != "real" || !h.ActiveNoProject() {
		t.Fatalf("active = %q noProject = %v, the session must not become a project before the next catalog", h.ActiveSessionID, h.ActiveNoProject())
	}
	if slices.ContainsFunc(KnownProjects(h, nil), func(p ProjectItem) bool { return p.Cwd != "" }) {
		t.Fatal("a session folder must not be listed as a project")
	}
}
