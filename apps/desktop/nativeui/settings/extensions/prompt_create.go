package extensions

import (
	"context"
	"errors"
	"net/http"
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

func (p *PromptsUIState) openNew() {
	p.NewName.Set("")
	p.NewError.Set("")
	p.NewOpen.Set(true)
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
	pui.Creating.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.PromptCreatePayload
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/prompt-settings", map[string]any{"scope": scope, "name": name}, &resp)
		hub.RunUI(func() {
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
			pui.NewOpen.Set(false)
			if st.Scope(hub) != scope {
				return
			}
			openPromptDetail(st, hub, resp.FilePath)
			st.ReloadTab(hub, true)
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
			kit.SecondaryButton(locales.CommonCancel()).Key("prompt-new-cancel").OnClick(func() { pui.NewOpen.Set(false) })
			kit.PrimaryButton(locales.PromptCreate()).Key("prompt-new-create").Disabled(pui.Creating.Get()).OnClick(func() { createPrompt(st, hub) })
		})
	})
}
