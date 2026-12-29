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
		if !streamingShot.IsGeneratedImages() {
			t.Fatal("streaming partial json codemode calling take_screenshot must show waiting canvas")
		}

		directShot := describeTool(&ToolCallEntry{
			ToolName: "mcp__magpie__chrome_devtools__take_screenshot",
			Running:  true,
		})
		if !directShot.IsGeneratedImages() {
			t.Fatal("running direct take_screenshot must show waiting canvas")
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
}
