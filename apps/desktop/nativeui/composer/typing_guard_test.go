package composer

import (
	"testing"
	"time"
)

func guardAt(ms int) time.Time {
	return time.Unix(0, 0).Add(time.Duration(ms) * time.Millisecond)
}

func TestTypingGuardHoldsNewRequestOnlyWhileTypingRecently(t *testing.T) {
	g := NewTypingGuard()
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardFocus})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardType, Now: guardAt(1000)})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r1"}, Now: guardAt(2000)})
	if !g.IsHeld("r1") {
		t.Fatal("request within idle window while focused must be held")
	}
	if deadline, ok := g.Deadline(); !ok || !deadline.Equal(guardAt(2500)) {
		t.Fatalf("deadline = %v, %v; want 2500ms", deadline, ok)
	}

	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardType, Now: guardAt(2400)})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r1", "r2"}, Now: guardAt(2500)})
	if !g.IsHeld("r1") || !g.IsHeld("r2") {
		t.Fatal("typing extends the hold and a new request id is held too")
	}
	if deadline, _ := g.Deadline(); !deadline.Equal(guardAt(3900)) {
		t.Fatalf("deadline after retype = %v, want 3900ms", deadline)
	}

	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardIdle})
	if g.HasHeld() {
		t.Fatal("idle must release all held requests")
	}
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r1", "r2"}, Now: guardAt(2510)})
	if g.HasHeld() {
		t.Fatal("a request id is held at most once")
	}
}

func TestTypingGuardIgnoresRequestsWhenNotTyping(t *testing.T) {
	g := NewTypingGuard()
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r1"}, Now: guardAt(1000)})
	if g.HasHeld() {
		t.Fatal("request before focus must not be held")
	}

	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardType, Now: guardAt(1000)})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r2"}, Now: guardAt(2500)})
	if g.HasHeld() {
		t.Fatal("request at the idle boundary must not be held")
	}

	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardBlur})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardFocus})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardType, Now: guardAt(3000)})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardBlur})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardFocus})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r3"}, Now: guardAt(3100)})
	if g.HasHeld() {
		t.Fatal("blur must discard the last typing time")
	}
}

func TestTypingGuardReleasesOnBlurSendAndDroppedRequests(t *testing.T) {
	g := NewTypingGuard()
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardFocus})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardType, Now: guardAt(1000)})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r1", "r2"}, Now: guardAt(1100)})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r2"}, Now: guardAt(1200)})
	if g.IsHeld("r1") || !g.IsHeld("r2") {
		t.Fatal("request ids no longer pending must leave the hold set")
	}

	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardBlur})
	if g.HasHeld() || g.focused {
		t.Fatal("blur must release held requests and clear focus")
	}

	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardFocus})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardType, Now: guardAt(2000)})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r3"}, Now: guardAt(2100)})
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardSend})
	if g.HasHeld() || !g.focused {
		t.Fatal("send must release held requests and keep focus")
	}
	g = UpdateTypingGuard(g, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: []string{"r4"}, Now: guardAt(2200)})
	if g.HasHeld() {
		t.Fatal("send resets the last typing time")
	}
}
