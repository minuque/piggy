package extensions

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const promptNameLimit = 64

var windowsDeviceName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\.|$)`)

func promptNameError(name string, existing []resourceRow) string {
	switch {
	case name == "":
		return locales.PromptNameEmpty()
	case utf8.RuneCountInString(name) > promptNameLimit:
		return locales.PromptNameTooLong(promptNameLimit)
	case strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") || windowsDeviceName.MatchString(name) ||
		strings.IndexFunc(name, func(r rune) bool {
			return unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r)
		}) >= 0:
		return locales.PromptNameInvalid()
	}
	for _, row := range existing {
		if strings.EqualFold(row.Name, name) {
			return locales.PromptNameExists()
		}
	}
	return ""
}

func createPrompt(st *State, hub *session.Hub) {
	pui := st.PromptsUI
	if pui.Creating.Peek() {
		return
	}
	name := strings.TrimSpace(pui.NewName.Peek())
	own, _ := promptResources(st.Prompts)
	if message := promptNameError(name, own); message != "" {
		pui.NewError.Set(message)
		return
	}
	if hub.Client == nil {
		return
	}
	scope := st.Scope(hub)
	seq := pui.createSeq
	pui.Creating.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var created gateway.PromptCreatePayload
		var list gateway.PromptScopePayload
		var listErr error
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/prompt-settings", map[string]any{"scope": scope, "name": name}, &created)
		if err == nil {
			listErr = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/prompt-settings?scope="+url.QueryEscape(scope), nil, &list)
		}
		hub.RunUI(func() {
			sameScope := st.Scope(hub) == scope
			if sameScope && err == nil && listErr == nil {
				st.Prompts = list
				st.BumpData()
			}
			if !sameScope || seq != pui.createSeq || !pui.NewOpen.Peek() {
				return
			}
			pui.Creating.Set(false)
			if err != nil {
				var httpErr *gateway.HTTPError
				if errors.As(err, &httpErr) && httpErr.Status == http.StatusConflict {
					pui.NewError.Set(locales.PromptNameExists())
					return
				}
				pui.NewError.Set(err.Error())
				return
			}
			pui.closeNew()
			if listErr != nil {
				st.Toast("settings-load", "error", listErr.Error(), "")
				return
			}
			openPromptDetail(st, hub, created.FilePath)
		})
	}()
}

func viewNewPromptDialog(st *State, hub *session.Hub) {
	pui := st.PromptsUI
	kit.Dialog(pui.NewOpen, func(panel ui.Element) {
		panel.Label(locales.PromptNew()).Style(
			s.Width(380),
			s.MaxWidth(s.Percent(100)),
			s.Padding(theme.Space4),
			s.Gap(theme.Space3),
			theme.DialogSurface(),
			kit.DialogPanelMotion(),
		)
		ui.Text(locales.PromptNew()).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold))
		kit.TextInput(pui.NewName).
			Placeholder(locales.PromptNamePlaceholder()).
			OnChange(func() { pui.NewError.Set("") }).
			OnSubmit(func() { createPrompt(st, hub) }).
			Key("prompt-new-name").
			Label(locales.PromptNamePlaceholder()).
			Style(s.Width(s.Fill)).
			AutoFocus()
		ui.Dynamic(func() {
			if message := pui.NewError.Get(); message != "" {
				ui.Text(message).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Danger), s.BreakAll(true))
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Justify(s.End)).Children(func() {
			kit.SecondaryButton(locales.CommonCancel()).Key("prompt-new-cancel").OnClick(pui.closeNew)
			kit.PrimaryButton(locales.PromptCreate()).Key("prompt-new-create").Disabled(pui.Creating.Get).OnClick(func() { createPrompt(st, hub) })
		})
	})
}
