package session

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	imageToolReadOnly = map[string]bool{
		"read":       true,
		"read_file":  true,
		"grep":       true,
		"find":       true,
		"ls":         true,
		"board_read": true,
		"board_view": true,
	}
	imageExtSet = map[string]bool{
		".png":  true,
		".jpg":  true,
		".jpeg": true,
		".webp": true,
		".gif":  true,
		".svg":  true,
		".bmp":  true,
		".tif":  true,
		".tiff": true,
	}
	imageGeneratorNameRe  = regexp.MustCompile(`(?i)(?:^|__|/|-)(?:generate_images?|generation_result)$`)
	screenshotNameRe      = regexp.MustCompile(`(?i)(?:^|__|/|-)take_screenshot$`)
	codemodeImageCallRe   = regexp.MustCompile(`(?i)\b(?:[\w-]+__)?(?:generate_images?|generation_result|take_screenshot)\s*\(`)
	imageSavedRe          = regexp.MustCompile(`\[Image saved to ([^\]]+?)(?:\s+\([^)\r\n]*\))?\]`)
	imageURLRe            = regexp.MustCompile(`(?i)https?://\S+`)
	imageUNCRe            = regexp.MustCompile(`(?:\\\\|//)\S+`)
	imagePathTokenRe      = regexp.MustCompile(`(?i)(?:[A-Za-z]:[\\/]|/|\.\.?[\\/]|[\w.-]+[\\/])[^\s"'` + "`" + `<>()[\]{},;*?]+\.(?:png|jpe?g|webp|gif|svg|bmp|tiff?)\b`)
	blockedArtifactScheme = regexp.MustCompile(`(?i)^(?:https?|data|javascript):`)
)

func IsImageGeneratorTool(name string) bool {
	return imageGeneratorNameRe.MatchString(strings.TrimSpace(name))
}

func IsScreenshotTool(name string) bool {
	return screenshotNameRe.MatchString(strings.TrimSpace(name))
}

func (e *ToolCallEntry) IsGeneratedImages() bool {
	if e == nil {
		return false
	}
	return e.GeneratedImages || IsImageGeneratorTool(e.ToolName)
}

func isBlockedImageArtifactPath(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return true
	}
	if blockedArtifactScheme.MatchString(trimmed) {
		return true
	}
	return strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, "//")
}

func hasImageArtifactExt(raw string) bool {
	return imageExtSet[strings.ToLower(filepath.Ext(strings.TrimSpace(raw)))]
}

func appendUniqueImagePath(dst []string, raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if isBlockedImageArtifactPath(trimmed) || !hasImageArtifactExt(trimmed) {
		return dst
	}
	if slices.Contains(dst, trimmed) {
		return dst
	}
	return append(dst, trimmed)
}

func collectDetailImagePaths(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil || len(root) == 0 {
		return nil
	}
	var lists []any
	if subj, ok := root["subject"].(map[string]any); ok {
		if imgs, ok := subj["images"]; ok {
			lists = append(lists, imgs)
		}
	}
	if imgs, ok := root["images"]; ok {
		lists = append(lists, imgs)
	}
	var out []string
	for _, list := range lists {
		items, ok := list.([]any)
		if !ok {
			continue
		}
		for _, item := range items {
			switch v := item.(type) {
			case string:
				out = appendUniqueImagePath(out, v)
			case map[string]any:
				for _, key := range []string{"path", "filePath", "file_path"} {
					if s, ok := v[key].(string); ok && strings.TrimSpace(s) != "" {
						out = appendUniqueImagePath(out, s)
						break
					}
				}
			}
		}
	}
	return out
}

func collectSavedImagePaths(text string) []string {
	if text == "" {
		return nil
	}
	var out []string
	for _, m := range imageSavedRe.FindAllStringSubmatch(text, -1) {
		if len(m) >= 2 {
			out = appendUniqueImagePath(out, m[1])
		}
	}
	return out
}

func collectTextImagePaths(text string) []string {
	if text == "" {
		return nil
	}
	cleaned := imageURLRe.ReplaceAllString(text, " ")
	cleaned = imageUNCRe.ReplaceAllString(cleaned, " ")
	var out []string
	for _, match := range imagePathTokenRe.FindAllString(cleaned, -1) {
		out = appendUniqueImagePath(out, match)
	}
	return out
}

type codemodeCallInfo struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func codemodeSubcalls(details json.RawMessage) []codemodeCallInfo {
	if len(details) == 0 {
		return nil
	}
	var payload struct {
		Calls       []codemodeCallInfo `json:"calls"`
		NestedCalls *struct {
			Calls []codemodeCallInfo `json:"calls"`
		} `json:"nestedCalls"`
	}
	if err := json.Unmarshal(details, &payload); err != nil {
		return nil
	}
	if len(payload.Calls) > 0 {
		return payload.Calls
	}
	if payload.NestedCalls != nil {
		return payload.NestedCalls.Calls
	}
	return nil
}

func codemodeInputCallsImageProducer(input json.RawMessage) bool {
	if len(input) == 0 {
		return false
	}
	if m := parseJSONObject(input); m != nil {
		if code := stringField(m, "code", "script"); code != "" {
			return codemodeImageCallRe.MatchString(code)
		}
	}
	return codemodeImageCallRe.Match(input)
}

func describeGeneratedImages(entry *ToolCallEntry) *ToolCallEntry {
	if entry == nil {
		return nil
	}
	name := strings.ToLower(strings.TrimSpace(entry.ToolName))
	if imageToolReadOnly[name] {
		return entry
	}
	if name == "generate_images" {
		entry.GeneratedImages = true
		for _, p := range collectSavedImagePaths(entry.Output) {
			entry.ImageFiles = appendUniqueImagePath(entry.ImageFiles, p)
		}
		return entry
	}

	isGen := IsImageGeneratorTool(name)
	isShot := IsScreenshotTool(name)
	hasGenCall := isGen
	hasShotCall := isShot

	if name == "codemode" {
		calls := codemodeSubcalls(entry.Details)
		for _, call := range calls {
			if call.Status != "" && call.Status != "ok" && !entry.Running {
				if IsImageGeneratorTool(call.Name) {
					hasGenCall = true
				}
				continue
			}
			if IsImageGeneratorTool(call.Name) {
				hasGenCall = true
			}
			if IsScreenshotTool(call.Name) {
				hasShotCall = true
			}
		}
		if entry.Running && !hasGenCall && !hasShotCall && codemodeInputCallsImageProducer(entry.Input) {
			hasGenCall = true
		}
	}

	detailPaths := collectDetailImagePaths(entry.Details)
	savedPaths := collectSavedImagePaths(entry.Output)
	for _, p := range detailPaths {
		entry.ImageFiles = appendUniqueImagePath(entry.ImageFiles, p)
	}
	for _, p := range savedPaths {
		entry.ImageFiles = appendUniqueImagePath(entry.ImageFiles, p)
	}
	if hasGenCall || hasShotCall {
		for _, p := range collectTextImagePaths(entry.Output) {
			entry.ImageFiles = appendUniqueImagePath(entry.ImageFiles, p)
		}
	}

	hasSavedOrDetail := len(detailPaths) > 0 || len(savedPaths) > 0
	if hasGenCall || (entry.Running && hasShotCall) || (!entry.Running && entry.ImageTotal() > 0 && (hasShotCall || hasSavedOrDetail)) {
		entry.GeneratedImages = true
	}
	return entry
}
