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
			filePath := f.Path
			dest := userPartDest("attachment", filePath)
			kit.FileCard(ui.ButtonBase().Key(fmt.Sprintf("file:%s:%d", key, i)).Label(f.Name).Tooltip(filePath).
				Style(style.Cursor(style.CursorPointer), style.Hover(style.Background(style.Palette.SurfaceHover))).
				ContextMenu(func(m *ui.Menu) {
					kit.StyleMenu(m)
					st.attachmentMenu(m, filePath)
				}).
				OnClick(func() { st.openPartLink(dest) }),
				kit.FileCardSpec{Name: f.Name, Detail: kit.FileDetail(f.Name, f.Size)})
		}
	})
}
