package extensions

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type extDrawerState struct {
	Detail  *gateway.ExtensionDetailPayload
	Err     string
	Loading bool
}

type ExtensionsUIState struct {
	Query        *ui.Signal[string]
	SelectedPath *ui.Signal[string]
	listEnter    bool
	listScroll   *ui.ScrollState
	ActiveTab    *ui.Signal[int]
	Detail       *ui.Signal[*gateway.ExtensionDetailPayload]
	detailAsk    *ui.Signal[int]

	ConfigDrafts  map[string]*ui.Signal[string]
	ModelMenuOpen map[string]*ui.Signal[bool]
	ModelFilter   map[string]*ui.Signal[string]

	Expanded     *ui.Signal[string]
	ExpandedKind *ui.Signal[string]
	DrawerRev    *ui.Signal[uint64]
	drawers      map[string]*extDrawerState

	Reloading *ui.Signal[bool]
	onPage    bool

	OverviewUI *extOverviewState

	readmeOpts *markdown.Options
}

func newExtensionsUIState() *ExtensionsUIState {
	return &ExtensionsUIState{
		Query:         ui.NewSignal(""),
		SelectedPath:  ui.NewSignal(""),
		listScroll:    ui.NewScrollState(),
		ActiveTab:     ui.NewSignal(0),
		Detail:        ui.NewSignal[*gateway.ExtensionDetailPayload](nil),
		detailAsk:     ui.NewSignal(0),
		ConfigDrafts:  make(map[string]*ui.Signal[string]),
		ModelMenuOpen: make(map[string]*ui.Signal[bool]),
		ModelFilter:   make(map[string]*ui.Signal[string]),
		Expanded:      ui.NewSignal(""),
		ExpandedKind:  ui.NewSignal(""),
		DrawerRev:     ui.NewSignal(uint64(0)),
		drawers:       make(map[string]*extDrawerState),
		Reloading:     ui.NewSignal(false),
		OverviewUI:    newExtOverviewState(),
	}
}

func (e *ExtensionsUIState) resetDetail() { e.clearDetail(false) }

func (e *ExtensionsUIState) backToList() { e.clearDetail(true) }

func (e *ExtensionsUIState) clearDetail(animateList bool) {
	e.listEnter = animateList
	e.selectDetail("")
}

func (e *ExtensionsUIState) openDetail(path string) {
	shared.ClearReveal()
	e.selectDetail(path)
}

func (e *ExtensionsUIState) selectDetail(path string) {
	e.ActiveTab.Set(0)
	e.Detail.Set(nil)
	e.readmeOpts = nil
	if e.OverviewUI != nil {
		e.OverviewUI.reset()
	}
	e.SelectedPath.Set(path)
}

func (e *ExtensionsUIState) refreshDetail() {
	e.detailAsk.Update(func(v int) int { return v + 1 })
}

func (e *ExtensionsUIState) readmeOptions(ts *theme.ThemeState, t *ui.Theme) *markdown.Options {
	codeBlock := extMarkdownCodeBlock(e, ts)
	if e.readmeOpts == nil {
		e.readmeOpts = &markdown.Options{
			CodeBlock: codeBlock,
			LoadImage: func(_ context.Context, rawURL string) (ui.ImageSource, error) {
				return kit.DecodeDataURL(rawURL)
			},
		}
	}
	e.readmeOpts.CodeBlock = codeBlock
	e.readmeOpts.Theme = ts.MarkdownTheme(t)
	return e.readmeOpts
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

func readmeBody(item gateway.ExtensionItem, readme string) string {
	first, rest, _ := strings.Cut(strings.TrimLeft(readme, "\ufeff\r\n\t "), "\n")
	heading, ok := strings.CutPrefix(strings.TrimSpace(first), "# ")
	if !ok {
		return readme
	}
	heading = strings.TrimSpace(heading)
	if !strings.EqualFold(heading, extDisplayTitle(item)) && !strings.EqualFold(heading, item.Name) {
		return readme
	}
	return strings.TrimLeft(rest, "\r\n")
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

func reloadExtensions(st *State, hub *session.Hub) {
	eui := st.ExtensionsUI
	if hub.Client == nil || eui.Reloading.Peek() {
		return
	}
	eui.Reloading.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/extensions/reload", map[string]any{}, nil)
		hub.RunUI(func() {
			eui.Reloading.Set(false)
			if err != nil {
				st.Toast("settings-scoped", "error", err.Error(), "")
				return
			}
			if !eui.onPage {
				return
			}
			st.ReloadTab(hub, true)
			eui.refreshDetail()
		})
	}()
}

func toggleExtensionDrawer(st *State, hub *session.Hub, extPath, kind string) {
	eui := st.ExtensionsUI
	if eui == nil {
		return
	}
	if eui.Expanded.Peek() == extPath && eui.ExpandedKind.Peek() == kind {
		eui.Expanded.Set("")
		eui.ExpandedKind.Set("")
		return
	}
	eui.ExpandedKind.Set(kind)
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
		eui.ExpandedKind.Set("")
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

type extDetailKey struct {
	ask   int
	query string
}

func loadExtensionDetail(st *State, hub *session.Hub, path string) *ui.Async[gateway.ExtensionDetailPayload] {
	eui := st.ExtensionsUI
	client := hub.Client
	detail := ui.NewAsync(func() extDetailKey {
		return extDetailKey{eui.detailAsk.Get(), extDetailQuery(st, hub, path).Encode()}
	}, func(ctx context.Context, key extDetailKey) (gateway.ExtensionDetailPayload, error) {
		return fetchDetail[gateway.ExtensionDetailPayload](ctx, client, "/api/v1/platform/extensions/detail?"+key.query)
	})
	ui.Watch(func() *gateway.ExtensionDetailPayload {
		if detail.Err() != nil {
			return nil
		}
		loaded := detail.Get()
		return &loaded
	}, func(loaded, _ *gateway.ExtensionDetailPayload) {
		eui.Detail.Set(loaded)
		eui.syncConfigDrafts(loaded)
	})
	return detail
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
			if current := eui.Detail.Peek(); current != nil && eui.SelectedPath.Peek() == extPath && st.Scope(hub) == scope {
				patched := *current
				patched.Config = resp.Config
				patched.InheritedConfig = resp.InheritedConfig
				patched.Overridden = resp.Overridden
				patched.ConfigFile = resp.ConfigFile
				eui.Detail.Set(&patched)
				eui.syncConfigDrafts(&patched)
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
				st.ExtensionsUI.refreshDetail()
			}
		})
	}()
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
