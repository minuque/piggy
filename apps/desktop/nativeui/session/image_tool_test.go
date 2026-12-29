package session

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestDescribeGeneratedImagesCoversAllScenarios(t *testing.T) {
	t.Run("mcp generate_image running and path-only result", func(t *testing.T) {
		running := describeTool(&ToolCallEntry{
			ToolName: "mcp__magpie__magpie_image__generate_image",
			Running:  true,
		})
		if !running.IsGeneratedImages() {
			t.Fatal("running mcp generate_image must enable generated images card")
		}

		done := describeTool(&ToolCallEntry{
			ToolName: "mcp__magpie__magpie_image__generate_image",
			Output:   "Saved at C:\\out\\poster.png and ignored https://example.com/a.png and \\\\srv\\share\\bad.png",
		})
		if !done.IsGeneratedImages() {
			t.Fatal("completed mcp generate_image must enable generated images card")
		}
		if want := []string{`C:\out\poster.png`}; !slices.Equal(done.ImageFiles, want) {
			t.Fatalf("ImageFiles = %v, want %v", done.ImageFiles, want)
		}
	})

	t.Run("codemode screenshot with saved marker and inline image", func(t *testing.T) {
		entry := describeTool(&ToolCallEntry{
			ToolName: "codemode",
			Output:   "Script completed\n[Image saved to C:\\Users\\me\\AppData\\Local\\Temp\\pi-codemode-1.png (image/png, 48 KB)]",
			Details:  json.RawMessage(`{"calls":[{"name":"mcp__magpie__chrome_devtools__take_screenshot","status":"ok"}]}`),
			Images:   []gateway.ContentPart{{Type: "image", MimeType: "image/png", Data: "AA=="}},
		})
		if !entry.IsGeneratedImages() {
			t.Fatal("codemode screenshot must enter generated images card")
		}
		if want := []string{`C:\Users\me\AppData\Local\Temp\pi-codemode-1.png`}; !slices.Equal(entry.ImageFiles, want) {
			t.Fatalf("ImageFiles = %v, want %v", entry.ImageFiles, want)
		}
	})

	t.Run("codemode running image generator detected from input code", func(t *testing.T) {
		running := describeTool(&ToolCallEntry{
			ToolName: "codemode",
			Running:  true,
			Input:    json.RawMessage(`{"code":"await tools.mcp__magpie__magpie_image__generate_image({ prompt: 'cat' })"}`),
		})
		if !running.IsGeneratedImages() {
			t.Fatal("running codemode calling generate_image must show generating state")
		}

		streamingShot := describeTool(&ToolCallEntry{
			ToolName: "codemode",
			Running:  true,
			Input:    json.RawMessage(`{"code":"await tools.mcp__magpie__chrome_devtools__take_screenshot({ pageId: 3`),
		})
		if streamingShot.IsGeneratedImages() {
			t.Fatal("running codemode calling take_screenshot must not show speculative waiting canvas")
		}

		directShot := describeTool(&ToolCallEntry{
			ToolName: "mcp__magpie__chrome_devtools__take_screenshot",
			Running:  true,
		})
		if directShot.IsGeneratedImages() {
			t.Fatal("running direct take_screenshot must not show speculative waiting canvas")
		}

		normal := describeTool(&ToolCallEntry{
			ToolName: "codemode",
			Running:  true,
			Input:    json.RawMessage(`{"code":"await tools.edit({ path: 'a.ts' })"}`),
		})
		if normal.IsGeneratedImages() {
			t.Fatal("ordinary running codemode must not show generating state")
		}
	})

	t.Run("codemode screenshot that emits an image shows waiting canvas while running", func(t *testing.T) {
		for _, input := range []string{
			`{"code":"const s = await tools.mcp__magpie__chrome_devtools__take_screenshot({pageId:4});\nconst img = s.content.find(c=>c.type===\"image\");\nimage(\"data:\"+img.data);"}`,
			`{"code":"const s = await tools.mcp__magpie__chrome_devtools__take_screenshot({pageId:4});\nimage(`,
		} {
			entry := describeTool(&ToolCallEntry{ToolName: "codemode", Running: true, Input: json.RawMessage(input)})
			if !entry.IsGeneratedImages() || !entry.ScreenshotImage {
				t.Fatalf("screenshot passed to image() must show waiting canvas: %s", input)
			}
		}
	})

	t.Run("read tool with inline image stays excluded from generated images card", func(t *testing.T) {
		entry := describeTool(&ToolCallEntry{
			ToolName: "read",
			Output:   "[Image saved to /tmp/ignored.png]",
			Images:   []gateway.ContentPart{{Type: "image", MimeType: "image/png", Data: "AA=="}},
		})
		if entry.IsGeneratedImages() || len(entry.ImageFiles) != 0 {
			t.Fatalf("read must stay non-generated: gen=%v files=%v", entry.IsGeneratedImages(), entry.ImageFiles)
		}
	})

	t.Run("async image producer, poller, job id extraction, and video detection", func(t *testing.T) {
		gen := describeTool(&ToolCallEntry{
			ToolName: "mcp__magpie__magpie_image__generate_image",
			Output:   `Still generating. Call generation_result with id "gen_abc123".`,
		})
		if gen.ImageGenRole() != ImageGenAsync {
			t.Fatalf("generate_image role = %v, want ImageGenAsync", gen.ImageGenRole())
		}
		if got := gen.GenerationJobID(); got != "gen_abc123" {
			t.Fatalf("generate_image job id = %q, want gen_abc123", got)
		}

		poll := describeTool(&ToolCallEntry{
			ToolName: "mcp__magpie__magpie_image__generation_result",
			Input:    json.RawMessage(`{"id":"gen_abc123"}`),
			Running:  true,
		})
		if poll.ImageGenRole() != ImageGenPoll {
			t.Fatalf("generation_result role = %v, want ImageGenPoll", poll.ImageGenRole())
		}
		if got := poll.GenerationJobID(); got != "gen_abc123" {
			t.Fatalf("generation_result job id = %q, want gen_abc123", got)
		}

		cmPoll := describeTool(&ToolCallEntry{
			ToolName: "codemode",
			Running:  true,
			Input:    json.RawMessage(`{"code":"await tools.mcp__magpie__magpie_image__generation_result({ id: 'job-99' })"}`),
		})
		if cmPoll.ImageGenRole() != ImageGenPoll {
			t.Fatalf("codemode poll role = %v, want ImageGenPoll", cmPoll.ImageGenRole())
		}
		if got := cmPoll.GenerationJobID(); got != "job-99" {
			t.Fatalf("codemode poll job id = %q, want job-99", got)
		}

		builtin := describeTool(&ToolCallEntry{
			ToolName: "generate_images",
			Running:  false,
		})
		if builtin.ImageGenRole() != ImageGenSync {
			t.Fatalf("builtin generate_images role = %v, want ImageGenSync", builtin.ImageGenRole())
		}

		vid := describeTool(&ToolCallEntry{
			ToolName: "mcp__magpie__magpie_image__generate_video",
			Output:   `{"id":"vid-42","status":"pending"}`,
		})
		if !vid.IsVideoGenerator() {
			t.Fatal("generate_video must be detected as video generator")
		}
		if got := vid.GenerationJobID(); got != "vid-42" {
			t.Fatalf("video job id = %q, want vid-42", got)
		}

		vidPoll := describeTool(&ToolCallEntry{
			ToolName: "mcp__magpie__magpie_image__generation_result",
			Input:    json.RawMessage(`{"id":"vid-42"}`),
			Output:   `Saved video to C:\out\clip.mp4`,
		})
		if !vidPoll.HasVideoArtifact() {
			t.Fatal("video output must be detected by HasVideoArtifact")
		}
	})

	t.Run("codemode take_screenshot failure and error paths do not produce phantom cards", func(t *testing.T) {
		accessDenied := describeTool(&ToolCallEntry{
			ToolName: "codemode",
			Output:   "Script completed\nWall time 0.3 seconds\nOutput:\n {\"shot\":{\"content\":[{\"type\":\"text\",\"text\":\"Error: Access denied: path \\\"C:/Users/me/.piggy/scratch/877efd09/shot-hero.png\\\" (canonical: \\\"C:\\\\\\\\Users\\\\\\\\me\\\\\\\\.piggy\\\\\\\\scratch\\\\\\\\877efd09\\\\\\\\shot-hero.png\\\") is not within any of the configured roots\"}]}}",
			Details:  json.RawMessage(`{"calls":[{"name":"mcp__magpie__chrome_devtools__take_screenshot","status":"ok"}]}`),
		})
		if accessDenied.IsGeneratedImages() || len(accessDenied.ImageFiles) != 0 {
			t.Fatalf("access denied error path must not become image card: gen=%v files=%v", accessDenied.IsGeneratedImages(), accessDenied.ImageFiles)
		}

		rawJSON := describeTool(&ToolCallEntry{
			ToolName: "codemode",
			Running:  true,
			Input:    json.RawMessage(`{"code":"const shot = await tools.mcp__magpie__chrome_devtools__take_screenshot({pageId:2}); return shot;"}`),
		})
		if rawJSON.IsGeneratedImages() {
			t.Fatal("running codemode calling take_screenshot must not show speculative waiting card")
		}

		timeout := describeTool(&ToolCallEntry{
			ToolName: "codemode",
			Output:   `{"content":[{"text":"The MCP server chrome-devtools couldn't run take_screenshot: it didn't answer in 50s"}],"isError":true}`,
			Details:  json.RawMessage(`{"calls":[{"name":"mcp__magpie__chrome_devtools__take_screenshot","status":"error"}]}`),
		})
		if timeout.IsGeneratedImages() || len(timeout.ImageFiles) != 0 {
			t.Fatalf("timed out screenshot must not show card: gen=%v files=%v", timeout.IsGeneratedImages(), timeout.ImageFiles)
		}
	})
}
