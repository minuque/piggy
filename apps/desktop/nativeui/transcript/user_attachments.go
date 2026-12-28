package transcript

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewUserAttachments(st *State, key string, images []gateway.ContentPart, files []session.AttachedFile, alignEnd bool) {
	row := ui.Row().Key("attachments:"+key).Style(style.Gap(theme.Space2), style.Wrap(true), style.MaxWidth(style.Fill))
	if alignEnd {
		row.Style(style.Justify(style.End))
	}
	row.Children(func() {
		if len(images) > 0 {
			viewImageThumbnails(st, key+":img", images, locales.ImageLabel(), kit.FileCardHeight, kit.FileCardHeight, ui.Cover, alignEnd)
		}
		for i, f := range files {
			dest := userPartDest("attachment", f.Path)
			kit.FileCard(ui.ButtonBase().Key(fmt.Sprintf("file:%s:%d", key, i)).Label(f.Name).Tooltip(f.Path).
				Style(style.Cursor(style.CursorPointer), style.Hover(style.Background(style.Palette.SurfaceHover))).
				OnClick(func() { st.openPartLink(dest) }),
				kit.FileCardSpec{Name: f.Name, Detail: kit.FileDetail(f.Name, f.Size)})
		}
	})
}
