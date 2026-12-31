package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewProjectInstructions(ts *theme.ThemeState, st *State, hub *session.Hub, cwd string) {
	files := st.ProjectInstructions
	if st.instructionCwd != cwd || len(files) == 0 {
		return
	}
	labels := make([]string, len(files))
	for i, f := range files {
		labels[i] = f.Name
		if !f.Exists {
			labels[i] += " " + locales.ProjectFileMissing()
		}
	}
	ui.DynamicOn(st.ProjectFile.Get, func(at int) {
		if at < 0 || at >= len(files) {
			at = 0
		}
		f := files[at]
		draft := st.instructionDraft(cwd, f)
		clean := func() bool { return !draft.dirty() }
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			kit.Segmented(st.ProjectFile, labels...).Key("proj-instr-file").Label(locales.ProjectInstructions())
			ui.Spacer()
			ui.Show(draft.dirty, func() {
				ui.Text(locales.ProjectFileModified()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				kit.SecondaryButton(locales.ProjectFileDiscard()).Key("proj-instr-discard").OnClick(func() {
					draft.Text.Set(draft.Base.Peek())
				})
			})
			kit.PrimaryButton(locales.CommonSave()).Key("proj-instr-save:" + f.ID).Disabled(clean).OnClick(func() {
				st.SaveProjectInstruction(hub, cwd, f.ID, draft.Text.Peek())
			})
		})
		kit.TextArea(draft.Text).
			Placeholder(locales.ProjectInstructionsPlaceholder()).
			Key("proj-instr:"+f.ID).
			Label(f.Name).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Font(ts.MonoFont), theme.Text(theme.TextMD), s.Padding(theme.Space3, theme.Space4))
		ui.Text(locales.ProjectFileReadHint()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
	})
}
