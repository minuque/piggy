package workspace

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const maxLocalFileBytes int64 = 1 << 20

type fileGutterHover struct {
	line   int
	top    float32
	height float32
}

type FileViewerState struct {
	Path          *ui.Signal[string]
	DisplayPath   *ui.Signal[string]
	IsOutside     *ui.Signal[bool]
	IsAttachment  *ui.Signal[bool]
	Loading       *ui.Signal[bool]
	Error         *ui.Signal[string]
	Content       *ui.Signal[string]
	Size          *ui.Signal[int64]
	Binary        *ui.Signal[bool]
	TooLarge      *ui.Signal[bool]
	HasData       *ui.Signal[bool]
	SourceMode    *ui.Signal[bool]
	TargetLine    *ui.Signal[int]
	TargetEndLine *ui.Signal[int]
	ImageSrc      *ui.Signal[ui.ImageSource]
	ImageMeta     *ui.Signal[kit.PreviewImageMeta]
	Media         *kit.MediaStage
	MediaPath     *ui.Signal[string]

	selected    *ui.Signal[fileSelection]
	gutterHover *ui.Signal[fileGutterHover]
	noteOpen    *ui.Signal[bool]
	noteText    *ui.Signal[string]
	noteLine    *ui.Signal[int]
	noteAt      *ui.Signal[ui.Point]
	findOpen    *ui.Signal[bool]
	findClose   func()
	lastClickPt ui.Point

	mu               sync.Mutex
	ed               *editor.State
	edSig            string
	svgKey           string
	svgDoc           *ui.SVG
	svgErr           error
	mermaidCache     *kit.MermaidCache
	seq              uint64
	scrollSeq        uint64
	appliedScrollSeq uint64
	lastCwd          string
	readLocal        func(string) (*gateway.FileTextResponse, string, error)
	readImage        func(string) (*ui.Bitmap, kit.PreviewImageMeta, string, error)
	runUI            func(func())
}

func NewFileViewerState() *FileViewerState {
	return &FileViewerState{
		Path:          ui.NewSignal(""),
		DisplayPath:   ui.NewSignal(""),
		IsOutside:     ui.NewSignal(false),
		IsAttachment:  ui.NewSignal(false),
		Loading:       ui.NewSignal(false),
		Error:         ui.NewSignal(""),
		Content:       ui.NewSignal(""),
		Size:          ui.NewSignal(int64(0)),
		Binary:        ui.NewSignal(false),
		TooLarge:      ui.NewSignal(false),
		HasData:       ui.NewSignal(false),
		SourceMode:    ui.NewSignal(false),
		TargetLine:    ui.NewSignal(0),
		TargetEndLine: ui.NewSignal(0),
		ImageSrc:      ui.NewSignal[ui.ImageSource](nil),
		ImageMeta:     ui.NewSignal(kit.PreviewImageMeta{}),
		Media:         kit.NewMediaStage(),
		MediaPath:     ui.NewSignal(""),
		mermaidCache:  kit.NewMermaidCache(8),
		selected:      ui.NewSignal(fileSelection{}),
		gutterHover:   ui.NewSignal(fileGutterHover{line: -1}),
		noteOpen:      ui.NewSignal(false),
		noteText:      ui.NewSignal(""),
		noteLine:      ui.NewSignal(-1),
		noteAt:        ui.NewSignal(ui.Point{}),
		findOpen:      ui.NewSignal(false),
	}
}

func (v *FileViewerState) Clear() {
	v.mu.Lock()
	v.seq++
	v.scrollSeq++
	v.appliedScrollSeq = 0
	v.ed = nil
	v.edSig = ""
	v.svgKey = ""
	v.svgDoc = nil
	v.svgErr = nil
	v.lastCwd = ""
	v.mu.Unlock()

	v.Path.Set("")
	v.DisplayPath.Set("")
	v.IsOutside.Set(false)
	v.IsAttachment.Set(false)
	v.Loading.Set(false)
	v.Error.Set("")
	v.Content.Set("")
	v.Size.Set(0)
	v.Binary.Set(false)
	v.TooLarge.Set(false)
	v.HasData.Set(false)
	v.SourceMode.Set(false)
	v.TargetLine.Set(0)
	v.TargetEndLine.Set(0)
	v.ImageSrc.Set(nil)
	v.ImageMeta.Set(kit.PreviewImageMeta{})
	v.selected.Set(fileSelection{})
	v.gutterHover.Set(fileGutterHover{line: -1})
	v.noteOpen.Set(false)
	v.noteText.Set("")
	v.noteLine.Set(-1)
	v.findOpen.Set(false)
	v.findClose = nil
}

func (v *FileViewerState) SetResponse(resp *gateway.FileTextResponse) {
	if resp == nil {
		v.Content.Set("")
		v.Size.Set(0)
		v.Binary.Set(false)
		v.TooLarge.Set(false)
		v.HasData.Set(false)
		return
	}
	v.Error.Set("")
	v.Content.Set(resp.Content)
	v.Size.Set(resp.Size)
	v.Binary.Set(resp.Binary)
	v.TooLarge.Set(resp.TooLarge)
	v.HasData.Set(true)
}

func (v *FileViewerState) SetText(content string) {
	v.SetResponse(&gateway.FileTextResponse{
		Content: content,
		Size:    int64(len(content)),
	})
}

func (v *FileViewerState) CurrentEditor() *editor.State {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.ed
}

func (v *FileViewerState) dispatch(hub *session.Hub, fn func()) {
	if hub != nil {
		hub.RunUI(fn)
		return
	}
	v.mu.Lock()
	run := v.runUI
	v.mu.Unlock()
	if run != nil {
		run(fn)
		return
	}
	fn()
}

func (v *FileViewerState) localReader() func(string) (*gateway.FileTextResponse, string, error) {
	v.mu.Lock()
	fn := v.readLocal
	v.mu.Unlock()
	if fn != nil {
		return fn
	}
	return readLocalFileText
}

type resolvedFileTarget struct {
	target    string
	display   string
	isOutside bool
	blocked   bool
}

func isAbsoluteLikePath(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	if filepath.IsAbs(s) || strings.HasPrefix(s, "/") || strings.HasPrefix(s, `\`) {
		return true
	}
	if len(s) >= 2 &&
		(s[0] >= 'a' && s[0] <= 'z' || s[0] >= 'A' && s[0] <= 'Z') &&
		s[1] == ':' {
		return true
	}
	return false
}

func resolveFileTarget(cwd, rawPath string) resolvedFileTarget {
	trimmed := strings.TrimSpace(rawPath)
	if trimmed == "" {
		return resolvedFileTarget{}
	}
	if kit.IsBlockedLocalPath(trimmed) {
		return resolvedFileTarget{display: trimmed, isOutside: true, blocked: true}
	}
	cwd = strings.TrimSpace(cwd)
	isFileScheme := len(trimmed) >= 5 && strings.EqualFold(trimmed[:5], "file:")
	isHome := trimmed == "~" || strings.HasPrefix(trimmed, "~/") || strings.HasPrefix(trimmed, `~\`)
	if isFileScheme || isHome || isAbsoluteLikePath(trimmed) {
		norm, ok := kit.NormalizeLocalPath(trimmed)
		if !ok {
			return resolvedFileTarget{display: trimmed, isOutside: true, blocked: true}
		}
		if cwd != "" {
			if relSlash, ok := kit.RelPathWithin(norm, cwd); ok && relSlash != "." && relSlash != "" {
				return resolvedFileTarget{target: relSlash, display: relSlash}
			}
		}
		slashed := strings.ReplaceAll(strings.TrimSpace(rawPath), "\\", "/")
		if root := strings.TrimSuffix(strings.ReplaceAll(cwd, "\\", "/"), "/") + "/"; cwd != "" && len(root) > 1 &&
			len(slashed) > len(root) && strings.EqualFold(slashed[:len(root)], root) {
			rel := slashed[len(root):]
			return resolvedFileTarget{target: rel, display: rel}
		}
		return resolvedFileTarget{target: norm, display: norm, isOutside: true}
	}
	if cwd == "" {
		return resolvedFileTarget{display: trimmed, isOutside: true, blocked: true}
	}
	rel := strings.TrimPrefix(strings.ReplaceAll(trimmed, "\\", "/"), "./")
	if root := strings.TrimSuffix(strings.ReplaceAll(cwd, "\\", "/"), "/") + "/"; len(root) > 1 &&
		len(rel) > len(root) && strings.EqualFold(rel[:len(root)], root) {
		rel = rel[len(root):]
	}
	if rel == "" {
		return resolvedFileTarget{}
	}
	return resolvedFileTarget{target: rel, display: rel}
}

func readLocalFileText(rawPath string) (*gateway.FileTextResponse, string, error) {
	norm, ok := kit.NormalizeLocalPath(rawPath)
	if !ok {
		return nil, "", errors.New(locales.WorkspaceFileLocalPathUnsafe())
	}
	info, err := os.Stat(norm)
	if err != nil {
		return nil, norm, err
	}
	if info.IsDir() {
		return nil, norm, errors.New(locales.EmptyFileReadFailedDesc())
	}
	if info.Size() > maxLocalFileBytes {
		return &gateway.FileTextResponse{Size: info.Size(), TooLarge: true}, norm, nil
	}
	f, err := os.Open(norm)
	if err != nil {
		return nil, norm, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxLocalFileBytes+1))
	if err != nil {
		return nil, norm, err
	}
	if int64(len(data)) > maxLocalFileBytes {
		return &gateway.FileTextResponse{Size: info.Size(), TooLarge: true}, norm, nil
	}
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return &gateway.FileTextResponse{Size: info.Size(), Binary: true}, norm, nil
	}
	return &gateway.FileTextResponse{Content: string(data), Size: info.Size()}, norm, nil
}

func (v *FileViewerState) Open(hub *session.Hub, cwd, rawPath string, line, endLine int) {
	v.OpenWithResolved(hub, cwd, rawPath, line, endLine, nil)
}

func (v *FileViewerState) RevealLine(line, endLine int) {
	if endLine > 0 && endLine < line {
		endLine = line
	}
	v.TargetLine.Set(line)
	v.TargetEndLine.Set(endLine)
	if line > 0 {
		v.SourceMode.Set(true)
	}
	v.mu.Lock()
	v.scrollSeq++
	ed := v.ed
	v.mu.Unlock()
	if ed != nil {
		v.applyTargetLine(ed)
	}
}

func (v *FileViewerState) DismissOverlay() bool {
	if v.noteOpen.Peek() {
		v.noteOpen.Set(false)
		v.noteText.Set("")
		return true
	}
	if v.findOpen.Peek() && v.findClose != nil {
		closeFn := v.findClose
		closeFn()
		return true
	}
	return false
}

func (v *FileViewerState) OpenWithResolved(hub *session.Hub, cwd, rawPath string, line, endLine int, onResolved func(from, to string)) {
	v.openWithResolvedMode(hub, cwd, rawPath, line, endLine, line > 0, false, onResolved)
}

func (v *FileViewerState) openWithResolvedMode(hub *session.Hub, cwd, rawPath string, line, endLine int, sourceMode, isAttachment bool, onResolved func(from, to string)) {
	resolved := resolveFileTarget(cwd, rawPath)
	if resolved.display == "" {
		return
	}
	if endLine > 0 && endLine < line {
		endLine = line
	}
	v.mu.Lock()
	v.seq++
	v.scrollSeq++
	seq := v.seq
	v.ed = nil
	v.edSig = ""
	v.svgKey = ""
	v.svgDoc = nil
	v.svgErr = nil
	v.lastCwd = cwd
	v.mu.Unlock()

	kind := classifyFilePreview(resolved.display)
	v.noteOpen.Set(false)
	v.noteText.Set("")
	v.noteLine.Set(-1)
	v.findOpen.Set(false)
	v.findClose = nil
	v.selected.Set(fileSelection{})
	v.gutterHover.Set(fileGutterHover{line: -1})
	v.Path.Set(resolved.target)
	v.DisplayPath.Set(resolved.display)
	v.IsOutside.Set(resolved.isOutside)
	v.IsAttachment.Set(isAttachment)
	v.TargetLine.Set(line)
	v.TargetEndLine.Set(endLine)
	v.SourceMode.Set(sourceMode || line > 0)
	v.ImageSrc.Set(nil)
	v.ImageMeta.Set(kit.PreviewImageMeta{})
	v.SetResponse(nil)

	if resolved.blocked {
		v.Loading.Set(false)
		v.Error.Set(locales.WorkspaceFileLocalPathUnsafe())
		return
	}
	v.Error.Set("")

	if kind == PreviewKindImage || kind == PreviewKindAudio || kind == PreviewKindVideo {
		diskPath := resolved.target
		if !resolved.isOutside {
			if strings.TrimSpace(cwd) == "" {
				v.Loading.Set(false)
				return
			}
			diskPath = filepath.Join(cwd, filepath.FromSlash(resolved.target))
		}
		if kind != PreviewKindImage {
			v.MediaPath.Set(diskPath)
			v.Loading.Set(false)
			v.HasData.Set(true)
			return
		}
		v.Loading.Set(true)
		reader := v.imageReader()
		go func() {
			bmp, meta, norm, err := reader(diskPath)
			v.dispatch(hub, func() {
				v.mu.Lock()
				stale := seq != v.seq || cwd != v.lastCwd
				v.mu.Unlock()
				if stale {
					return
				}
				v.Loading.Set(false)
				if resolved.isOutside && norm != "" {
					v.Path.Set(norm)
					v.DisplayPath.Set(norm)
				}
				if err != nil {
					v.ImageSrc.Set(nil)
					v.ImageMeta.Set(kit.PreviewImageMeta{})
					v.SetResponse(nil)
					v.Error.Set(err.Error())
					return
				}
				v.Error.Set("")
				v.ImageSrc.Set(bmp)
				v.ImageMeta.Set(meta)
				v.Size.Set(meta.Size)
				v.Binary.Set(false)
				v.TooLarge.Set(false)
				v.HasData.Set(true)
			})
		}()
		return
	}

	if resolved.isOutside {
		v.Loading.Set(true)
		reader := v.localReader()
		target := resolved.target
		go func() {
			resp, norm, err := reader(target)
			v.dispatch(hub, func() {
				v.mu.Lock()
				stale := seq != v.seq
				v.mu.Unlock()
				if stale {
					return
				}
				v.Loading.Set(false)
				if norm != "" {
					v.Path.Set(norm)
					v.DisplayPath.Set(norm)
				}
				if err != nil {
					v.SetResponse(nil)
					v.Error.Set(err.Error())
					return
				}
				v.SetResponse(resp)
			})
		}()
		return
	}

	if hub == nil || hub.Client == nil || cwd == "" {
		v.Loading.Set(false)
		return
	}
	v.Loading.Set(true)
	relPath := resolved.target
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		resp, err := hub.Client.ReadFileText(ctx, cwd, relPath)
		if err == nil && resp != nil && resp.Binary && resp.Content == "" && kind == PreviewKindSVG {
			diskPath := filepath.Join(cwd, filepath.FromSlash(relPath))
			if localResp, _, localErr := readLocalFileText(diskPath); localErr == nil && localResp != nil && localResp.Content != "" {
				resp = localResp
			}
		}
		matched := ""
		if httpErr := (*gateway.HTTPError)(nil); errors.As(err, &httpErr) && httpErr.Status == http.StatusNotFound {
			if entries, searchErr := hub.Client.SearchFiles(ctx, cwd, relPath); searchErr == nil {
				matched = uniqueSuffixMatch(entries, relPath)
			}
		}
		v.dispatch(hub, func() {
			v.mu.Lock()
			stale := seq != v.seq || cwd != v.lastCwd
			v.mu.Unlock()
			if stale {
				return
			}
			if matched != "" {
				if onResolved != nil {
					onResolved(relPath, matched)
					return
				}
				v.OpenWithResolved(hub, cwd, matched, line, endLine, nil)
				return
			}
			v.Loading.Set(false)
			if err != nil {
				v.SetResponse(nil)
				v.Error.Set(err.Error())
				return
			}
			v.SetResponse(resp)
		})
	}()
}

func (v *FileViewerState) applyTargetLine(ed *editor.State) {
	line := v.TargetLine.Peek()
	endLine := v.TargetEndLine.Peek()
	maxLine := ed.Buffer.LineCount()
	if line > 0 && line <= maxLine {
		end := endLine
		if end < line {
			end = line
		}
		if end > maxLine {
			end = maxLine
		}
		want := []editor.LineBackground{{First: line - 1, Last: end - 1, Color: theme.AccentSubtle}}
		changed := len(ed.LineBackgrounds) != 1 || ed.LineBackgrounds[0] != want[0]
		ed.LineBackgrounds = want
		if changed {
			ed.Refresh()
		}
	} else if len(ed.LineBackgrounds) > 0 {
		ed.LineBackgrounds = nil
		ed.Refresh()
	}
	v.mu.Lock()
	needScroll := v.appliedScrollSeq != v.scrollSeq
	if needScroll {
		v.appliedScrollSeq = v.scrollSeq
	}
	v.mu.Unlock()
	if needScroll && line > 0 && line <= maxLine {
		ed.GoTo(editor.Pos{Line: line - 1, Col: 0})
	}
}

func (v *FileViewerState) EditorState(filePath, content string, line int, font editor.Font, edTheme *editor.Theme, dark bool) *editor.State {
	darkKey := "0"
	if dark {
		darkKey = "1"
	}
	sig := filePath + "\x00" + darkKey + "\x00" + font.Family + "\x00" + content
	v.mu.Lock()
	if v.ed != nil && v.edSig == sig {
		ed := v.ed
		ed.Font = font
		ed.Theme = edTheme
		v.mu.Unlock()
		v.applyTargetLine(ed)
		return ed
	}
	buf := editor.NewBuffer(content)
	if lang := editor.LanguageForText(filePath, content); lang != nil {
		buf.SetLanguage(lang)
	}
	ed := &editor.State{
		Buffer:          buf,
		Font:            font,
		LineHeight:      theme.CodeLineHeight,
		TabSize:         2,
		LineNumbers:     editor.LineNumbersOn,
		GutterDigits:    3,
		ReadOnly:        true,
		NoScrollPastEnd: true,
		Theme:           edTheme,
	}
	ed.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		v.findOpen.Set(true)
		v.findClose = f.Close
		ui.OnCleanup(func() {
			v.findOpen.Set(false)
			v.findClose = nil
		})
		editor.DefaultFindBar(bar, f)
	}
	v.ed = ed
	v.edSig = sig
	v.mu.Unlock()
	v.applyTargetLine(ed)
	return ed
}
