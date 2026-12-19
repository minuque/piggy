package session

import (
	"testing"
)

func TestSavedDraftShowsAfterRestartWithoutOpening(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := newStoreHub(&composerStubClient{})
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	hub.Draft = "unsent"
	hub.SaveActiveToBucket()
	hub.Close()

	hub2 := newStoreHub(&composerStubClient{})
	if got := hub2.SessionState("s1"); got != "draft" {
		t.Fatalf("restored history draft state = %q, want draft", got)
	}
	if hub2.PeekBucket("s1") != nil {
		t.Fatal("reading the state should not open the session")
	}
}

func TestOpenSessionHidesDraftState(t *testing.T) {
	hub := newStoreHub(&composerStubClient{})
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1").Draft = "typing"
	if got := hub.SessionState("s1"); got != "" {
		t.Fatalf("open session state = %q, want none", got)
	}
	hub.Bucket("s2").Pasted = []string{"pasted only"}
	if got := hub.SessionState("s2"); got != "draft" {
		t.Fatalf("pasted-only draft state = %q, want draft", got)
	}
}

func TestDiscardHistoryDraftClearsContentAndStore(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := newStoreHub(&composerStubClient{})
	hub.ActiveSessionID = "s2"
	hub.Bucket("s2")
	hub.Draft = "keep me"
	hub.Pasted = []string{"block"}
	hub.StageBytes("note.txt", "text/plain", []byte("bytes"))
	waitCondition(t, func() bool { return len(hub.Attachments) == 1 && hub.Attachments[0].ID != "" })
	hub.SaveActiveToBucket()
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	if got := hub.SessionState("s2"); got != "draft" {
		t.Fatalf("state before discard = %q", got)
	}

	hub.DiscardDraft("s2")
	b := hub.PeekBucket("s2")
	if b == nil || b.Draft != "" || len(b.Pasted) != 0 || len(b.Attachments) != 0 || b.AttachmentBatch != "" {
		t.Fatalf("discard should empty the bucket, got %+v", b)
	}
	if got := hub.SessionState("s2"); got != "" {
		t.Fatalf("state after discard = %q", got)
	}
	hub.Close()

	hub2 := newStoreHub(&composerStubClient{})
	if got := hub2.SessionState("s2"); got != "" {
		t.Fatalf("discarded draft came back after restart: %q", got)
	}
}

func TestDiscardUnopenedSavedDraft(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := newStoreHub(&composerStubClient{})
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	hub.Draft = "saved"
	hub.SaveActiveToBucket()
	hub.Close()

	hub2 := newStoreHub(&composerStubClient{})
	hub2.DiscardDraft("s1")
	if got := hub2.SessionState("s1"); got != "" {
		t.Fatalf("state after discard = %q", got)
	}
	hub2.Close()

	hub3 := newStoreHub(&composerStubClient{})
	if b := hub3.Bucket("s1"); b.Draft != "" {
		t.Fatalf("discarded saved draft restored: %q", b.Draft)
	}
}

func TestDiscardDraftCancelsQueueEdit(t *testing.T) {
	hub, b := editHub(t, &stubEditClient{})
	hub.BeginQueueEdit("q1")
	hub.Draft = "edited"
	hub.SaveActiveToBucket()
	hub.ActiveSessionID = "s2"
	hub.Bucket("s2")
	if got := hub.SessionState("s1"); got != "draft" {
		t.Fatalf("session with an edit in progress state = %q", got)
	}

	hub.DiscardDraft("s1")
	if b.QueueEdit != nil {
		t.Fatal("discard should end the queue edit")
	}
	if b.Draft != "" || len(b.Pasted) != 0 || len(b.Attachments) != 0 {
		t.Fatalf("discard should clear the parked draft too, got %+v", b)
	}
	if q := b.Transcript.Snapshot.Queue; len(q) != 2 || q[0].Text != "first" {
		t.Fatalf("queue should be unchanged, got %+v", q)
	}
}

func TestQueueEditSurvivesRestartAsDraftAndStash(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub, _ := editHub(t, &stubEditClient{})
	hub.BeginQueueEdit("q1")
	hub.Draft = "first, edited"
	hub.SaveActiveToBucket()
	hub.Close()

	hub2 := newStoreHub(&composerStubClient{})
	if b := hub2.Bucket("s1"); b.Draft != "first, edited" || b.QueueEdit != nil {
		t.Fatalf("edit buffer should come back as a plain draft, got %+v", b)
	}
	entries := hub2.StashEntries()
	if len(entries) != 1 || entries[0].Draft != "my draft" {
		t.Fatalf("parked draft should move to the stash, got %+v", entries)
	}
	hub2.Close()

	hub3 := newStoreHub(&composerStubClient{})
	if entries := hub3.StashEntries(); len(entries) != 1 {
		t.Fatalf("parked draft should be stashed once, got %d entries", len(entries))
	}
}

func TestOutcomeOnOpenSessionIsSeen(t *testing.T) {
	hub := newStoreHub(&composerStubClient{})
	hub.ActiveSessionID = "s1"
	hub.MarkFinished("s1", "error")
	hub.MarkFinished("s2", "error")
	if got := hub.SessionState("s1"); got != "" {
		t.Fatalf("open session state = %q, want none", got)
	}
	if got := hub.SessionState("s2"); got != "error" {
		t.Fatalf("background session state = %q, want error", got)
	}
}
