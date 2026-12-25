package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (st *State) syncReplying(hub *session.Hub) {
	replying := hub.WaitingGenui().CallID != ""
	if replying == st.ReplyingSig.Peek() {
		return
	}
	st.ReplyingSig.Set(replying)
	if trig := st.Trigger.Peek(); replying && trig != nil && trig.Kind == "slash" {
		st.CloseMenu()
	}
	if _, _, shell := stripShellPrefix(hub.Draft); shell && !st.Answering() {
		st.setDoc(hub.Draft)
		end := st.Doc.Text().Len()
		st.Doc.SetSelection(end, end)
	}
}

func (st *State) replies() bool {
	return st.ReplyingSig.Get() && !st.EditingQueueSig.Get()
}

func viewReplyActions(ts *theme.ThemeState, st *State, hub *session.Hub, hasPayload func() bool) {
	ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.Show(hasPayload, func() {
			viewSendButton(ts, "send-btn", "send", locales.ComposerReply, func() bool { return !st.DisabledSig.Get() && !hub.HasFailedAttachments() }, func() {
				hub.SubmitTextWithMode(st.Draft(), false)
				st.GuardSend()
			})
		})
		viewStopButton(ts, st, hub)
	})
}
