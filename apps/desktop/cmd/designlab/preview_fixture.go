package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func labSamplePNGBytes() []byte {
	const w, h = 960, 600
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{R: 245, G: 246, B: 250, A: 255}
	card := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	border := color.RGBA{R: 224, G: 228, B: 236, A: 255}
	accent := color.RGBA{R: 60, G: 83, B: 205, A: 255}
	muted := color.RGBA{R: 230, G: 234, B: 242, A: 255}
	fillRect := func(x0, y0, x1, y1 int, c color.RGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				img.SetRGBA(x, y, c)
			}
		}
	}
	fillRect(0, 0, w, h, bg)
	fillRect(28, 28, 220, h-28, card)
	fillRect(240, 28, w-28, h-28, card)
	fillRect(240, 28, w-28, 76, muted)
	fillRect(264, 44, 420, 60, accent)
	fillRect(48, 52, 180, 68, accent)
	for i := range 5 {
		y := 96 + i*40
		fillRect(48, y, 196, y+24, muted)
	}
	fillRect(272, 112, w-60, 230, bg)
	fillRect(272, 112, w-60, 114, border)
	fillRect(272, 260, w-60, 440, bg)
	fillRect(272, 480, w-60, h-52, card)
	fillRect(272, 480, w-60, 482, border)
	fillRect(w-116, 496, w-74, 528, accent)
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func labSamplePNGDataURL() string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(labSamplePNGBytes())
}

var (
	labSamplePNGOnce sync.Once
	labSamplePNGFile string
)

func labSamplePNGPath() string {
	labSamplePNGOnce.Do(func() {
		p := filepath.Join(os.TempDir(), "piggy-designlab-preview.png")
		if err := os.WriteFile(p, labSamplePNGBytes(), 0o600); err == nil {
			labSamplePNGFile = p
		}
	})
	return labSamplePNGFile
}

func previewSession() *labSession {
	return &labSession{
		meta: meta("s-preview", "文件预览、产物卡与图片批注", labCwdMain, 2),
		history: []gateway.TranscriptItem{
			{
				ID:        "pv-u1",
				Role:      "user",
				Timestamp: ts(20),
				Content: []gateway.ContentPart{
					text("把链接修好、补一份用量表并生成界面对照图，参考 [DESIGN.md](docs/DESIGN.md) 与 [user_markdown.go:72](apps/desktop/nativeui/transcript/user_markdown.go:72)。"),
					{Type: "image", MimeType: "image/png", Data: labSamplePNGDataURL()},
				},
			},
			assistantAt("pv-a1", ts(21), text("已修复本地文件链接解析并补全多类型预览，细节见 `apps/desktop/nativeui/transcript/user_markdown.go:72` 与 `docs/data/usage.csv`。")),
			systemAt("pv-card", ts(21)+300, gateway.SystemEvent{
				Kind:       "extension_message",
				CustomType: "turn-summary",
				Card: &gateway.PiggyUICard{
					Version: 1,
					Kind:    "diff_summary",
					Title:   "本轮产物",
					Files: []gateway.PiggyUIDiffFile{
						{Path: "apps/desktop/nativeui/transcript/user_markdown.go", Add: 14, Del: 3},
						{Path: "apps/desktop/nativeui/transcript/file_link.go", Add: 26, Del: 4},
						{Path: "docs/DESIGN.md", Add: 2, Del: 0},
					},
					Artifacts: []gateway.PiggyUITurnArtifact{
						{Kind: "file", Label: "docs/data/usage.csv", Target: "docs/data/usage.csv"},
						{Kind: "image", Label: "workbench-preview.png", Target: labSamplePNGPath()},
						{Kind: "board", Label: "会话画板 · 预览交互架构", Target: "s-rich"},
					},
				},
			}),
		},
	}
}

func previewManySession() *labSession {
	return &labSession{
		meta: meta("s-preview-many", "大量产物与分组折叠", labCwdMain, 2),
		history: []gateway.TranscriptItem{
			userAt("pvm-u1", ts(30), "把文件预览、Diff 弹框、路径安全校验和图片批注整套链路一起落地，并补全测试与文档。"),
			assistantAt("pvm-a1", ts(31), text("已完成整套链路重构并补齐单测，本次改动涉及 10 个源码文件和 4 项衍生文档/图表产物。")),
			systemAt("pvm-card", ts(31)+300, gateway.SystemEvent{
				Kind:       "extension_message",
				CustomType: "turn-summary",
				Card: &gateway.PiggyUICard{
					Version: 1,
					Kind:    "diff_summary",
					Title:   "本轮产物",
					Files: []gateway.PiggyUIDiffFile{
						{Path: "apps/desktop/nativeui/workspace/preview_dialog.go", Add: 124, Del: 18},
						{Path: "apps/desktop/nativeui/workspace/preview_state.go", Add: 96, Del: 12},
						{Path: "apps/desktop/nativeui/workspace/file_viewer_view.go", Add: 64, Del: 9},
						{Path: "apps/desktop/nativeui/workspace/file_preview.go", Add: 88, Del: 4},
						{Path: "apps/desktop/nativeui/transcript/ext_card.go", Add: 72, Del: 15},
						{Path: "apps/desktop/nativeui/transcript/user_markdown.go", Add: 41, Del: 7},
						{Path: "apps/desktop/nativeui/transcript/lightbox.go", Add: 33, Del: 6},
						{Path: "apps/desktop/nativeui/transcript/lightbox_annotate.go", Add: 118, Del: 21},
						{Path: "apps/desktop/nativeui/kit/local_path.go", Add: 54, Del: 3},
						{Path: "apps/desktop/nativeui/kit/image_guard.go", Add: 46, Del: 0},
					},
					Artifacts: []gateway.PiggyUITurnArtifact{
						{Kind: "file", Label: "docs/data/usage.csv", Target: "docs/data/usage.csv"},
						{Kind: "file", Label: "docs/DESIGN.md", Target: "docs/DESIGN.md"},
						{Kind: "image", Label: "workbench-preview.png", Target: labSamplePNGPath()},
						{Kind: "board", Label: "会话画板 · 预览交互架构", Target: "s-rich"},
					},
				},
			}),
		},
	}
}

func labPreviewFileContent(relPath string) (string, bool) {
	switch relPath {
	case "apps/desktop/nativeui/transcript/user_markdown.go":
		var b strings.Builder
		b.WriteString("package transcript\n\nimport (\n\t\"strings\"\n\t\"github.com/minuque/piggy/apps/desktop/nativeui/kit\"\n)\n\n")
		for i := 1; i <= 16; i++ {
			b.WriteString("func helperStep() bool {\n\treturn true\n}\n\n")
		}
		b.WriteString("func (s *State) onLink(dest string) bool {\n")
		b.WriteString("\tif s.openPartLink(dest) {\n\t\treturn true\n\t}\n")
		b.WriteString("\tif strings.HasPrefix(dest, \"#\") {\n\t\treturn false\n\t}\n")
		b.WriteString("\tif target, ok := parseMarkdownLocalLink(dest, s.activeCwd()); ok {\n")
		b.WriteString("\t\treturn s.openFileTarget(target)\n\t}\n")
		b.WriteString("\ts.openExternal(dest)\n\treturn true\n}\n")
		return b.String(), true
	case "docs/data/usage.csv":
		return "日期,模型,输入 tokens,输出 tokens,会话数\n12-24,Claude Opus 5.6,1530900,120800,21\n12-25,Gemini Neon,402100,38900,7\n12-26,Claude Sonnet 5.6,966400,83300,26\n12-27,Gemini Helium,1107500,90100,15\n12-28,Claude Opus 5.6,1761200,143600,29\n", true
	case "docs/DESIGN.md":
		return "# Design System: piggy 原生工作台\n\n## 原则\n\n- 默认弹框预览，不挤占右侧面板。\n- 统一使用 `theme` token 与 `kit` 控件。\n", true
	default:
		return "", false
	}
}

func labPreviewGitDiff(relPath string) (oldText, newText string, ok bool) {
	if relPath != "apps/desktop/nativeui/transcript/user_markdown.go" {
		return "", "", false
	}
	var prefix strings.Builder
	prefix.WriteString("package transcript\n\nimport (\n\t\"strings\"\n\t\"github.com/minuque/piggy/apps/desktop/nativeui/kit\"\n)\n\n")
	for i := 1; i <= 12; i++ {
		prefix.WriteString("func (s *State) ensureReady() bool {\n\treturn s.hub != nil\n}\n\n")
	}
	var suffix strings.Builder
	for i := 1; i <= 12; i++ {
		suffix.WriteString("\nfunc (s *State) afterLink() {\n\ts.HoldPlace()\n}\n")
	}
	oldBody := "func (s *State) onLink(dest string) bool {\n\tif s.openPartLink(dest) {\n\t\treturn true\n\t}\n\tif strings.HasPrefix(dest, \"#\") || s.openExternal == nil {\n\t\treturn false\n\t}\n\ts.openExternal(dest)\n\treturn true\n}\n"
	newBody := "func (s *State) onLink(dest string) bool {\n\tif s.openPartLink(dest) {\n\t\treturn true\n\t}\n\tif strings.HasPrefix(dest, \"#\") {\n\t\treturn false\n\t}\n\tif target, ok := parseMarkdownLocalLink(dest, s.activeCwd()); ok {\n\t\treturn s.openFileTarget(target)\n\t}\n\ts.openExternal(dest)\n\treturn true\n}\n"
	return prefix.String() + oldBody + suffix.String(), prefix.String() + newBody + suffix.String(), true
}
