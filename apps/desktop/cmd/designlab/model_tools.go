package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func labCover(sky, hill string) gateway.ContentPart {
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 360" width="640" height="360"><rect width="640" height="360" fill="%s"/><circle cx="480" cy="110" r="44" fill="#f4d58d"/><path d="M0 280L180 150L330 270L450 190L640 300V360H0z" fill="%s"/></svg>`, sky, hill)
	return gateway.ContentPart{Type: "image", MimeType: "image/svg+xml", Data: "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))}
}

func labModelTools(at int64) ([]gateway.ContentPart, []gateway.TranscriptItem) {
	listCall, listRes := toolPair("c-models", "model_list", at, map[string]any{"type": "image"}, "openrouter (OpenRouter)\n- google/gemini-3-pro-image · Gemini 3 Pro Image · input: text, image · output: text, image", false)
	listRes.Details = json.RawMessage(`{"subject":{"type":"image","count":1}}`)
	drawCall, drawRes := toolPair("c-draw", "generate_images", at, map[string]any{"provider": "openrouter", "model": "google/gemini-3-pro-image", "prompt": "远山与落日，扁平插画，留白多一些", "aspectRatio": "16:9", "name": "cover"}, "stopReason: stop\nSaved images:\n- C:\\Users\\lab\\.piggy\\generated-images\\s-rich\\cover-1a2b3c4d.png · image/png · 640x360\n- C:\\Users\\lab\\.piggy\\generated-images\\s-rich\\cover-5e6f7a8b.png · image/png · 640x360", false)
	drawRes.Content = append(drawRes.Content, labCover("#27324f", "#6e79d6"), labCover("#e9d9c8", "#7f9c8b"))
	drawRes.Details = json.RawMessage(`{"subject":{"provider":"openrouter","model":"google/gemini-3-pro-image","stopReason":"stop","images":[{"path":"C:\\Users\\lab\\.piggy\\generated-images\\s-rich\\cover-1a2b3c4d.png","mimeType":"image/png"},{"path":"C:\\Users\\lab\\.piggy\\generated-images\\s-rich\\cover-5e6f7a8b.png","mimeType":"image/png"}]}}`)
	failCall, failRes := toolPair("c-draw-fail", "generate_images", at, map[string]any{"provider": "openrouter", "model": "google/gemini-3-pro-image", "prompt": "同一构图，换成 4K"}, "stopReason: error\nerrorMessage: 429 rate limited\nNo images.", false)
	failRes.Details = json.RawMessage(`{"subject":{"provider":"openrouter","model":"google/gemini-3-pro-image","stopReason":"error","errorMessage":"429 rate limited","images":[]}}`)
	judgeCall, judgeRes := toolPair("c-judge", "classify", at, map[string]any{"provider": "typesafe", "model": "system-one", "state": map[string]string{"feedback": "导出按钮点了没反应"}, "questions": map[string]any{"kind": map[string]any{"type": "choice", "instructions": "反馈属于哪一类", "criteria": map[string]string{"bug": "功能不正常", "idea": "新想法"}}}}, "stopReason: stop\n{\n  \"kind\": {\n    \"type\": \"choice\",\n    \"choice\": \"bug\",\n    \"probabilities\": { \"bug\": 0.97, \"idea\": 0.03 },\n    \"confidence\": 0.94\n  }\n}", false)
	judgeRes.Details = json.RawMessage(`{"subject":{"provider":"typesafe","model":"system-one","stopReason":"stop","count":1}}`)
	return []gateway.ContentPart{listCall, drawCall, failCall, judgeCall}, []gateway.TranscriptItem{listRes, drawRes, failRes, judgeRes}
}
