package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const (
	mcpImageMake = "mcp__magpie__magpie_image__generate_image"
	mcpVideoMake = "mcp__magpie__magpie_image__generate_video"
	mcpImagePoll = "mcp__magpie__magpie_image__generation_result"
	mcpShot      = "mcp__magpie__chrome_devtools__take_screenshot"
	imageSaved   = "Generated with minimax-cn/image-01, saved to:\n- C:\\out\\boat.jpg\nThe image is 1024x1024 pixels.\n"
)

func stillMaking(kind, id string) string {
	return "The " + kind + " is still being made (20 s so far; it can take a few minutes). It goes on without this call and will be saved in the project (generated-images/ unless path said where). Don't ask for it again: call generation_result with id \"" + id + "\" to wait for it and get its path."
}

func TestGeneratedImagePathsMatchTheTurnSummaryExtension(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "packages", "extensions", "test", "fixtures", "generated-images.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name     string
		ToolName string
		Input    json.RawMessage
		Details  json.RawMessage
		Output   string
		Files    []string
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		entry := describeTool(&ToolCallEntry{ToolName: tc.ToolName, Input: tc.Input, Details: tc.Details, Output: tc.Output})
		var got []string
		if entry.ImageCall != nil {
			got = entry.ImageCall.Files
		}
		if !slices.Equal(got, tc.Files) {
			t.Errorf("%s: files = %q, want %q", tc.Name, got, tc.Files)
		}
	}
}

type imageTurn struct {
	items []gateway.TranscriptItem
	live  bool
}

func (s *imageTurn) user(id string) {
	s.items = append(s.items, gateway.TranscriptItem{ID: id, Role: "user", Timestamp: 1, Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: "画"}}})
}

func (s *imageTurn) say(id string) {
	s.items = append(s.items, gateway.TranscriptItem{ID: id, Role: "assistant", Timestamp: 1, Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: "还在画"}}})
}

func (s *imageTurn) call(id, tool, input, details, output string, isError bool) {
	s.items = append(s.items, gateway.TranscriptItem{ID: "a-" + id, Role: "assistant", Timestamp: 1, Status: "complete", Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: id, ToolName: tool, Input: json.RawMessage(input)}}})
	res := gateway.TranscriptItem{ID: "r-" + id, Role: "tool", ToolCallID: id, ToolName: tool, Timestamp: 2, Status: "running", IsError: isError}
	if output != "" {
		res.Status = "complete"
		res.Content = []gateway.ContentPart{{Type: "text", Text: output}}
	}
	if details != "" {
		res.Details = json.RawMessage(details)
	}
	s.items = append(s.items, res)
}

func (s *imageTurn) slots() []ImageSlot {
	var out []ImageSlot
	for _, row := range BuildTimelineRows(s.items, nil, nil, s.live, false, false) {
		for _, slot := range row.ImageSlots {
			if slot.State != ImageSlotHidden {
				out = append(out, *slot)
			}
		}
	}
	return out
}

func (s *imageTurn) expect(t *testing.T, what string, want ...ImageSlot) {
	t.Helper()
	got := s.slots()
	if !slices.EqualFunc(got, want, func(g, w ImageSlot) bool {
		return g.Key == w.Key && g.Kind == w.Kind && g.State == w.State && g.Err == w.Err && slices.Equal(g.Files, w.Files)
	}) {
		t.Fatalf("%s:\n got %+v\nwant %+v", what, got, want)
	}
}

func TestAsyncImageKeepsOneSlotAcrossReplies(t *testing.T) {
	s := &imageTurn{live: true}
	waiting := ImageSlot{Key: "make:0", State: ImageSlotWaiting}
	s.user("u1")
	s.call("make", mcpImageMake, `{"prompt":"boat"}`, "", "", false)
	s.expect(t, "running", waiting)
	s.items = s.items[:1]
	s.call("make", mcpImageMake, `{"prompt":"boat"}`, "", stillMaking("image", "img_1"), false)
	s.expect(t, "pending", waiting)
	s.say("t1")
	s.expect(t, "reply after pending", waiting)
	s.call("p1", mcpImagePoll, `{"id":"img_1"}`, "", "", false)
	s.expect(t, "poll running", waiting)
	s.items = s.items[:len(s.items)-2]
	s.call("p1", mcpImagePoll, `{"id":"img_1"}`, "", stillMaking("image", "img_1"), false)
	s.say("t2")
	s.expect(t, "poll still pending", waiting)

	stopped := &imageTurn{items: s.items}
	stopped.expect(t, "turn ended without an image")

	s.call("p2", mcpImagePoll, `{"id":"img_1"}`, "", imageSaved, false)
	s.say("t3")
	s.expect(t, "poll done", ImageSlot{Key: "make:0", State: ImageSlotReady, Files: []string{`C:\out\boat.jpg`}})
}

func TestParallelImageJobsSettleById(t *testing.T) {
	s := &imageTurn{live: true}
	s.user("u1")
	s.call("a", mcpImageMake, `{}`, "", stillMaking("image", "img_a"), false)
	s.call("b", mcpImageMake, `{}`, "", stillMaking("image", "img_b"), false)
	s.call("pb", mcpImagePoll, `{"id":"img_b"}`, "", imageSaved, false)
	s.expect(t, "second job first",
		ImageSlot{Key: "a:0", State: ImageSlotWaiting},
		ImageSlot{Key: "b:0", State: ImageSlotReady, Files: []string{`C:\out\boat.jpg`}})
	s.call("pa", mcpImagePoll, `{"id":"img_a"}`, "", "vendor refused the prompt", true)
	s.expect(t, "first job failed",
		ImageSlot{Key: "a:0", State: ImageSlotFailed, Err: "vendor refused the prompt"},
		ImageSlot{Key: "b:0", State: ImageSlotReady, Files: []string{`C:\out\boat.jpg`}})
}

func TestAsyncVideoKeepsOneVideoSlot(t *testing.T) {
	const (
		makeVideo = "mcp__minimax__generate_video"
		pollVideo = "mcp__minimax__query_video_generation"
	)
	for _, tc := range []struct{ name, make, poll, id, started, still, done string }{
		{"magpie", mcpVideoMake, mcpImagePoll, `{"id":"vid_1"}`, stillMaking("video", "vid_1"), stillMaking("video", "vid_1"),
			"Generated a video with m, saved to:\n- C:\\out\\clip.mp4\n"},
		{"minimax", makeVideo, pollVideo, `{"task_id":"271"}`,
			"Success. Video generation task submitted: Task ID: 271. Please use `query_video_generation` tool to check the status of the task and get the result.",
			"Video generation task is still processing: Task ID: 271.", `Success. Video saved as: C:\out\clip.mp4`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &imageTurn{live: true}
			waiting := ImageSlot{Key: "v:0", Kind: MediaVideo, State: ImageSlotWaiting}
			s.user("u1")
			s.call("v", tc.make, `{}`, "", tc.started, false)
			s.say("t1")
			s.expect(t, "started", waiting)
			s.call("p1", tc.poll, tc.id, "", "", false)
			s.expect(t, "poll running", waiting)
			s.items = s.items[:len(s.items)-2]
			s.call("p1", tc.poll, tc.id, "", tc.still, false)
			s.expect(t, "poll still pending", waiting)
			s.call("p2", tc.poll, tc.id, "", tc.done, false)
			s.expect(t, "done", ImageSlot{Key: "v:0", Kind: MediaVideo, State: ImageSlotReady, Files: []string{`C:\out\clip.mp4`}})
		})
	}
}

func TestSpeechSlotFollowsTheCall(t *testing.T) {
	run := func(tool, output string) *imageTurn {
		s := &imageTurn{live: true}
		s.user("u1")
		s.call("a", tool, `{"text":"hi","output_directory":"C:\\out"}`, "", output, false)
		return s
	}
	slot := func(state ImageSlotState, err string, files ...string) ImageSlot {
		return ImageSlot{Key: "a:0", Kind: MediaSpeech, State: state, Err: err, Files: files}
	}
	const eleven, minimax = "mcp__elevenlabs__text_to_speech", "mcp__minimax__text_to_audio"
	run(eleven, "").expect(t, "running", slot(ImageSlotWaiting, ""))
	run(eleven, `Success. File saved as: C:\my out\tts_hi.mp3. Voice used: Adam`).
		expect(t, "done", slot(ImageSlotReady, "", `C:\my out\tts_hi.mp3`))
	run(minimax, "Failed to generate audio: no credit").expect(t, "failed in plain text", slot(ImageSlotFailed, "Failed to generate audio: no credit"))
	run(minimax, "Success. Audio URL: https://example.com/a.mp3").expect(t, "remote only")
	run("mcp__elevenlabs__compose_music", `Success. File saved as: C:\out\m.mp3.`).expect(t, "music is not speech")
}

func TestSpeechAndVideoStayOutOfToolImages(t *testing.T) {
	entry := describeTool(&ToolCallEntry{ToolName: mcpVideoMake, Output: "Generated a video with m, saved to:\n- C:\\out\\clip.mp4\n"})
	if len(entry.ImageCall.Files) != 1 || entry.ImageTotal() != 0 {
		t.Fatalf("files = %q, image files = %q", entry.ImageCall.Files, entry.ImageFiles)
	}
}

func TestWaitingSlotCountsFromTheTaskStart(t *testing.T) {
	s := &imageTurn{live: true}
	s.user("u1")
	s.call("v", mcpVideoMake, `{}`, "", stillMaking("video", "vid_1"), false)
	s.say("t1")
	s.call("p", mcpImagePoll, `{"id":"vid_1"}`, "", "", false)
	for _, row := range BuildTimelineRows(s.items, map[string]int64{"v": 5000, "p": 90000}, nil, true, false, false) {
		for _, slot := range row.ImageSlots {
			if slot.State == ImageSlotWaiting && slot.Start != 5000 {
				t.Fatalf("slot starts at %d, want the making call's 5000", slot.Start)
			}
		}
	}
}

func TestCodemodeImageSlots(t *testing.T) {
	run := func(details, output string, isError bool) *imageTurn {
		s := &imageTurn{live: true}
		s.user("u1")
		s.call("c", "codemode", `{"code":"..."}`, details, output, isError)
		return s
	}
	calls := func(name, status, extra string) string {
		return `{"calls":[{"name":"` + name + `","args":"{}","status":"` + status + `"` + extra + `}]}`
	}
	for _, name := range []string{mcpImageMake, "models.generateImages"} {
		run(calls(name, "running", ""), "", false).expect(t, name+" running", ImageSlot{Key: "c:0", State: ImageSlotWaiting})
		run(calls(name, "error", `,"error":"unknown model foo"`), "Script completed", false).
			expect(t, name+" failed but caught", ImageSlot{Key: "c:0", State: ImageSlotFailed, Err: "unknown model foo"})
	}
	run(calls(mcpShot, "running", ""), "", false).expect(t, "screenshot running")
	run(calls(mcpShot, "ok", ""), `[Image saved to C:\Temp\pi-codemode-1.png (image/png, 1.3MB)]`, false).expect(t, "screenshot done")
	run(calls(mcpImageMake, "ok", ""), stillMaking("image", "img_1")+"\n"+stillMaking("image", "img_2"), false).
		expect(t, "two jobs from one script", ImageSlot{Key: "c:0", State: ImageSlotWaiting}, ImageSlot{Key: "c:1", State: ImageSlotWaiting})
	run(`{"calls":[{"name":"`+mcpImageMake+`","args":"{}","status":"ok"},{"name":"`+mcpImagePoll+`","args":"{\"id\":\"img_1\"}","status":"ok"}]}`,
		stillMaking("image", "img_1")+"\n"+imageSaved, false).
		expect(t, "script polls to the end", ImageSlot{Key: "c:0", State: ImageSlotReady, Files: []string{`C:\out\boat.jpg`}})

	sub := func(name, status string) string {
		return `{"name":"` + name + `","args":"{}","status":"` + status + `","error":"` + map[string]string{"error": "402"}[status] + `"}`
	}
	mixed := func(subs ...string) string { return `{"calls":[` + strings.Join(subs, ",") + `]}` }
	video := ImageSlot{Key: "c:1", Kind: MediaVideo, State: ImageSlotFailed, Err: "402"}
	run(mixed(sub(mcpImageMake, "ok"), sub("mcp__magpie__magpie_image__generate_video", "error")), imageSaved, false).
		expect(t, "video fails beside a saved image", ImageSlot{Key: "c:0", State: ImageSlotReady, Files: []string{`C:\out\boat.jpg`}}, video)
	run(mixed(sub(mcpImageMake, "ok"), sub("mcp__magpie__magpie_image__generate_video", "error")), stillMaking("image", "img_1"), false).
		expect(t, "video fails beside a pending image", ImageSlot{Key: "c:0", State: ImageSlotWaiting}, video)
	run(mixed(sub(mcpImageMake, "error"), sub(mcpImageMake, "ok")), imageSaved, false).
		expect(t, "a retry that worked", ImageSlot{Key: "c:0", State: ImageSlotReady, Files: []string{`C:\out\boat.jpg`}})
}

func TestCodemodeScreenshotStaysAnOrdinaryToolImage(t *testing.T) {
	entry := describeTool(&ToolCallEntry{
		ToolName: "codemode",
		Details:  json.RawMessage(`{"calls":[{"name":"` + mcpShot + `","args":"{}","status":"ok"}]}`),
		Output:   `[Image saved to C:\Temp\pi-codemode-1.png (image/png, 1.3MB)]`,
		Images:   []gateway.ContentPart{{Type: "image", MimeType: "image/png", Data: "AA=="}},
	})
	if entry.IsGeneratedImages() || !slices.Equal(entry.ImageFiles, []string{`C:\Temp\pi-codemode-1.png`}) {
		t.Fatalf("generated=%v files=%q", entry.IsGeneratedImages(), entry.ImageFiles)
	}
}

func TestIncrementalSyncStillSettlesAnImageAboveLaterReplies(t *testing.T) {
	s := &imageTurn{live: true}
	s.user("u1")
	s.call("make", mcpImageMake, `{}`, "", stillMaking("image", "img_1"), false)
	s.say("t1")
	s.call("ls1", "bash", `{}`, "", "ok", false)
	s.say("t2")
	s.call("poll", mcpImagePoll, `{"id":"img_1"}`, "", imageSaved, false)
	s.say("t3")
	s.call("ls2", "bash", `{}`, "", "ok", false)
	s.say("t4")
	s.call("ls3", "bash", `{}`, "", "ok", false)

	var tl Timeline
	seen := 0
	for n := 1; n <= len(s.items); n++ {
		kept := tl.build(timelineInput{items: s.items[:n:n], livePhase: true}, seen)
		seen = n
		want := BuildTimelineRows(s.items[:n:n], nil, nil, true, false, false)
		if len(tl.rows) != len(want) {
			t.Fatalf("%d items: %d rows, want %d", n, len(tl.rows), len(want))
		}
		for i := range want {
			if !SameImageSlots(imageSlotShapes(tl.rows[i]), imageSlotShapes(want[i])) {
				t.Fatalf("%d items: row %d slots differ from a full rebuild (kept %d)", n, i, kept)
			}
		}
	}
	if tl.settled == 0 {
		t.Fatal("rows must settle again once the image job is done")
	}
}

func imageSlotShapes(row TimelineRow) []*ImageSlot {
	out := make([]*ImageSlot, len(row.ImageSlots))
	for i, slot := range row.ImageSlots {
		shape := *slot
		shape.Source = nil
		out[i] = &shape
	}
	return out
}
