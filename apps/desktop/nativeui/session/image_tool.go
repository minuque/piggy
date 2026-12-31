package session

import (
	"cmp"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

const (
	imageExtPattern    = `(?:png|jpe?g|webp|gif|svg|bmp|tiff?)`
	audioExtPattern    = `(?:mp3|wav|m4a|aac|ogg|opus|flac)`
	videoExtPattern    = `(?:mp4|m4v|mov|webm|mkv|avi)`
	mediaExtPattern    = `(?:` + imageExtPattern + `|` + audioExtPattern + `|` + videoExtPattern + `)`
	codemodeImageModel = "models.generateImages"
	maxEscapeDepth     = 3
)

var (
	imageMakerRe      = regexp.MustCompile(`(?i)(?:^|__)generate_images?$`)
	videoMakerRe      = regexp.MustCompile(`(?i)(?:^|__)(?:generate|text_to|image_to)_video$`)
	speechMakerRe     = regexp.MustCompile(`(?i)(?:^|__)(?:text_to_speech|text_to_audio|speech_to_speech|generate_speech)$`)
	imagePollRe       = regexp.MustCompile(`(?i)(?:^|__)(?:generation_result|query_video_generation)$`)
	videoPollRe       = regexp.MustCompile(`(?i)(?:^|__)query_video_generation$`)
	audioFileRe       = regexp.MustCompile(`(?i)\.` + audioExtPattern + `$`)
	videoFileRe       = regexp.MustCompile(`(?i)\.` + videoExtPattern + `$`)
	savedBlockRe      = regexp.MustCompile(`saved to:\r?\n((?:- [^\r\n]*(?:\r?\n|$))+)`)
	savedLineRe       = regexp.MustCompile(`(?im)^- (.+?\.` + mediaExtPattern + `)(?:["'\s\\]|$)`)
	savedAsRe         = regexp.MustCompile(`(?i)(?:file|video|audio) saved as:[ \t]*([^\r\n]+?\.` + mediaExtPattern + `)(?:["'\s\\.]|$)`)
	pendingJobRe      = regexp.MustCompile(`(?s)The (\w+) is still being made.{0,600}?with id \\*"([^"\\]+)`)
	pendingVideoRe    = regexp.MustCompile(`(?i)video generation task (?:submitted|is still processing): Task ID: ([\w-]+)`)
	mediaFailureRe    = regexp.MustCompile(`(?i)^(?:failed to |video generation failed\b)`)
	codemodeImageRe   = regexp.MustCompile(`\[Image saved to ([^\]]+?)(?:\s+\([^)\r\n]*\))?\]`)
	imageURLRe        = regexp.MustCompile(`(?i)https?://\S+`)
	imageUNCRe        = regexp.MustCompile(`(^|[\s"'(=])(?:\\\\|//)\S+`)
	imagePathTokenRe  = regexp.MustCompile(`(?i)(?:[A-Za-z]:[\\/]|/|\.\.?[\\/]|[\w.-]+[\\/])[^\s"'` + "`" + `<>()[\]{},;*?]+\.` + mediaExtPattern + `\b`)
	referenceImagesRe = regexp.MustCompile(`(?i)reference_?images\\*["']?\s*:\s*\[([^\]]*)`)
	unescapeText      = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r", `\"`, `"`)
)

type MediaKind int

const (
	MediaImage MediaKind = iota
	MediaSpeech
	MediaVideo
)

func MediaKindOf(path string) MediaKind {
	switch {
	case audioFileRe.MatchString(path):
		return MediaSpeech
	case videoFileRe.MatchString(path):
		return MediaVideo
	}
	return MediaImage
}

func madeKind(tool string) (MediaKind, bool) {
	switch {
	case tool == codemodeImageModel, imageMakerRe.MatchString(tool):
		return MediaImage, true
	case speechMakerRe.MatchString(tool):
		return MediaSpeech, true
	case videoMakerRe.MatchString(tool):
		return MediaVideo, true
	}
	return MediaImage, false
}

func polledKind(tool, id string) MediaKind {
	if videoPollRe.MatchString(tool) || strings.HasPrefix(id, "vid_") {
		return MediaVideo
	}
	return MediaImage
}

type ImageJob struct {
	ID   string
	Kind MediaKind
}

type MediaFailure struct {
	Kind MediaKind
	Err  string
}

type ImageCall struct {
	Makes   []MediaKind
	Polls   []ImageJob
	Pending []ImageJob
	Files   []string
	Inline  bool
	Err     string
	Failed  []MediaFailure
}

type codemodeCall struct {
	Name   string `json:"name"`
	Args   string `json:"args"`
	Status string `json:"status"`
	Error  string `json:"error"`
}

func (e *ToolCallEntry) IsGeneratedImages() bool {
	return e != nil && e.ImageCall != nil
}

func codemodeCalls(details json.RawMessage) []codemodeCall {
	var payload struct {
		Calls []codemodeCall `json:"calls"`
	}
	_ = json.Unmarshal(details, &payload)
	return payload.Calls
}

func imagePathKey(raw string) string {
	key := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), `\`, "/"))
	for strings.Contains(key, "//") {
		key = strings.ReplaceAll(key, "//", "/")
	}
	return strings.TrimPrefix(key, "./")
}

func appendImagePath(paths []string, raw string) []string {
	path := strings.TrimSpace(raw)
	if path == "" || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") {
		return paths
	}
	for strings.Contains(path, `\\`) {
		path = strings.ReplaceAll(path, `\\`, `\`)
	}
	key := imagePathKey(path)
	if slices.ContainsFunc(paths, func(have string) bool { return imagePathKey(have) == key }) {
		return paths
	}
	return append(paths, path)
}

func codemodeImagePaths(output string) []string {
	var paths []string
	for _, m := range codemodeImageRe.FindAllStringSubmatch(output, -1) {
		paths = appendImagePath(paths, m[1])
	}
	return paths
}

func reportedImagePaths(output string) (paths []string, plain string, end int) {
	plain = output
	for range maxEscapeDepth {
		for _, m := range savedBlockRe.FindAllStringSubmatchIndex(plain, -1) {
			for _, line := range savedLineRe.FindAllStringSubmatch(plain[m[2]:m[3]], -1) {
				paths = appendImagePath(paths, line[1])
				end = m[1]
			}
		}
		for _, m := range savedAsRe.FindAllStringSubmatchIndex(plain, -1) {
			paths = appendImagePath(paths, plain[m[2]:m[3]])
			end = max(end, m[1])
		}
		next := unescapeText.Replace(plain)
		if len(paths) > 0 || next == plain {
			return paths, plain, end
		}
		plain = next
	}
	return nil, output, 0
}

func mentionedImagePaths(text string) []string {
	text = codemodeImageRe.ReplaceAllString(text, " ")
	text = imageURLRe.ReplaceAllString(text, " ")
	text = imageUNCRe.ReplaceAllString(text, "$1 ")
	var paths []string
	for _, match := range imagePathTokenRe.FindAllString(text, -1) {
		paths = appendImagePath(paths, match)
	}
	return paths
}

func referenceImagePaths(text string) []string {
	var paths []string
	for _, m := range referenceImagesRe.FindAllStringSubmatch(text, -1) {
		paths = append(paths, mentionedImagePaths(m[1])...)
	}
	return paths
}

func imageInputPaths(name, args string) []string {
	kind, makes := madeKind(name)
	if makes && kind == MediaImage {
		return referenceImagePaths(args)
	}
	inputs := mentionedImagePaths(args)
	if makes {
		inputs = slices.DeleteFunc(inputs, func(path string) bool { return MediaKindOf(path) == kind })
	}
	return inputs
}

func withoutImagePaths(paths, inputs []string) []string {
	return slices.DeleteFunc(paths, func(path string) bool {
		key := imagePathKey(path)
		return slices.ContainsFunc(inputs, func(input string) bool {
			in := imagePathKey(input)
			return key == in || strings.HasSuffix(key, "/"+in) || strings.HasSuffix(in, "/"+key)
		})
	})
}

func imagePollID(args string) string {
	var in struct {
		ID     string `json:"id"`
		TaskID string `json:"task_id"`
	}
	_ = json.Unmarshal([]byte(args), &in)
	return strings.TrimSpace(cmp.Or(in.ID, in.TaskID))
}

func pendingKind(noun string) MediaKind {
	switch strings.ToLower(noun) {
	case "video":
		return MediaVideo
	case "audio", "speech":
		return MediaSpeech
	}
	return MediaImage
}

func (c *ImageCall) readOutput(output string, inputs []string) {
	files, plain, savedEnd := reportedImagePaths(output)
	jobs := map[string]int{}
	pending := func(id string, kind MediaKind, end int) {
		if _, ok := jobs[id]; !ok {
			c.Pending = append(c.Pending, ImageJob{ID: id, Kind: kind})
		}
		jobs[id] = end
	}
	for _, m := range pendingJobRe.FindAllStringSubmatchIndex(plain, -1) {
		pending(plain[m[4]:m[5]], pendingKind(plain[m[2]:m[3]]), m[1])
	}
	for _, m := range pendingVideoRe.FindAllStringSubmatchIndex(plain, -1) {
		pending(plain[m[2]:m[3]], MediaVideo, m[1])
	}
	c.Pending = slices.DeleteFunc(c.Pending, func(job ImageJob) bool {
		attempts := 0
		if len(c.Makes) > 0 {
			attempts++
		}
		for _, poll := range c.Polls {
			if poll.ID == job.ID {
				attempts++
			}
		}
		return attempts > 1 && jobs[job.ID] < savedEnd
	})
	if len(files) == 0 && len(c.Pending) == 0 {
		files = withoutImagePaths(mentionedImagePaths(output), inputs)
	}
	c.Files = files
}

func imageFailure(entry *ToolCallEntry) string {
	subject, _ := ModelToolOf(entry)
	return cmp.Or(FirstLine(strings.TrimSpace(subject.ErrorMessage)), FirstLine(strings.TrimSpace(entry.Output)), entry.Target, entry.ToolName)
}

func builtinImageCall(entry *ToolCallEntry) *ImageCall {
	call := &ImageCall{Makes: []MediaKind{MediaImage}}
	switch {
	case entry.Running:
	case entry.ImageTotal() > 0:
		call.Inline = true
	case entry.IsError:
		call.Err = imageFailure(entry)
	}
	return call
}

func directImageCall(entry *ToolCallEntry) *ImageCall {
	call := &ImageCall{}
	kind, makes := madeKind(entry.ToolName)
	if makes {
		call.Makes = []MediaKind{kind}
	}
	if imagePollRe.MatchString(entry.ToolName) {
		if id := imagePollID(string(entry.Input)); id != "" {
			call.Polls = []ImageJob{{ID: id, Kind: polledKind(entry.ToolName, id)}}
		}
	}
	switch {
	case entry.Running:
	case entry.IsError:
		call.Err = imageFailure(entry)
	default:
		call.readOutput(entry.Output, imageInputPaths(entry.ToolName, string(entry.Input)))
		empty := len(call.Files) == 0 && len(call.Pending) == 0
		call.Inline = empty && len(entry.Images) > 0
		if text := strings.TrimSpace(entry.Output); empty && !call.Inline && mediaFailureRe.MatchString(text) {
			call.Err = FirstLine(text)
		}
		for _, path := range call.Files {
			if MediaKindOf(path) == MediaImage {
				entry.ImageFiles = appendImagePath(entry.ImageFiles, path)
			}
		}
	}
	return call
}

func codemodeImageCall(entry *ToolCallEntry) *ImageCall {
	call := &ImageCall{}
	inputs := referenceImagePaths(string(entry.Input))
	related, succeeded := false, false
	failure := ""
	var failed []MediaFailure
	made := map[MediaKind]bool{}
	for _, sub := range codemodeCalls(entry.Details) {
		kind, makes := madeKind(sub.Name)
		polls := imagePollRe.MatchString(sub.Name)
		inputs = append(inputs, imageInputPaths(sub.Name, sub.Args)...)
		if !makes && !polls {
			continue
		}
		related = true
		if makes && !slices.Contains(call.Makes, kind) {
			call.Makes = append(call.Makes, kind)
		}
		if id := imagePollID(sub.Args); polls && id != "" {
			call.Polls = append(call.Polls, ImageJob{ID: id, Kind: polledKind(sub.Name, id)})
		}
		succeeded = succeeded || sub.Status == "ok"
		made[kind] = made[kind] || makes && sub.Status == "ok"
		if sub.Status == "error" {
			reason := FirstLine(strings.TrimSpace(sub.Error))
			failure = cmp.Or(failure, reason)
			if makes && !slices.ContainsFunc(failed, func(f MediaFailure) bool { return f.Kind == kind }) {
				failed = append(failed, MediaFailure{Kind: kind, Err: reason})
			}
		}
	}
	if !related {
		return nil
	}
	if entry.Running {
		return call
	}
	if succeeded {
		call.readOutput(entry.Output, inputs)
		call.Inline = slices.Contains(call.Makes, MediaImage) && len(call.Files) == 0 && len(call.Pending) == 0 && len(entry.Images) > 0
	}
	call.Failed = slices.DeleteFunc(failed, func(f MediaFailure) bool { return made[f.Kind] })
	if len(call.Failed) == 0 && len(call.Files) == 0 && len(call.Pending) == 0 && !call.Inline {
		call.Err = failure
	}
	return call
}

func describeGeneratedImages(entry *ToolCallEntry) *ToolCallEntry {
	name := entry.ToolName
	switch {
	case name == "generate_images":
		entry.ImageCall = builtinImageCall(entry)
	case name == "codemode":
		entry.ImageFiles = codemodeImagePaths(entry.Output)
		entry.ImageCall = codemodeImageCall(entry)
	default:
		if _, makes := madeKind(name); makes || imagePollRe.MatchString(name) {
			entry.ImageCall = directImageCall(entry)
		}
	}
	return entry
}
