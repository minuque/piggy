package session

import (
	"encoding/json"
	"path/filepath"
	"regexp"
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
	imagePollNameRe       = regexp.MustCompile(`(?i)(?:^|__|/|-)generation_result$`)
	videoGeneratorNameRe  = regexp.MustCompile(`(?i)(?:^|__|/|-)generate_video$`)
	screenshotNameRe      = regexp.MustCompile(`(?i)(?:^|__|/|-)take_screenshot$`)
	codemodeImageCallRe   = regexp.MustCompile(`(?i)\b(?:[\w-]+__)?(?:generate_images?|generation_result)\s*\(`)
	codemodeShotCallRe    = regexp.MustCompile(`(?i)\b(?:[\w-]+__)?take_screenshot\s*\(`)
	codemodeEmitImageRe   = regexp.MustCompile(`(?:^|[^\w.$]|\\[nrt])image\s*\(`)
	codemodeGenImgCallRe  = regexp.MustCompile(`(?i)\b(?:[\w-]+__)?generate_images?\s*\(`)
	codemodePollCallRe    = regexp.MustCompile(`(?i)\b(?:[\w-]+__)?generation_result\s*\(`)
	codemodeVideoCallRe   = regexp.MustCompile(`(?i)\b(?:[\w-]+__)?generate_video\s*\(`)
	codemodePollIDRe      = regexp.MustCompile(`(?i)\b(?:[\w-]+__)?generation_result\s*\(\s*(?:\{[^}]*["']?id["']?\s*:\s*)?["']([^"'\s,}]+)["']`)
	outputJobIDRe         = regexp.MustCompile(`(?i)\b(?:generation|job|task)?_?id\s*(?:[:=]\s*["'` + "`" + `]?|\s+["'` + "`" + `])([a-zA-Z0-9][a-zA-Z0-9._:-]{2,127})["'` + "`" + `]?`)
	videoArtifactExtRe    = regexp.MustCompile(`(?i)\.(?:mp4|webm|mov|mkv|avi)\b`)
	outputErrorJSONRe     = regexp.MustCompile(`(?i)"isError"\s*:\s*true\b`)
	outputErrorPrefixRe   = regexp.MustCompile(`(?i)(?:^|[\r\n"]|\btext"\s*:\s*")\s*(?:script\s+)?(?:error|access denied|permission denied|enoent|failed to)\s*:`)
	imageSavedRe          = regexp.MustCompile(`\[Image saved to ([^\]]+?)(?:\s+\([^)\r\n]*\))?\]`)
	imageURLRe            = regexp.MustCompile(`(?i)https?://\S+`)
	imageUNCRe            = regexp.MustCompile(`(?:\\\\|//)\S+`)
	imagePathTokenRe      = regexp.MustCompile(`(?i)(?:[A-Za-z]:[\\/]|/|\.\.?[\\/]|[\w.-]+[\\/])[^\s"'` + "`" + `<>()[\]{},;*?]+\.(?:png|jpe?g|webp|gif|svg|bmp|tiff?)\b`)
	blockedArtifactScheme = regexp.MustCompile(`(?i)^(?:https?|data|javascript):`)
)

type ImageGenRole int

const (
	ImageGenNone ImageGenRole = iota
	ImageGenSync
	ImageGenAsync
	ImageGenPoll
)

func IsImageGeneratorTool(name string) bool {
	return imageGeneratorNameRe.MatchString(strings.TrimSpace(name))
}

func IsImagePollTool(name string) bool {
	return imagePollNameRe.MatchString(strings.TrimSpace(name))
}

func IsVideoGeneratorTool(name string) bool {
	return videoGeneratorNameRe.MatchString(strings.TrimSpace(name))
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

func (e *ToolCallEntry) IsVideoGenerator() bool {
	if e == nil {
		return false
	}
	name := strings.ToLower(strings.TrimSpace(e.ToolName))
	if IsVideoGeneratorTool(name) {
		return true
	}
	if name == "codemode" {
		for _, call := range codemodeSubcalls(e.Details) {
			if IsVideoGeneratorTool(call.Name) {
				return true
			}
		}
		if code := codemodeScript(e.Input); code != "" && codemodeVideoCallRe.MatchString(code) && !codemodeGenImgCallRe.MatchString(code) {
			return true
		}
	}
	return false
}

func (e *ToolCallEntry) ImageGenRole() ImageGenRole {
	if e == nil || !e.IsGeneratedImages() {
		return ImageGenNone
	}
	name := strings.ToLower(strings.TrimSpace(e.ToolName))
	if name == "generate_images" {
		return ImageGenSync
	}
	if IsImagePollTool(name) {
		return ImageGenPoll
	}
	if IsImageGeneratorTool(name) {
		return ImageGenAsync
	}
	if name == "codemode" {
		hasGen, hasPoll := false, false
		for _, call := range codemodeSubcalls(e.Details) {
			if IsImagePollTool(call.Name) {
				hasPoll = true
			} else if IsImageGeneratorTool(call.Name) {
				hasGen = true
			}
		}
		if !hasGen && !hasPoll {
			if code := codemodeScript(e.Input); code != "" {
				hasGen = codemodeGenImgCallRe.MatchString(code)
				hasPoll = codemodePollCallRe.MatchString(code)
			}
		}
		if hasGen {
			return ImageGenAsync
		}
		if hasPoll {
			return ImageGenPoll
		}
	}
	return ImageGenSync
}

func (e *ToolCallEntry) HasVideoArtifact() bool {
	if e == nil || e.Output == "" {
		return false
	}
	return videoArtifactExtRe.MatchString(e.Output)
}

func extractJSONJobID(raw []byte) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || !strings.HasPrefix(trimmed, "{") {
		return ""
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(trimmed), &root); err != nil {
		return ""
	}
	for _, key := range []string{"id", "generationId", "generation_id", "jobId", "job_id", "taskId", "task_id"} {
		if s, ok := root[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func extractOutputJobID(output string, details json.RawMessage) string {
	if id := extractJSONJobID(details); id != "" {
		return id
	}
	if id := extractJSONJobID([]byte(output)); id != "" {
		return id
	}
	if m := outputJobIDRe.FindStringSubmatch(output); len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func (e *ToolCallEntry) GenerationJobID() string {
	if e == nil {
		return ""
	}
	name := strings.ToLower(strings.TrimSpace(e.ToolName))
	if IsImagePollTool(name) {
		if id, ok := e.Args()["id"].(string); ok && strings.TrimSpace(id) != "" {
			return strings.TrimSpace(id)
		}
	}
	if name == "codemode" {
		if code := codemodeScript(e.Input); code != "" {
			if m := codemodePollIDRe.FindStringSubmatch(code); len(m) >= 2 {
				return strings.TrimSpace(m[1])
			}
		}
	}
	return extractOutputJobID(e.Output, e.Details)
}

func codemodeScript(input json.RawMessage) string {
	if len(input) == 0 {
		return ""
	}
	if m := parseJSONObject(input); m != nil {
		if code := stringField(m, "code", "script"); code != "" {
			return code
		}
	}
	return string(input)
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

func normalizeImagePathKey(raw string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), `\`, "/"))
}

func appendUniqueImagePath(dst []string, raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if isBlockedImageArtifactPath(trimmed) || !hasImageArtifactExt(trimmed) {
		return dst
	}
	for strings.Contains(trimmed, `\\`) {
		trimmed = strings.ReplaceAll(trimmed, `\\`, `\`)
	}
	key := normalizeImagePathKey(trimmed)
	for _, existing := range dst {
		if normalizeImagePathKey(existing) == key {
			return dst
		}
	}
	return append(dst, trimmed)
}

func outputLooksLikeError(output string) bool {
	if output == "" {
		return false
	}
	return outputErrorJSONRe.MatchString(output) || outputErrorPrefixRe.MatchString(output)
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

func codemodeEmitsScreenshot(input json.RawMessage) bool {
	code := codemodeScript(input)
	return codemodeShotCallRe.MatchString(code) && codemodeEmitImageRe.MatchString(code)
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

	entry.ScreenshotImage = name == "codemode" && !hasGenCall && codemodeEmitsScreenshot(entry.Input)

	detailPaths := collectDetailImagePaths(entry.Details)
	savedPaths := collectSavedImagePaths(entry.Output)
	for _, p := range detailPaths {
		entry.ImageFiles = appendUniqueImagePath(entry.ImageFiles, p)
	}
	for _, p := range savedPaths {
		entry.ImageFiles = appendUniqueImagePath(entry.ImageFiles, p)
	}
	if (hasGenCall || hasShotCall) && !entry.IsError && !outputLooksLikeError(entry.Output) {
		for _, p := range collectTextImagePaths(entry.Output) {
			entry.ImageFiles = appendUniqueImagePath(entry.ImageFiles, p)
		}
	}

	hasSavedOrDetail := len(detailPaths) > 0 || len(savedPaths) > 0
	if hasGenCall || (entry.Running && entry.ScreenshotImage) || (!entry.Running && entry.ImageTotal() > 0 && (hasShotCall || hasSavedOrDetail)) {
		entry.GeneratedImages = true
	}
	return entry
}
