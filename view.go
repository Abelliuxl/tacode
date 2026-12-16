package main

import (
	"embed"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

const barHeight = 46

//go:embed assets/*-64.png assets/fonts/*.ttf
var assets embed.FS

func icon(file string) *ui.Bitmap {
	data, err := assets.ReadFile("assets/" + file + "-64.png")
	if err != nil {
		panic(err)
	}
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return bitmap
}

func glyph(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	appIcon      = icon("Tacode")
	textIcon     = icon("TXT")
	mdIcon       = icon("MD")
	copyGlyph    = glyph(`<rect x="8" y="8" width="12" height="13.5" rx="2.4"/><path d="M15.8 5.3V5A2.5 2.5 0 0 0 13.3 2.5H6.5A2.5 2.5 0 0 0 4 5v8a2.5 2.5 0 0 0 2 2.45"/>`)
	previewGlyph = glyph(`<path d="M1.7 12s3.5-7 10.3-7 10.3 7 10.3 7-3.5 7-10.3 7S1.7 12 1.7 12Z"/><circle cx="12" cy="12" r="3.4"/>`)
	checkGlyph   = glyph(`<path d="M4 12.5l5.2 5.1L20 6.4" stroke-width="2.4"/>`)
	errorGlyph   = glyph(`<circle cx="12" cy="12" r="9"/><path d="M12 7v6m0 3v.35" stroke-width="2.1"/>`)
)

func titleIcon(path string) *ui.Bitmap {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".mdown", ".markdown", ".mkd":
		return mdIcon
	case ".txt", ".text", ".log":
		return textIcon
	}
	return appIcon
}

type page struct {
	edit           *editor.State
	tabs           tabLayout
	linkPress      *ui.InputEvent
	preview        bool
	renderedSource string
	markdown       *markdown.Options
	copyUntil      time.Time
	copyFailed     bool
	focusEditor    bool
}

func newPage(b *editor.Buffer) *page {
	p := &page{}
	p.load(b)
	return p
}

func (p *page) load(b *editor.Buffer) {
	font := editorFont(defaultFamily)
	if p.edit != nil {
		font = p.edit.Font
	}
	p.tabs = tabLayout{}
	p.edit = &editor.State{
		Buffer: b, Font: font, LineHeight: 1.6,
		Label: "正文", SoftWrap: true, TabSize: tabSize, Whitespace: editor.WhitespaceNone,
		NoAutoClose: true, NoFolding: true, NoIndentGuides: true, NoScrollPastEnd: true,
		LineNumbers: editor.LineNumbersOn, GutterDigits: 3,
	}
	p.setPreview(p.preview)
}

func (p *page) setPreview(show bool) {
	p.preview = show
	if show {
		p.renderedSource = p.edit.Buffer.String()
		p.markdown = &markdown.Options{WrapCode: true}
	} else {
		p.renderedSource = ""
		p.markdown = nil
		p.focusEditor = true
	}
}

type palette struct {
	paper, ink, number, current, accent, url                    ui.Color
	top, bottom, edge, buttonTop, buttonBottom, outline, symbol ui.Color
}

func colors(dark bool) palette {
	if dark {
		return palette{
			paper: ui.Hex("#202326"), ink: ui.Hex("#e5e7ea"), number: ui.Hex("#8a919b"),
			current: ui.Hex("#2b3034"), accent: ui.Hex("#68cdc5"), url: ui.Hex("#71baff"),
			top: ui.Hex("#444749"), bottom: ui.Hex("#333638"), edge: ui.Hex("#131517"),
			buttonTop: ui.Hex("#606264"), buttonBottom: ui.Hex("#484b4e"), outline: ui.Hex("#26292b"), symbol: ui.Hex("#f0f1f3"),
		}
	}
	return palette{
		paper: ui.Hex("#fffefa"), ink: ui.Hex("#24292c"), number: ui.Hex("#93999f"),
		current: ui.Hex("#f2f6f5"), accent: ui.Hex("#087a77"), url: ui.Hex("#086cc1"),
		top: ui.Hex("#f8f8f8"), bottom: ui.Hex("#dedfe0"), edge: ui.Hex("#b9bbbd"),
		buttonTop: ui.Hex("#ffffff"), buttonBottom: ui.Hex("#ececed"), outline: ui.Hex("#c2c3c5"), symbol: ui.Hex("#373b3e"),
	}
}

func (p *page) draw(c *ui.Context, state mygo.DocumentState) {
	pal := colors(c.Theme().Dark)
	ui.Column(c).Fill().Background(pal.paper).Children(func() {
		p.toolbar(c, state, pal)
		if p.preview {
			p.reader(c, pal, state.Path)
			return
		}
		style := &editor.Theme{
			Background: pal.paper, Text: pal.ink, LineNumber: pal.number, ActiveLineNumber: pal.accent,
			ActiveLine: pal.current, Cursor: pal.accent,
		}
		style.Tokens[editor.TokenLink] = editor.TokenStyle{Color: pal.url}
		p.edit.Theme = style
		services := c.Services()
		p.edit.OnInput = func(ev ui.InputEvent) bool {
			if link := p.clickedLink(ev); link != "" {
				services.OpenURL(link)
			}
			return false
		}
		p.tabs.update(p.edit)
		e := editor.View(c.Key("source"), p.edit).Grow(1).MinHeight(0).FillWidth().Margin(12, 0, 8, 0)
		e.DrawOver(func(*ui.Painter, ui.Rect) {
			if !p.tabs.covers(p.edit) {
				services.Invalidate()
			}
		})
		if p.focusEditor {
			e.Focus()
			p.focusEditor = false
		}
	})
}

func (p *page) reader(c *ui.Context, pal palette, path string) {
	md := p.markdown
	md.Theme = &markdown.Theme{
		Font: p.edit.Font.Family, CodeFont: p.edit.Font.Family, FontSize: p.edit.Font.Size, LineHeight: 1.6,
		CodeSize: 1, Text: pal.ink, Link: pal.url, QuoteBar: pal.accent,
	}
	if path != "" {
		md.LoadImage = localImages(filepath.Dir(path))
	}
	w, _ := c.Size()
	padding := min(44, max(20, w*0.055))
	ui.Scroll(c.Key("preview")).Grow(1).MinHeight(0).FillWidth().Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).FontFeatures(p.edit.Font.Features).Padding(24, padding, 44).Children(func() {
			markdown.View(c, p.renderedSource, md).FillWidth().MaxWidth(760)
		})
	})
}

func (p *page) toolbar(c *ui.Context, state mygo.DocumentState, pal palette) {
	bar := c.TitleBar()
	reserve := max(98, bar.Left+8, bar.Right+98)
	ui.Row(c).Height(barHeight).Shrink(0).AlignItems(ui.Center).
		Gradient(pal.top, pal.bottom, 180).BorderWidth(0, 0, 1, 0).BorderColor(pal.edge).Children(func() {
		ui.Row(c).FillHeight().Grow(1).MinWidth(0).Padding(0, reserve).Gap(5).
			Justify(ui.Center).AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Image(c, titleIcon(state.Path)).Size(20, 20).Shrink(0)
			ui.Text(c, state.Name).FontSize(13).FontWeight(600).TextColor(pal.ink).
				SingleLine().TruncateMiddle().MinWidth(0).Shrink(1).Tooltip(state.Path)
			var note string
			switch {
			case state.Conflict:
				note = "磁盘文件已更改"
			case state.Deleted:
				note = "文件已移除"
			case state.ReadOnly:
				note = "只读"
			case state.Edited:
				note = "未保存"
			}
			if note != "" {
				ui.Text(c, note).FontSize(12).TextColor(pal.symbol.Alpha(.8)).SingleLine().Shrink(0)
			}
		})
		ui.Row(c).Absolute().Top(9).Right(bar.Right + 12).Gap(6).Children(func() {
			icon, label := copyGlyph, "复制全部内容"
			if left := p.copyUntil.Sub(c.Now()); left > 0 {
				c.After(left)
				icon, label = checkGlyph, "已复制"
				if p.copyFailed {
					icon, label = errorGlyph, "复制失败，请重试"
				}
			}
			if toolButton(c.Key("copy"), pal, icon, label, false) {
				c.WriteClipboardThen(p.edit.Buffer.String(), func(err error) {
					p.copyFailed = err != nil
					p.copyUntil = time.Now().Add(1100 * time.Millisecond)
				})
			}
			label = "预览 Markdown"
			if p.preview {
				label = "返回编辑"
			}
			if toolButton(c.Key("preview-toggle"), pal, previewGlyph, label, p.preview) {
				p.setPreview(!p.preview)
			}
		})
	})
}

func toolButton(c *ui.Context, pal palette, icon *ui.SVG, label string, active bool) bool {
	b := ui.ButtonBase(c).Size(36, 27).Radius(6).Center().KeepFocus().Label(label).Tooltip(label)
	var down float32
	if b.Pressed() {
		down = 1
	}
	press := b.Animate("press", down, 115*time.Millisecond)
	top, bottom, edge, ink := pal.buttonTop, pal.buttonBottom, pal.outline, pal.symbol
	if active {
		top, bottom, edge, ink = ui.Hex("#308e8b"), ui.Hex("#116c6b"), ui.Hex("#145e60"), ui.Hex("#ffffff")
	} else if icon == checkGlyph {
		ink = pal.accent
	} else if icon == errorGlyph {
		ink = c.Theme().Danger
	} else if b.Hovered() {
		top, bottom = top.Mix(pal.accent, .06), bottom.Mix(pal.accent, .06)
	}
	shade := ui.Hex("#000000")
	b.Gradient(top.Mix(shade, .13*press), bottom.Mix(shade, .06*press), 180).
		Border(1, edge).Shadow(0, 1, 1, 0, shade.Alpha(.09)).Scale(1-.07*press, 1-.07*press).
		Children(func() { ui.Icon(c, icon).Size(18, 18).TextColor(ink) })
	return b.Clicked()
}
