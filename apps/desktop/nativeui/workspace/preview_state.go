package workspace

import (
	"cmp"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type PreviewMode int

const (
	PreviewNone PreviewMode = iota
	PreviewFile
	PreviewDiff
)

type PreviewActions struct {
	OpenInFilePanel func(relPath string, line, endLine int, sourceMode bool)
	OpenInGitPanel  func(relPath string)
	OpenDirInPanel  func(dirPath string)
	OpenInBrowser   func(rawURL string)
	CanAttach       func(target *session.Hub) bool
	CiteFile        func(relPath string, dir bool)
	CiteCode        func(session.CodeQuote, kit.CiteDest)
	Side            kit.SideCite
	CopyText        func(text string)
	OpenExternal    func(url string)
	OpenPath        func(path string)
	RevealPath      func(path string)
	Notify          func(kind, text string)
}

type PreviewDialogState struct {
	Session    *ui.Signal[uint64]
	Mode       *ui.Signal[PreviewMode]
	File       *FileViewerState
	Attachable *ui.Signal[bool]
	AttachName *ui.Signal[string]
	Attaching  *ui.Signal[bool]
	DiffPath   *ui.Signal[string]
	DiffSplit  *ui.Signal[bool]

	diffFindOpen    *ui.Signal[bool]
	diffFindClose   func()
	closingExplicit bool
	prevSession     uint64
	seq             uint64

	mu             sync.Mutex
	attachHub      *session.Hub
	diffState      *editor.DiffState
	diffSig        string
	diffStatsEntry *gitFileEntry
	diffStatsAdd   int
	diffStatsDel   int
	readAttachment func(string) ([]byte, string, error)
	onAttachToast  func(kind, title string)
}

func NewPreviewDialogState() *PreviewDialogState {
	return &PreviewDialogState{
		Session:      ui.NewSignal(uint64(0)),
		Mode:         ui.NewSignal(PreviewNone),
		File:         NewFileViewerState(),
		Attachable:   ui.NewSignal(false),
		AttachName:   ui.NewSignal(""),
		Attaching:    ui.NewSignal(false),
		DiffPath:     ui.NewSignal(""),
		DiffSplit:    ui.NewSignal(false),
		diffFindOpen: ui.NewSignal(false),
	}
}

func (pv *PreviewDialogState) ensureOpen() {
	if pv.Session.Peek() != 0 {
		return
	}
	pv.seq++
	pv.prevSession = pv.seq
	pv.Session.Set(pv.seq)
}

func (pv *PreviewDialogState) clearDiffState() {
	pv.mu.Lock()
	pv.diffState = nil
	pv.diffSig = ""
	pv.diffStatsEntry = nil
	pv.diffStatsAdd = 0
	pv.diffStatsDel = 0
	pv.mu.Unlock()
	pv.diffFindOpen.Set(false)
	pv.diffFindClose = nil
}

func (pv *PreviewDialogState) resetAll() {
	pv.Mode.Set(PreviewNone)
	pv.File.Clear()
	pv.Attachable.Set(false)
	pv.AttachName.Set("")
	pv.Attaching.Set(false)
	pv.DiffPath.Set("")
	pv.mu.Lock()
	pv.attachHub = nil
	pv.mu.Unlock()
	pv.clearDiffState()
	pv.prevSession = 0
}

func (pv *PreviewDialogState) Close() {
	pv.closingExplicit = true
	pv.Session.Set(0)
	pv.closingExplicit = false
	pv.resetAll()
}

func (pv *PreviewDialogState) handleDismiss(st *State) bool {
	if pv.closingExplicit {
		return true
	}
	switch pv.Mode.Peek() {
	case PreviewFile:
		if pv.File.DismissOverlay() {
			return false
		}
	case PreviewDiff:
		if st != nil && st.draft != nil {
			st.closeDraft()
			return false
		}
		if pv.diffFindOpen.Peek() && pv.diffFindClose != nil {
			closeFn := pv.diffFindClose
			closeFn()
			return false
		}
	}
	return true
}

func (pv *PreviewDialogState) openFileInPlace(hub *session.Hub, cwd, rawPath string, line, endLine int, attachable bool, targetHub *session.Hub) {
	resolved := resolveFileTarget(cwd, rawPath)
	if resolved.display == "" {
		return
	}
	pv.clearDiffState()
	pv.DiffPath.Set("")
	pv.Mode.Set(PreviewFile)
	pv.Attachable.Set(attachable)
	if attachable {
		pv.AttachName.Set(filepath.Base(resolved.display))
	} else {
		pv.AttachName.Set("")
	}
	pv.mu.Lock()
	if attachable {
		pv.attachHub = targetHub
	} else {
		pv.attachHub = nil
	}
	pv.mu.Unlock()

	curTarget := pv.File.Path.Peek()
	if curTarget == "" {
		curTarget = pv.File.DisplayPath.Peek()
	}
	sameLoaded := !resolved.blocked &&
		pv.File.HasData.Peek() &&
		!pv.File.Loading.Peek() &&
		pv.File.Error.Peek() == "" &&
		pv.File.IsOutside.Peek() == resolved.isOutside &&
		sameNormalizedTarget(curTarget, resolved.target, resolved.isOutside)
	if sameLoaded {
		pv.File.IsAttachment.Set(attachable)
		pv.File.RevealLine(line, endLine)
		pv.ensureOpen()
		return
	}
	pv.File.openWithResolvedMode(hub, cwd, rawPath, line, endLine, line > 0, attachable, nil)
	pv.ensureOpen()
}

func sameNormalizedTarget(a, b string, isOutside bool) bool {
	if a == "" || b == "" {
		return false
	}
	if !isOutside {
		return a == b
	}
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func (s *State) OpenFilePreview(hub *session.Hub, rawPath string, line, endLine int) {
	if s == nil || s.Preview == nil {
		return
	}
	s.Preview.openFileInPlace(hub, s.Cwd.Peek(), rawPath, line, endLine, false, nil)
}

func (s *State) OpenAttachmentPreview(hub, targetHub *session.Hub, rawPath string) {
	if s == nil || s.Preview == nil {
		return
	}
	if targetHub == nil {
		targetHub = hub
	}
	s.Preview.openFileInPlace(hub, s.Cwd.Peek(), rawPath, 0, 0, true, targetHub)
}

func (s *State) OpenDiffPreview(hub *session.Hub, relPath string) {
	if s == nil || s.Preview == nil {
		return
	}
	resolved := resolveFileTarget(s.Cwd.Peek(), relPath)
	if resolved.blocked || resolved.isOutside || resolved.target == "" {
		s.OpenFilePreview(hub, relPath, 0, 0)
		return
	}
	pv := s.Preview
	pv.File.Clear()
	pv.Attachable.Set(false)
	pv.AttachName.Set("")
	pv.mu.Lock()
	pv.attachHub = nil
	pv.mu.Unlock()
	pv.clearDiffState()
	pv.DiffSplit.Set(s.GitDiffSplit.Peek())
	pv.DiffPath.Set(resolved.target)
	pv.Mode.Set(PreviewDiff)
	pv.ensureOpen()
	s.LoadGitFileDiff(hub, resolved.target)
}

func (s *State) ClosePreview() {
	if s == nil || s.Preview == nil {
		return
	}
	s.Preview.Close()
}

func (pv *PreviewDialogState) attachTargetHub(fallback *session.Hub) *session.Hub {
	pv.mu.Lock()
	h := pv.attachHub
	pv.mu.Unlock()
	if h != nil {
		return h
	}
	return fallback
}

func (pv *PreviewDialogState) localAttachmentReader() func(string) ([]byte, string, error) {
	pv.mu.Lock()
	fn := pv.readAttachment
	pv.mu.Unlock()
	if fn != nil {
		return fn
	}
	return readLocalAttachmentBytes
}

func readLocalAttachmentBytes(rawPath string) ([]byte, string, error) {
	norm, ok := kit.NormalizeLocalPath(rawPath)
	if !ok {
		return nil, "", errors.New(locales.WorkspaceFileLocalPathUnsafe())
	}
	info, err := os.Stat(norm)
	if err != nil {
		return nil, "", err
	}
	if info.IsDir() {
		return nil, "", errors.New(locales.EmptyFileReadFailedDesc())
	}
	if info.Size() > session.MaxAttachmentFileBytes {
		return nil, "", session.ErrAttachmentTooLarge
	}
	f, err := os.Open(norm)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, session.MaxAttachmentFileBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > session.MaxAttachmentFileBytes {
		return nil, "", session.ErrAttachmentTooLarge
	}
	return data, detectFileMime(norm, data), nil
}

func detectFileMime(filePath string, data []byte) string {
	if ext := filepath.Ext(filePath); ext != "" {
		if mt := strings.TrimSpace(mime.TypeByExtension(ext)); mt != "" {
			if semi := strings.IndexByte(mt, ';'); semi >= 0 {
				mt = strings.TrimSpace(mt[:semi])
			}
			return strings.ToLower(mt)
		}
	}
	if len(data) > 0 {
		mt := http.DetectContentType(data)
		if semi := strings.IndexByte(mt, ';'); semi >= 0 {
			mt = strings.TrimSpace(mt[:semi])
		}
		return strings.ToLower(mt)
	}
	return "application/octet-stream"
}

func AttachLocalFile(targetHub *session.Hub, rawPath string, canAttach func() bool, notify func(kind, title string)) {
	attachLocalFileWith(targetHub, rawPath, canAttach, notify, readLocalAttachmentBytes, nil)
}

func attachLocalFileWith(targetHub *session.Hub, rawPath string, canAttach func() bool, notify func(kind, title string), readFn func(string) ([]byte, string, error), busy *ui.Signal[bool]) {
	if targetHub == nil || targetHub.Client == nil {
		return
	}
	if canAttach != nil && !canAttach() {
		return
	}
	if busy != nil && busy.Peek() {
		return
	}
	norm, ok := kit.NormalizeLocalPath(rawPath)
	if !ok {
		if notify != nil {
			notify("error", locales.WorkspaceFileLocalPathUnsafe())
		}
		return
	}
	originSession := targetHub.ActiveSessionID
	if busy != nil {
		busy.Set(true)
	}
	go func() {
		data, mt, readErr := readFn(norm)
		targetHub.RunUI(func() {
			if busy != nil {
				busy.Set(false)
			}
			if readErr != nil {
				if notify != nil {
					if errors.Is(readErr, session.ErrAttachmentTooLarge) {
						notify("error", locales.LightboxAttachTooLarge("25 MB"))
					} else {
						notify("error", locales.LightboxAttachFailed(cmp.Or(readErr.Error(), "unknown error")))
					}
				}
				return
			}
			if targetHub.ActiveSessionID != originSession {
				return
			}
			if canAttach != nil && !canAttach() {
				return
			}
			name := filepath.Base(norm)
			sourceKey := "attachment:" + filepath.ToSlash(norm)
			err := targetHub.StageAttachmentChecked(name, mt, sourceKey, data)
			if notify == nil {
				return
			}
			switch {
			case err == nil:
				notify("success", locales.LightboxAddedToChat())
			case errors.Is(err, session.ErrAttachmentDuplicate):
				notify("warning", locales.WorkspaceAttachmentAlreadyAttached())
			case errors.Is(err, session.ErrAttachmentTooLarge):
				limit := "25 MB"
				if session.IsImageMime(mt) {
					limit = "3 MB"
				}
				notify("error", locales.LightboxAttachTooLarge(limit))
			case errors.Is(err, session.ErrAttachmentBatchFull):
				notify("error", locales.LightboxAttachBatchFull())
			default:
				notify("error", locales.LightboxAttachFailed(cmp.Or(err.Error(), "unknown error")))
			}
		})
	}()
}

var previewPosSuffix = regexp.MustCompile(`(?::(\d+)(?::(\d+)|-(\d+))?|#L(\d+)(?:-L?(\d+))?)$`)

func parsePreviewPosition(raw string) (base string, line, endLine int) {
	m := previewPosSuffix.FindStringSubmatchIndex(raw)
	if m == nil {
		return raw, 0, 0
	}
	group := func(i int) int {
		if m[2*i] < 0 {
			return 0
		}
		n, _ := strconv.Atoi(raw[m[2*i]:m[2*i+1]])
		return n
	}
	l := max(group(1), group(4))
	end := max(group(3), group(5))
	if end < l {
		end = 0
	}
	return raw[:m[0]], l, end
}

type previewLinkResolution struct {
	target  string
	line    int
	endLine int
	isDir   bool
	isWeb   bool
	blocked bool
	anchor  bool
}

func resolvePreviewMarkdownLink(cwd, currentPath string, isOutside bool, dest string) previewLinkResolution {
	s := strings.TrimSpace(dest)
	if s == "" || strings.HasPrefix(s, "#") {
		return previewLinkResolution{anchor: true}
	}
	if len(s) >= 7 && strings.EqualFold(s[:7], "http://") ||
		len(s) >= 8 && strings.EqualFold(s[:8], "https://") {
		return previewLinkResolution{isWeb: true}
	}
	if kit.IsBlockedLocalPath(s) || kit.HasNonFileScheme(s) {
		return previewLinkResolution{blocked: true}
	}
	slashed, ok := kit.UnescapeAndStripFileScheme(s)
	if !ok {
		return previewLinkResolution{blocked: true}
	}
	isDirHint := strings.HasSuffix(slashed, "/")
	baseRaw, line, endLine := parsePreviewPosition(slashed)
	hadAbs := strings.HasPrefix(baseRaw, "/") || isAbsoluteLikePath(baseRaw) ||
		baseRaw == "~" || strings.HasPrefix(baseRaw, "~/") ||
		(len(s) >= 5 && strings.EqualFold(s[:5], "file:"))

	var full string
	if hadAbs {
		norm, ok := kit.NormalizeLocalPath(baseRaw)
		if !ok {
			return previewLinkResolution{blocked: true}
		}
		full = norm
	} else {
		var baseDir string
		if isOutside {
			baseDir = filepath.Dir(currentPath)
		} else {
			curDir := path.Dir(strings.ReplaceAll(currentPath, "\\", "/"))
			if curDir == "." || curDir == "/" {
				baseDir = cwd
			} else {
				baseDir = filepath.Join(cwd, filepath.FromSlash(curDir))
			}
		}
		if baseDir == "" {
			return previewLinkResolution{blocked: true}
		}
		full = filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(baseRaw)))
	}
	if info, err := os.Stat(full); err == nil && info.IsDir() {
		isDirHint = true
	}
	resolved := resolveFileTarget(cwd, full)
	if resolved.blocked {
		return previewLinkResolution{blocked: true}
	}
	target := resolved.target
	if target == "" {
		target = resolved.display
	}
	return previewLinkResolution{
		target:  target,
		line:    line,
		endLine: endLine,
		isDir:   isDirHint,
	}
}

func (pv *PreviewDialogState) diffPreviewState(entry *gitFileEntry, relPath string, split bool, font editor.Font, edTheme *editor.Theme, dark bool) *editor.DiffState {
	if entry == nil || entry.resp == nil || entry.resp.Binary || entry.resp.TooLarge {
		return nil
	}
	layout := editor.DiffUnified
	layoutKey := "U"
	if split {
		layout = editor.DiffSplit
		layoutKey = "S"
	}
	darkKey := "0"
	if dark {
		darkKey = "1"
	}
	sig := relPath + "\x00" + layoutKey + "\x00" + darkKey + "\x00" + font.Family
	pv.mu.Lock()
	if pv.diffState != nil && pv.diffSig == sig {
		d := pv.diffState
		d.Font = font
		d.Theme = edTheme
		pv.mu.Unlock()
		return d
	}
	oldBuf := editor.NewBuffer(entry.resp.OldContent)
	newBuf := editor.NewBuffer(entry.resp.NewContent)
	if lang := editor.LanguageFor(relPath); lang != nil {
		oldBuf.SetLanguage(lang)
		newBuf.SetLanguage(lang)
	}
	d := &editor.DiffState{
		Old:             oldBuf,
		New:             newBuf,
		Layout:          layout,
		Indicators:      editor.DiffClassic,
		ExpandUnchanged: true,
		FitContent:      false,
		Font:            font,
		LineHeight:      theme.CodeLineHeight,
		TabSize:         2,
		Theme:           edTheme,
	}
	d.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		pv.diffFindOpen.Set(true)
		pv.diffFindClose = f.Close
		ui.OnCleanup(func() {
			pv.diffFindOpen.Set(false)
			pv.diffFindClose = nil
		})
		editor.DefaultFindBar(bar, f)
	}
	shouldJump := pv.diffState == nil || pv.diffState.Layout != layout
	pv.diffState = d
	pv.diffSig = sig
	pv.mu.Unlock()
	if shouldJump && len(d.Hunks()) > 0 {
		d.GoToHunk(0)
	}
	return d
}

func (pv *PreviewDialogState) diffPreviewStats(entry *gitFileEntry, relPath string) (int, int, bool) {
	if entry == nil || entry.resp == nil || entry.resp.Binary || entry.resp.TooLarge {
		return 0, 0, false
	}
	pv.mu.Lock()
	if pv.diffStatsEntry == entry {
		a, del := pv.diffStatsAdd, pv.diffStatsDel
		pv.mu.Unlock()
		return a, del, true
	}
	cur := pv.diffState
	curSig := pv.diffSig
	pv.mu.Unlock()
	if cur != nil && strings.HasPrefix(curSig, relPath+"\x00") {
		a, del := cur.Stats()
		pv.mu.Lock()
		pv.diffStatsEntry = entry
		pv.diffStatsAdd = a
		pv.diffStatsDel = del
		pv.mu.Unlock()
		return a, del, true
	}
	d := &editor.DiffState{
		Old: editor.NewBuffer(entry.resp.OldContent),
		New: editor.NewBuffer(entry.resp.NewContent),
	}
	a, del := d.Stats()
	pv.mu.Lock()
	pv.diffStatsEntry = entry
	pv.diffStatsAdd = a
	pv.diffStatsDel = del
	pv.mu.Unlock()
	return a, del, true
}

func (pv *PreviewDialogState) CurrentDiffState() *editor.DiffState {
	pv.mu.Lock()
	defer pv.mu.Unlock()
	return pv.diffState
}
