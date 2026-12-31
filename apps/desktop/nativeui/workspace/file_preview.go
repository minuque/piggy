package workspace

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"path"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type FilePreviewKind int

const (
	PreviewKindText FilePreviewKind = iota
	PreviewKindMarkdown
	PreviewKindImage
	PreviewKindSVG
	PreviewKindTable
	PreviewKindMermaid
	PreviewKindHTML
	PreviewKindAudio
	PreviewKindVideo
)

const (
	MaxCSVRows            = 2000
	MaxCSVCols            = 64
	csvMinColWidth        = 84
	csvMaxColWidth        = 280
	csvRowNumColWidth     = 56
	csvColSampleLimit     = 100
	checkerTileSize       = 10
	previewMermaidMaxW    = 960
	previewTableRowHeight = 30
)

func classifyFilePreview(p string) FilePreviewKind {
	switch strings.ToLower(path.Ext(p)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".tif", ".tiff":
		return PreviewKindImage
	case ".svg":
		return PreviewKindSVG
	case ".csv", ".tsv":
		return PreviewKindTable
	case ".mmd", ".mermaid":
		return PreviewKindMermaid
	case ".md", ".markdown", ".mdx":
		return PreviewKindMarkdown
	case ".html", ".htm":
		return PreviewKindHTML
	}
	switch session.MediaKindOf(p) {
	case session.MediaSpeech:
		return PreviewKindAudio
	case session.MediaVideo:
		return PreviewKindVideo
	default:
		return PreviewKindText
	}
}

func isPreviewablePath(p string) bool {
	switch classifyFilePreview(p) {
	case PreviewKindMarkdown, PreviewKindSVG, PreviewKindTable, PreviewKindMermaid:
		return true
	default:
		return false
	}
}

func isMarkdownPath(p string) bool {
	return classifyFilePreview(p) == PreviewKindMarkdown
}

func delimitedRune(p string) rune {
	if strings.EqualFold(path.Ext(p), ".tsv") {
		return '\t'
	}
	return ','
}

type tableRow struct {
	num   int
	cells []string
}

type parsedTable struct {
	Headers        []string
	Rows           []tableRow
	ColCount       int
	ColWidths      []float32
	Fallback       bool
	FallbackReason string
}

func parseDelimitedTable(content string, delimiter rune) parsedTable {
	trimmed := strings.TrimPrefix(content, "\ufeff")
	if strings.TrimSpace(trimmed) == "" {
		return parsedTable{}
	}
	r := csv.NewReader(strings.NewReader(trimmed))
	r.Comma = delimiter
	r.LazyQuotes = true
	r.FieldsPerRecord = -1

	var headers []string
	var rows []tableRow
	totalRecords := 0
	maxCols := 0
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return parsedTable{
				Fallback:       true,
				FallbackReason: locales.WorkspaceCsvParseFailedBanner(),
			}
		}
		totalRecords++
		if totalRecords > MaxCSVRows || len(rec) > MaxCSVCols {
			return parsedTable{
				Fallback:       true,
				FallbackReason: locales.WorkspaceCsvFallbackBanner(MaxCSVRows, MaxCSVCols),
			}
		}
		if len(rec) > maxCols {
			maxCols = len(rec)
		}
		if totalRecords == 1 {
			headers = rec
		} else {
			rows = append(rows, tableRow{num: totalRecords - 1, cells: rec})
		}
	}
	if maxCols == 0 {
		return parsedTable{}
	}
	widths := make([]float32, maxCols)
	for col := range maxCols {
		units := 1
		if col < len(headers) {
			units = max(units, tableDisplayUnits(headers[col]))
		}
		limit := min(len(rows), csvColSampleLimit)
		for i := range limit {
			if col < len(rows[i].cells) {
				units = max(units, tableDisplayUnits(rows[i].cells[col]))
			}
		}
		est := float32(units*8 + 28)
		widths[col] = min(csvMaxColWidth, max(csvMinColWidth, est))
	}
	return parsedTable{
		Headers:   headers,
		Rows:      rows,
		ColCount:  maxCols,
		ColWidths: widths,
	}
}

func tableDisplayUnits(s string) int {
	units := 0
	for _, r := range s {
		if r > 0x7f {
			units += 2
		} else {
			units++
		}
	}
	return units
}

func drawCheckerboard(p *ui.Painter, r ui.Rect) {
	p.Fill(r, theme.MediaCheckerA, 0)
	vis := p.Visible()
	x0 := max(r.X, vis.X)
	y0 := max(r.Y, vis.Y)
	x1 := min(r.X+r.W, vis.X+vis.W)
	y1 := min(r.Y+r.H, vis.Y+vis.H)
	if x1 <= x0 || y1 <= y0 {
		return
	}
	startCol := int(math.Floor(float64((x0 - r.X) / checkerTileSize)))
	startRow := int(math.Floor(float64((y0 - r.Y) / checkerTileSize)))
	for row := startRow; ; row++ {
		ty := r.Y + float32(row)*checkerTileSize
		if ty >= y1 {
			break
		}
		th := min(float32(checkerTileSize), y1-ty)
		for col := startCol; ; col++ {
			tx := r.X + float32(col)*checkerTileSize
			if tx >= x1 {
				break
			}
			if (row+col)&1 == 1 {
				tw := min(float32(checkerTileSize), x1-tx)
				p.Fill(ui.Rect{X: tx, Y: ty, W: tw, H: th}, theme.MediaCheckerB, 0)
			}
		}
	}
}

func formatImageInfoBar(meta kit.PreviewImageMeta) string {
	parts := make([]string, 0, 3)
	if meta.Format != "" {
		parts = append(parts, meta.Format)
	}
	if meta.Width > 0 && meta.Height > 0 {
		parts = append(parts, fmt.Sprintf("%d × %d", meta.Width, meta.Height))
	}
	if meta.Size > 0 {
		parts = append(parts, kit.FormatSize(meta.Size))
	}
	return strings.Join(parts, " · ")
}

func viewPreviewImage(v *FileViewerState, prefix, activePath string) {
	src := v.ImageSrc.Get()
	meta := v.ImageMeta.Get()
	if src == nil {
		kit.EmptyState(kit.EmptyStateSpec{
			Key:    prefix + "-img-empty",
			Size:   kit.EmptyPage,
			Kind:   kit.EmptyFailed,
			Figure: hairline.Query,
			Title:  locales.WorkspaceImageDecodeFailed(),
		})
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
		stage := ui.Box().Key(prefix + "-img-stage:" + activePath).Style(
			style.Width(style.Fill),
			style.Grow(1),
			style.MinHeight(0),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Padding(theme.Space4),
			style.Overflow(style.Clip),
		)
		stage.Draw(drawCheckerboard)
		stage.Children(func() {
			ui.Image(func() ui.ImageSource { return src }).Fit(ui.Contain).Key(prefix + "-img:" + activePath).Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
			)
		})
		if info := formatImageInfoBar(meta); info != "" {
			ui.Row().Key(prefix + "-img-info").Style(
				style.Width(style.Fill),
				style.NoShrink(true),
				style.Justify(style.Center),
				style.Align(style.Center),
				style.Padding(theme.Space2, theme.Space4),
				style.Background(theme.SurfaceCard),
				style.BorderColor(theme.BorderSubtle),
				style.BorderWidth(1, 0, 0, 0),
			).Children(func() {
				ui.Text(info).Style(
					theme.Text(theme.TextSM),
					style.FontFeatures("tnum"),
					style.TextColor(style.Palette.TextMuted),
				)
			})
		}
	})
}

func viewPreviewMedia(ts *theme.ThemeState, v *FileViewerState, opts FileViewerOptions, prefix, activePath string, kind FilePreviewKind) {
	view := kit.MediaView{Stage: v.Media, Path: v.MediaPath.Get(), Open: opts.OpenPath, Fill: true}
	ui.Box().Key(prefix + "-media:" + activePath).Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Padding(theme.Space4),
	).Children(func() {
		if kind == PreviewKindVideo {
			kit.ViewVideo(ts, view)
			return
		}
		ui.OnCleanup(func() { view.Stage.StopAudio(view.Path) })
		kit.ViewAudio(ts, view)
	})
}

func viewPreviewSVG(v *FileViewerState, prefix, activePath, content string) {
	svgDoc, err := v.parseSVG(content)
	if err != nil || svgDoc == nil {
		kit.EmptyState(kit.EmptyStateSpec{
			Key:    prefix + "-svg-failed",
			Size:   kit.EmptyPage,
			Kind:   kit.EmptyFailed,
			Figure: hairline.Query,
			Title:  locales.WorkspaceSvgParseFailed(),
			Secondary: &kit.EmptyAction{
				Label:   locales.WorkspaceFileSource(),
				Key:     prefix + "-svg-to-source",
				OnClick: func() { v.SourceMode.Set(true) },
			},
		})
		return
	}
	stage := ui.Box().Key(prefix + "-svg-stage:" + activePath).Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Padding(theme.Space4),
		style.Overflow(style.Clip),
	)
	stage.Draw(drawCheckerboard)
	stage.Children(func() {
		ui.Image(svgDoc).Fit(ui.Contain).Key(prefix + "-svg:" + activePath).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		)
	})
}

func viewPreviewTable(ts *theme.ThemeState, prefix, activePath string, parsed parsedTable) {
	if parsed.ColCount == 0 {
		kit.EmptyState(kit.EmptyStateSpec{
			Key:    prefix + "-csv-empty",
			Size:   kit.EmptyPage,
			Kind:   kit.EmptyFirstUse,
			Figure: hairline.Riffle,
			Title:  locales.WorkspaceFilesEmptyTitle(),
		})
		return
	}
	cols := make([]ui.TableColumn, 0, parsed.ColCount+1)
	cols = append(cols, ui.TableColumn{
		ID:        "__row__",
		Title:     "#",
		Width:     csvRowNumColWidth,
		Align:     style.End,
		RowHeader: true,
		Frozen:    true,
		Fixed:     true,
	})
	for i := range parsed.ColCount {
		title := ""
		if i < len(parsed.Headers) {
			title = parsed.Headers[i]
		}
		if title == "" {
			title = "C" + strconv.Itoa(i+1)
		}
		cols = append(cols, ui.TableColumn{
			ID:       "c" + strconv.Itoa(i),
			Title:    title,
			Width:    parsed.ColWidths[i],
			MinWidth: csvMinColWidth,
		})
	}
	tbl := ui.Table(parsed.Rows, func(r tableRow) int { return r.num }, cols, func(r tableRow, col int) {
		if col == 0 {
			ui.Text(strconv.Itoa(r.num)).Style(
				style.Font(ts.MonoFont()),
				theme.Text(theme.TextXS),
				style.FontFeatures("tnum"),
				style.TextColor(style.Palette.TextMuted),
				style.SingleLine(true),
			)
			return
		}
		val := ""
		if idx := col - 1; idx < len(r.cells) {
			val = r.cells[idx]
		}
		ui.Text(val).Style(
			style.Font(ts.BodyFont()),
			theme.Text(theme.TextSM),
			style.TextColor(style.Palette.Text),
			style.SingleLine(true),
		)
	})
	tbl.RowHeight(previewTableRowHeight).
		Key(prefix + "-csv:" + activePath).
		Style(
			style.Width(style.Fill),
			style.Grow(1),
			style.MinHeight(0),
		)
}

func viewPreviewFallbackBanner(prefix, message string) {
	ui.Row().Key(prefix + "-csv-fallback").Style(
		style.Width(style.Fill),
		style.NoShrink(true),
		style.Align(style.Center),
		style.Gap(theme.Space2),
		style.Padding(theme.Space2, theme.Space3),
		style.Background(theme.WarningSubtle),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		theme.StaticIcon("triangle-alert", theme.IconMD, style.Palette.Warning).Style(theme.TextIcon(theme.TextSM))
		ui.Text(message).Style(
			theme.Text(theme.TextSM),
			style.TextColor(style.Palette.Warning),
		)
	})
}

func viewPreviewMermaid(ts *theme.ThemeState, v *FileViewerState, prefix, activePath, content string) {
	c := ui.Current()
	_ = c.Theme().Dark
	svgDoc, err := v.renderMermaid(content, ts.BodyFont())
	if err != nil {
		badge, detail := kit.FormatMermaidError(err)
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         prefix + "-mmd-failed",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFailed,
			Figure:      hairline.Query,
			Title:       badge,
			Description: detail,
			Secondary: &kit.EmptyAction{
				Label:   locales.WorkspaceFileSource(),
				Key:     prefix + "-mmd-to-source",
				OnClick: func() { v.SourceMode.Set(true) },
			},
		})
		return
	}
	if svgDoc == nil {
		kit.EmptyState(kit.EmptyStateSpec{
			Key:    prefix + "-mmd-empty",
			Size:   kit.EmptyPage,
			Kind:   kit.EmptyFirstUse,
			Figure: hairline.Riffle,
			Title:  locales.MermaidDiagram(),
		})
		return
	}
	w, h := svgDoc.Size()
	ui.ScrollView().Key(prefix + "-mmd-scroll:" + activePath).Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
	).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Justify(style.Center),
			style.Align(style.Center),
			style.Padding(theme.Space6, theme.Space5),
		).Children(func() {
			img := ui.Image(svgDoc).Fit(ui.Contain).Key(prefix + "-mmd:" + activePath)
			attrs := style.Of(style.MaxWidth(style.Percent(100)))
			if w > 0 && h > 0 {
				attrs = style.Of(attrs, style.Width(min(w, float32(previewMermaidMaxW))), style.Height(style.Auto), style.AspectRatio(w/h))
			}
			img.Style(attrs).Label(locales.MermaidDiagram())
		})
	})
}

func (v *FileViewerState) imageReader() func(string) (*ui.Bitmap, kit.PreviewImageMeta, string, error) {
	v.mu.Lock()
	fn := v.readImage
	v.mu.Unlock()
	if fn != nil {
		return fn
	}
	return kit.ReadPreviewImageFile
}

func (v *FileViewerState) parseSVG(content string) (*ui.SVG, error) {
	v.mu.Lock()
	if v.svgKey == content && (v.svgDoc != nil || v.svgErr != nil) {
		doc, err := v.svgDoc, v.svgErr
		v.mu.Unlock()
		return doc, err
	}
	v.mu.Unlock()
	doc, err := ui.ParseSVG([]byte(content))
	v.mu.Lock()
	v.svgKey = content
	v.svgDoc = doc
	v.svgErr = err
	v.mu.Unlock()
	return doc, err
}

func (v *FileViewerState) renderMermaid(content, font string) (*ui.SVG, error) {
	v.mu.Lock()
	cache := v.mermaidCache
	v.mu.Unlock()
	if cache == nil {
		cache = kit.NewMermaidCache(8)
	}
	return cache.Render("mermaid", content, font, 0)
}
