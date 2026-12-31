package session

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestTimelineSyncMatchesFullRebuild(t *testing.T) {
	midTurn := 0
	for seed := range uint64(30) {
		rng := rand.New(rand.NewPCG(seed, 7))
		h := NewHub(nil, "", HubHooks{})
		h.ActiveSessionID = "s"
		seq, clock := 0, int64(1000)
		text := func(s string) []gateway.ContentPart { return []gateway.ContentPart{{Type: "text", Text: s}} }
		id := func(prefix string) string { seq++; return fmt.Sprintf("%s%d", prefix, seq) }
		newItem := func() gateway.TranscriptItem {
			clock += int64(rng.IntN(500))
			switch rng.IntN(10) {
			case 0, 1:
				return gateway.TranscriptItem{ID: id("u"), Role: "user", Timestamp: clock, Content: text("看 @src/a.go")}
			case 2, 3:
				input := json.RawMessage(fmt.Sprintf(`{"path":"a%d.go","content":"x\ny"}`, seq))
				return gateway.TranscriptItem{ID: id("a"), Role: "assistant", Status: []string{"streaming", "complete", "error", "aborted"}[rng.IntN(4)], Timestamp: clock, CompletedAt: clock + 5, Content: []gateway.ContentPart{
					{Type: "thinking", Thinking: "想"}, {Type: "toolCall", ToolCallID: fmt.Sprintf("c%d", rng.IntN(seq+3)), ToolName: []string{"write", "read", "bash"}[rng.IntN(3)], Input: input}, {Type: "text", Text: "好"},
				}}
			case 4, 5:
				return gateway.TranscriptItem{ID: id("t"), Role: "tool", ToolCallID: fmt.Sprintf("c%d", rng.IntN(seq+3)), ToolName: "bash", Status: []string{"running", "complete", "error"}[rng.IntN(3)], Timestamp: clock, Input: json.RawMessage(`{"command":"ls"}`), Content: text("out")}
			case 6:
				if rng.IntN(2) == 0 {
					return gateway.TranscriptItem{ID: id("a"), Role: "assistant", Status: "complete", Timestamp: clock, Content: text("先说一句")}
				}
				return gateway.TranscriptItem{ID: id("e"), Role: "assistant", Status: "error", ErrorMessage: "429", Timestamp: clock}
			case 8:
				call, job := id("img"), fmt.Sprintf("job%d", rng.IntN(4))
				tool, input := mcpImageMake, `{"prompt":"x"}`
				if rng.IntN(2) == 0 {
					tool, input = mcpImagePoll, fmt.Sprintf(`{"id":%q}`, job)
				}
				h.ApplySessionProgress("s", gateway.TranscriptProgress{Type: "item_started", Item: &gateway.TranscriptItem{ID: id("a"), Role: "assistant", Status: "complete", Timestamp: clock, Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: call, ToolName: tool, Input: json.RawMessage(input)}}}})
				return gateway.TranscriptItem{ID: id("t"), Role: "tool", ToolCallID: call, ToolName: tool, Status: "complete", Timestamp: clock, Input: json.RawMessage(input), Content: text([]string{stillMaking("image", job), stillMaking("video", job), imageSaved}[rng.IntN(3)])}
			case 7:
				return gateway.TranscriptItem{ID: id("s"), Role: "system", Timestamp: clock, Event: &gateway.SystemEvent{Kind: "compaction_failed", ErrorMessage: "x"}}
			default:
				call := id("ask")
				h.ApplySessionProgress("s", gateway.TranscriptProgress{Type: "item_started", Item: &gateway.TranscriptItem{ID: id("a"), Role: "assistant", Status: "complete", Timestamp: clock, Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: call, ToolName: gateway.AskToolName, Input: json.RawMessage(`{"questions":[{"question":"选哪个","header":"方案","options":[{"label":"甲"},{"label":"乙"}]}]}`)}}}})
				h.ApplySessionProgress("s", gateway.TranscriptProgress{Type: "item_started", Item: &gateway.TranscriptItem{ID: id("t"), Role: "tool", ToolCallID: call, ToolName: gateway.AskToolName, Status: "complete", Timestamp: clock}})
				return gateway.TranscriptItem{ID: id("u"), Role: "user", Timestamp: clock, Content: text("方案：甲")}
			}
		}
		snapshot := func() gateway.SessionSnapshot {
			snap := gateway.SessionSnapshot{ID: "s", Phase: []string{"idle", "turn", "retry"}[rng.IntN(3)]}
			if rng.IntN(3) == 0 {
				snap.Notices = []gateway.TranscriptItem{{ID: id("n"), Role: "system", Timestamp: clock - int64(rng.IntN(900)), Event: &gateway.SystemEvent{Kind: "extension_notice", Message: "提示", Level: "error"}}}
			}
			return snap
		}
		h.ApplySessionSnapshot(snapshot())
		var tl Timeline
		var previous []TimelineRow
		reused := false
		for step := range 120 {
			items := h.TranscriptItems
			switch op := rng.IntN(20); {
			case op == 0:
				h.ApplySessionSnapshot(snapshot())
			case op < 9 && len(items) > 0:
				at := len(items) - 1
				if rng.IntN(5) == 0 {
					at = rng.IntN(len(items))
				}
				it := items[at]
				it.Content = text(fmt.Sprintf("改 %d", step))
				if it.Role == "tool" {
					it.Status = "complete"
				}
				h.ApplySessionProgress("s", gateway.TranscriptProgress{Type: "item_updated", Item: &it})
			case op < 13 && len(items) > 0:
				last := items[len(items)-1]
				h.ApplySessionProgress("s", gateway.TranscriptProgress{Type: "assistant_delta", MessageID: last.ID, ContentIndex: max(0, len(last.Content)-1), Kind: "text", Delta: "增"})
			case op == 13 && len(items) > 0 && items[len(items)-1].Role == "assistant":
				it := items[len(items)-1]
				old := it.ID
				it.ID, it.Status = id("a"), "complete"
				h.ApplySessionProgress("s", gateway.TranscriptProgress{Type: "item_finished", Item: &it, Replaces: old})
			default:
				it := newItem()
				h.ApplySessionProgress("s", gateway.TranscriptProgress{Type: "item_started", Item: &it})
			}
			b := h.ActiveBucket()
			if rng.IntN(15) == 0 {
				b.ExternalTurn = !b.ExternalTurn
			}
			if rng.IntN(4) == 0 {
				continue
			}
			got, kept := tl.Sync(h, "zh-Hans")
			fresh := *b.Transcript
			fresh.edits = nil
			fresh.forgetMerged()
			if full := fresh.Items(); len(full) != len(h.TranscriptItems) || len(full) > 0 && !reflect.DeepEqual(full, h.TranscriptItems) {
				t.Fatalf("seed %d step %d: patched items differ from a full merge", seed, step)
			}
			phase := h.CurrentPhase()
			var full Timeline
			full.build(timelineInput{
				items: h.TranscriptItems, toolStartedAt: b.ToolStartedAt, callSeenAt: b.CallSeenAt, fullOutputs: b.FullToolOutputs,
				livePhase: phase == "turn", externalTurn: b.ExternalTurn, retrying: phase == "retry",
			}, 0)
			want := full.rows
			if len(got) != len(want) {
				t.Fatalf("seed %d step %d: %d rows, want %d", seed, step, len(got), len(want))
			}
			for i := range want {
				if !sameRow(got[i], want[i]) {
					t.Fatalf("seed %d step %d row %d:\n got %+v\nwant %+v", seed, step, i, got[i], want[i])
				}
				if i < kept && !sameRow(previous[i], want[i]) {
					t.Fatalf("seed %d step %d: row %d reported kept but changed", seed, step, i)
				}
			}
			if kept > 0 && kept < len(got) {
				reused = true
				if tl.midTurn {
					midTurn++
				}
			}
			previous = append(previous[:0:0], got...)
		}
		if !reused {
			t.Fatalf("seed %d never reused settled rows", seed)
		}
	}
	if midTurn == 0 {
		t.Fatal("no rows were reused within a turn")
	}
}

func sameRow(a, b TimelineRow) bool {
	strip := func(r TimelineRow) TimelineRow {
		steps := append([]ToolStep(nil), r.Steps...)
		for i := range steps {
			if steps[i].Tool != nil {
				entry := *steps[i].Tool
				entry.args = nil
				steps[i].Tool = &entry
			}
		}
		r.Steps = steps
		return r
	}
	return reflect.DeepEqual(strip(a), strip(b))
}
