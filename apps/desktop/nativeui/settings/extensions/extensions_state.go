package extensions

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type extFileNode struct {
	Key      string
	Name     string
	Path     string
	IsDir    bool
	Children []*extFileNode
}

type extDrawerState struct {
	Detail  *gateway.ExtensionDetailPayload
	Err     string
	Loading bool
}

type ExtensionsUIState struct {
	Query         *ui.Signal[string]
	SelectedPath  *ui.Signal[string]
	listEnter     bool
	ActiveTab     *ui.Signal[int]
	DetailLoading *ui.Signal[bool]
	DetailError   *ui.Signal[string]
	DetailRev     *ui.Signal[uint64]
	Detail        *gateway.ExtensionDetailPayload

	TreeWidth    *ui.Signal[float32]
	TreeExpanded *ui.Signal[*ui.Set[string]]
	SelectedFile *ui.Signal[string]
	FileLoading  *ui.Signal[bool]
	FileError    *ui.Signal[string]
	FileContent  *ui.Signal[*gateway.FileTextResponse]
	FileMdSource *ui.Signal[bool]

	ConfigDrafts  map[string]*ui.Signal[string]
	ModelMenuOpen map[string]*ui.Signal[bool]
	ModelFilter   map[string]*ui.Signal[string]

	Expanded  *ui.Signal[string]
	DrawerRev *ui.Signal[uint64]
	drawers   map[string]*extDrawerState

	mu        sync.Mutex
	detailSeq int
	fileSeq   int
	ed        *editor.State
	edSig     string
}

func newExtensionsUIState() *ExtensionsUIState {
	return &ExtensionsUIState{
		Query:         ui.NewSignal(""),
		SelectedPath:  ui.NewSignal(""),
		ActiveTab:     ui.NewSignal(0),
		DetailLoading: ui.NewSignal(false),
		DetailError:   ui.NewSignal(""),
		DetailRev:     ui.NewSignal(uint64(0)),
		TreeWidth:     ui.NewSignal(float32(210)),
		TreeExpanded:  ui.NewSignal(ui.NewSet[string]()),
		SelectedFile:  ui.NewSignal(""),
		FileLoading:   ui.NewSignal(false),
		FileError:     ui.NewSignal(""),
		FileContent:   ui.NewSignal[*gateway.FileTextResponse](nil),
		FileMdSource:  ui.NewSignal(false),
		ConfigDrafts:  make(map[string]*ui.Signal[string]),
		ModelMenuOpen: make(map[string]*ui.Signal[bool]),
		ModelFilter:   make(map[string]*ui.Signal[string]),
		Expanded:      ui.NewSignal(""),
		DrawerRev:     ui.NewSignal(uint64(0)),
		drawers:       make(map[string]*extDrawerState),
	}
}

func (e *ExtensionsUIState) resetDetail() { e.clearDetail(false) }

func (e *ExtensionsUIState) backToList() { e.clearDetail(true) }

func (e *ExtensionsUIState) clearDetail(animateList bool) {
	e.listEnter = animateList
	e.SelectedPath.Set("")
	e.ActiveTab.Set(0)
	e.DetailLoading.Set(false)
	e.DetailError.Set("")
	e.Detail = nil
	e.SelectedFile.Set("")
	e.FileLoading.Set(false)
	e.FileError.Set("")
	e.FileContent.Set(nil)
	e.FileMdSource.Set(false)
	e.mu.Lock()
	e.detailSeq++
	e.fileSeq++
	e.ed = nil
	e.edSig = ""
	e.mu.Unlock()
	e.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (e *ExtensionsUIState) draftFor(key, val string) *ui.Signal[string] {
	sig, ok := e.ConfigDrafts[key]
	if !ok {
		sig = ui.NewSignal(val)
		e.ConfigDrafts[key] = sig
	}
	return sig
}

func (e *ExtensionsUIState) syncConfigDrafts(detail *gateway.ExtensionDetailPayload) {
	if detail == nil {
		return
	}
	for _, f := range detail.Settings {
		if f.Type == "string" || f.Type == "number" {
			val := extConfigString(detail.Config, f.Key, f.Default)
			if sig, ok := e.ConfigDrafts[f.Key]; ok {
				sig.Set(val)
			} else {
				e.ConfigDrafts[f.Key] = ui.NewSignal(val)
			}
		}
	}
}

func (e *ExtensionsUIState) modelSignals(key string) (*ui.Signal[bool], *ui.Signal[string]) {
	open, ok := e.ModelMenuOpen[key]
	if !ok {
		open = ui.NewSignal(false)
		e.ModelMenuOpen[key] = open
	}
	filter, ok := e.ModelFilter[key]
	if !ok {
		filter = ui.NewSignal("")
		e.ModelFilter[key] = filter
	}
	return open, filter
}

func (e *ExtensionsUIState) editorState(relPath, content string, font editor.Font, edTheme *editor.Theme, dark bool) *editor.State {
	darkKey := "0"
	if dark {
		darkKey = "1"
	}
	sig := relPath + "\x00" + darkKey + "\x00" + font.Family + "\x00" + content
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.ed != nil && e.edSig == sig {
		e.ed.Font = font
		e.ed.Theme = edTheme
		return e.ed
	}
	buf := editor.NewBuffer(content)
	if lang := editor.LanguageForText(relPath, content); lang != nil {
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
	e.ed = ed
	e.edSig = sig
	return ed
}

func findExtensionItem(payload gateway.ExtensionScopePayload, p string) (gateway.ExtensionItem, bool) {
	for _, list := range [][]gateway.ExtensionItem{payload.Piggy, payload.Pi} {
		for _, item := range list {
			if item.Path == p {
				return item, true
			}
		}
	}
	return gateway.ExtensionItem{}, false
}

func extDisplayTitle(item gateway.ExtensionItem) string {
	if strings.TrimSpace(item.DisplayName) != "" {
		return item.DisplayName
	}
	return item.Name
}

func extTuiDisabled(item gateway.ExtensionItem) bool {
	return item.Origin == "pi" && item.PiEnabled != nil && !*item.PiEnabled
}

func extDiagSummary(list []gateway.ExtensionDiagnostic) string {
	parts := make([]string, 0, len(list))
	for _, d := range list {
		part := d.API
		if d.Count > 1 {
			part += " ×" + strconv.Itoa(d.Count)
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ", ")
}

func extDetailQuery(st *State, hub *session.Hub, extPath string) url.Values {
	q := url.Values{"scope": {st.Scope(hub)}, "path": {extPath}}
	if loc := i18n.Locale(); loc != "" {
		q.Set("locale", loc)
	}
	return q
}

func toggleExtensionDrawer(st *State, hub *session.Hub, extPath string) {
	eui := st.ExtensionsUI
	if eui == nil {
		return
	}
	if eui.Expanded.Peek() == extPath {
		eui.Expanded.Set("")
		return
	}
	eui.Expanded.Set(extPath)
	if _, ok := eui.drawers[extPath]; !ok {
		loadExtensionDrawer(st, hub, extPath)
	}
}

func refreshExtensionDrawers(st *State, hub *session.Hub) {
	eui := st.ExtensionsUI
	if eui == nil {
		return
	}
	clear(eui.drawers)
	eui.DrawerRev.Update(func(v uint64) uint64 { return v + 1 })
	open := eui.Expanded.Peek()
	if open == "" {
		return
	}
	if _, ok := findExtensionItem(st.Extensions, open); !ok {
		eui.Expanded.Set("")
		return
	}
	loadExtensionDrawer(st, hub, open)
}

func loadExtensionDrawer(st *State, hub *session.Hub, extPath string) {
	eui := st.ExtensionsUI
	d := &extDrawerState{Loading: hub.Client != nil}
	eui.drawers[extPath] = d
	eui.DrawerRev.Update(func(v uint64) uint64 { return v + 1 })
	if hub.Client == nil {
		return
	}
	q := extDetailQuery(st, hub, extPath)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		var resp gateway.ExtensionDetailPayload
		err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/extensions/detail?"+q.Encode(), nil, &resp)
		hub.RunUI(func() {
			if eui.drawers[extPath] != d {
				return
			}
			d.Loading = false
			if err != nil {
				d.Err = err.Error()
			} else {
				d.Detail = &resp
			}
			eui.DrawerRev.Update(func(v uint64) uint64 { return v + 1 })
		})
	}()
}

func openExtensionDetail(st *State, hub *session.Hub, item gateway.ExtensionItem) {
	eui := st.ExtensionsUI
	if eui == nil {
		return
	}
	eui.SelectedPath.Set(item.Path)
	eui.Detail = nil
	eui.DetailError.Set("")
	eui.DetailLoading.Set(true)
	eui.SelectedFile.Set("")
	eui.FileContent.Set(nil)
	eui.FileError.Set("")
	eui.FileMdSource.Set(false)
	eui.mu.Lock()
	eui.detailSeq++
	seq := eui.detailSeq
	eui.ed = nil
	eui.edSig = ""
	eui.mu.Unlock()
	eui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })

	if hub.Client == nil {
		eui.DetailLoading.Set(false)
		return
	}
	q := extDetailQuery(st, hub, item.Path)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		var resp gateway.ExtensionDetailPayload
		err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/extensions/detail?"+q.Encode(), nil, &resp)
		hub.RunUI(func() {
			eui.mu.Lock()
			stale := seq != eui.detailSeq || eui.SelectedPath.Peek() != item.Path
			eui.mu.Unlock()
			if stale {
				return
			}
			eui.DetailLoading.Set(false)
			if err != nil {
				eui.DetailError.Set(err.Error())
				eui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
				return
			}
			eui.Detail = &resp
			eui.syncConfigDrafts(&resp)
			eui.ActiveTab.Set(0)
			expanded := ui.NewSet[string]()
			for _, f := range resp.Files {
				dir := path.Dir(f)
				for dir != "." && dir != "/" && dir != "" {
					expanded.Add(dir)
					dir = path.Dir(dir)
				}
			}
			eui.TreeExpanded.Set(expanded)
			eui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
			initial := resp.Entry
			if initial == "" && len(resp.Files) > 0 {
				initial = resp.Files[0]
			}
			if initial != "" {
				loadExtensionFile(st, hub, item.Path, initial)
			}
		})
	}()
}

func loadExtensionFile(st *State, hub *session.Hub, extPath, relFile string) {
	eui := st.ExtensionsUI
	if eui == nil || strings.TrimSpace(relFile) == "" {
		return
	}
	eui.SelectedFile.Set(relFile)
	eui.FileMdSource.Set(false)
	eui.FileError.Set("")
	eui.FileLoading.Set(true)
	eui.mu.Lock()
	eui.fileSeq++
	seq := eui.fileSeq
	eui.ed = nil
	eui.edSig = ""
	eui.mu.Unlock()

	if hub.Client == nil {
		eui.FileLoading.Set(false)
		return
	}
	q := url.Values{"path": {extPath}, "file": {relFile}}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		var resp gateway.FileTextResponse
		err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/extensions/file?"+q.Encode(), nil, &resp)
		hub.RunUI(func() {
			eui.mu.Lock()
			stale := seq != eui.fileSeq || eui.SelectedPath.Peek() != extPath
			eui.mu.Unlock()
			if stale {
				return
			}
			eui.FileLoading.Set(false)
			if err != nil {
				eui.FileContent.Set(nil)
				eui.FileError.Set(err.Error())
				return
			}
			eui.FileContent.Set(&resp)
		})
	}()
}

func patchExtensionConfigValues(st *State, hub *session.Hub, extPath string, values map[string]any) {
	eui := st.ExtensionsUI
	if eui == nil || hub.Client == nil {
		return
	}
	scope := st.Scope(hub)
	loc := i18n.Locale()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.ExtensionConfigPatchPayload
		err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/extensions/config", map[string]any{
			"scope":  scope,
			"path":   extPath,
			"locale": loc,
			"values": values,
		}, &resp)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-ext-cfg", "error", err.Error(), "")
				return
			}
			if eui.Detail != nil && eui.SelectedPath.Peek() == extPath {
				eui.Detail.Config = resp.Config
				eui.Detail.InheritedConfig = resp.InheritedConfig
				eui.Detail.Overridden = resp.Overridden
				eui.Detail.ConfigFile = resp.ConfigFile
				eui.syncConfigDrafts(eui.Detail)
				eui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
			}
			st.Toast("settings-ext-cfg", "success", locales.SettingsSaved(), "")
		})
	}()
}

func toggleExtensionEnabled(st *State, hub *session.Hub, extPath string, enabled bool) {
	if hub.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/extensions/enabled", map[string]any{
			"path":    extPath,
			"enabled": enabled,
		}, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-scoped", "error", err.Error(), "")
				st.ReloadTab(hub, true)
				return
			}
			st.Toast("settings-scoped", "success", locales.SettingsSaved(), "")
			st.ReloadTab(hub, true)
			if st.ExtensionsUI != nil && st.ExtensionsUI.SelectedPath.Peek() == extPath {
				if item, ok := findExtensionItem(st.Extensions, extPath); ok {
					item.Enabled = enabled
					openExtensionDetail(st, hub, item)
				}
			}
		})
	}()
}

func buildExtFileTree(files []string) []*extFileNode {
	root := &extFileNode{IsDir: true}
	dirs := map[string]*extFileNode{"": root}

	for _, raw := range files {
		clean := strings.TrimPrefix(strings.ReplaceAll(raw, "\\", "/"), "./")
		if clean == "" {
			continue
		}
		parts := strings.Split(clean, "/")
		parent := ""
		for j := 0; j < len(parts)-1; j++ {
			seg := parts[j]
			dirPath := seg
			if parent != "" {
				dirPath = parent + "/" + seg
			}
			node, ok := dirs[dirPath]
			if !ok {
				node = &extFileNode{Key: "d:" + dirPath, Name: seg, Path: dirPath, IsDir: true}
				dirs[dirPath] = node
				dirs[parent].Children = append(dirs[parent].Children, node)
			}
			parent = dirPath
		}
		leaf := &extFileNode{Key: "f:" + clean, Name: parts[len(parts)-1], Path: clean, IsDir: false}
		dirs[parent].Children = append(dirs[parent].Children, leaf)
	}

	sortAndCompactExtTree(root)
	return root.Children
}

func sortAndCompactExtTree(node *extFileNode) {
	for _, ch := range node.Children {
		if ch.IsDir {
			sortAndCompactExtTree(ch)
		}
	}
	sort.Slice(node.Children, func(i, j int) bool {
		a, b := node.Children[i], node.Children[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	for i, ch := range node.Children {
		for ch.IsDir && len(ch.Children) == 1 && ch.Children[0].IsDir {
			next := ch.Children[0]
			ch.Name = ch.Name + "/" + next.Name
			ch.Path = next.Path
			ch.Key = next.Key
			ch.Children = next.Children
		}
		node.Children[i] = ch
	}
}

func extConfigBool(cfg map[string]any, key string, def any) bool {
	if v, ok := cfg[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	if b, ok := def.(bool); ok {
		return b
	}
	return false
}

func extConfigString(cfg map[string]any, key string, def any) string {
	if v, ok := cfg[key]; ok && v != nil {
		switch x := v.(type) {
		case string:
			return x
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64)
		case int:
			return strconv.Itoa(x)
		default:
			return fmt.Sprint(x)
		}
	}
	if def != nil {
		return fmt.Sprint(def)
	}
	return ""
}

func extIsOverridden(detail *gateway.ExtensionDetailPayload, key string) bool {
	return detail != nil && slices.Contains(detail.Overridden, key)
}

func parseModelRefSpec(spec string) gateway.ModelRef {
	s := strings.TrimSpace(spec)
	idx := strings.IndexByte(s, '/')
	if idx <= 0 || idx >= len(s)-1 {
		return gateway.ModelRef{}
	}
	return gateway.ModelRef{Provider: s[:idx], ID: s[idx+1:]}
}

func extResolveDiskFile(item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload, relFile string) string {
	if relFile == "" {
		return item.Path
	}
	if detail == nil || detail.Entry == "" || detail.Entry == filepath.Base(item.Path) && !strings.Contains(detail.Entry, "/") {
		return filepath.Join(filepath.Dir(item.Path), filepath.FromSlash(relFile))
	}
	root := item.Path
	depth := strings.Count(detail.Entry, "/") + 1
	for i := 0; i < depth; i++ {
		root = filepath.Dir(root)
	}
	return filepath.Join(root, filepath.FromSlash(relFile))
}

func isExtMarkdownPath(p string) bool {
	ext := strings.ToLower(path.Ext(p))
	return ext == ".md" || ext == ".markdown" || ext == ".mdx"
}
