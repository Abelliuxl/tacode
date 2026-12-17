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

const barHeight = 38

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
	return ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	appIcon      = icon("Tacode")
	textIcon     = icon("TXT")
	mdIcon       = icon("MD")
	copyGlyph    = glyph(`<rect x="8.5" y="8.5" width="11.5" height="12.5" rx="2.2"/><path d="M15.5 5.5V5a2.2 2.2 0 0 0-2.2-2.2H6.7A2.2 2.2 0 0 0 4.5 5v8.2a2.2 2.2 0 0 0 1.8 2.16"/>`)
	previewGlyph = glyph(`<path d="M2 12s3.5-6.5 10-6.5S22 12 22 12s-3.5 6.5-10 6.5S2 12 2 12Z"/><circle cx="12" cy="12" r="3.1"/>`)
	checkGlyph   = glyph(`<path d="M4.5 12.5l5 5L19.5 6.5" stroke-width="2.1"/>`)
	errorGlyph   = glyph(`<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5v5.5m0 3v.35" stroke-width="1.9"/>`)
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
	syntaxPath     string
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
	p.syntaxPath = ""
	p.edit = &editor.State{
		Buffer: b, Font: font, LineHeight: 1.65,
		Label: "正文", SoftWrap: true, TabSize: tabSize, Whitespace: editor.WhitespaceNone,
		NoAutoClose: true, NoFolding: true, NoIndentGuides: true, NoScrollPastEnd: true,
		LineNumbers: editor.LineNumbersOn, GutterDigits: 2,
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
	paper, chrome, divider                                     ui.Color
	ink, muted, number, activeNumber, current, accent, url     ui.Color
	symbol, btnHover, btnPress, activeBg, activeBorder, warnBg ui.Color
	warnInk                                                    ui.Color
}

func colors(dark bool) palette {
	if dark {
		return palette{
			paper: ui.Hex("#1c1e20"), chrome: ui.Hex("#232629"), divider: ui.Hex("#2e3236"),
			ink: ui.Hex("#e4e6e9"), muted: ui.Hex("#8d949c"), number: ui.Hex("#525860"),
			activeNumber: ui.Hex("#63c2ba"), current: ui.Hex("#23272b"),
			accent: ui.Hex("#5ec0b8"), url: ui.Hex("#6cb4e8"),
			symbol: ui.Hex("#adb3ba"), btnHover: ui.RGBA(255, 255, 255, 0.08),
			btnPress: ui.RGBA(255, 255, 255, 0.13), activeBg: ui.RGBA(94, 192, 184, 0.16),
			activeBorder: ui.RGBA(94, 192, 184, 0.30),
			warnBg:       ui.RGBA(245, 179, 66, 0.16), warnInk: ui.Hex("#f0bd63"),
		}
	}
	return palette{
		paper: ui.Hex("#fdfcf8"), chrome: ui.Hex("#f5f3ec"), divider: ui.Hex("#e5e1d7"),
		ink: ui.Hex("#24282b"), muted: ui.Hex("#6c7278"), number: ui.Hex("#b0aba0"),
		activeNumber: ui.Hex("#0d7471"), current: ui.Hex("#f4f1e8"),
		accent: ui.Hex("#0d7471"), url: ui.Hex("#0b6682"),
		symbol: ui.Hex("#52585e"), btnHover: ui.RGBA(36, 40, 43, 0.065),
		btnPress: ui.RGBA(36, 40, 43, 0.115), activeBg: ui.RGBA(13, 116, 113, 0.11),
		activeBorder: ui.RGBA(13, 116, 113, 0.24),
		warnBg:       ui.RGBA(180, 112, 18, 0.11), warnInk: ui.Hex("#9a5b0c"),
	}
}

func appTheme(dark bool) *ui.Theme {
	pal := colors(dark)
	var t ui.Theme
	if dark {
		t = *ui.DarkTheme()
		t.Surface = ui.Hex("#262a2e")
		t.SurfaceHover = ui.Hex("#2f3439")
		t.SurfacePressed = ui.Hex("#383e44")
		t.Border = ui.Hex("#383d42")
		t.AccentHover = ui.Hex("#74ccc5")
		t.AccentPressed = ui.Hex("#48aba3")
		t.AccentText = ui.Hex("#111a19")
		t.Selection = ui.RGBA(94, 192, 184, 0.24)
		t.Focus = ui.RGBA(94, 192, 184, 0.50)
		t.Scrollbar = ui.RGBA(255, 255, 255, 0.24)
	} else {
		t = *ui.LightTheme()
		t.Surface = ui.Hex("#f5f3ec")
		t.SurfaceHover = ui.Hex("#ece8de")
		t.SurfacePressed = ui.Hex("#e2ddd1")
		t.Border = ui.Hex("#dcd7cb")
		t.AccentHover = ui.Hex("#0a605e")
		t.AccentPressed = ui.Hex("#084e4c")
		t.AccentText = ui.Hex("#ffffff")
		t.Selection = ui.RGBA(13, 116, 113, 0.18)
		t.Focus = ui.RGBA(13, 116, 113, 0.42)
		t.Scrollbar = ui.RGBA(36, 40, 43, 0.22)
	}
	t.Background = pal.paper
	t.Text = pal.ink
	t.TextMuted = pal.muted
	t.Accent = pal.accent
	t.Inverse = pal.ink
	t.InverseText = pal.paper
	return &t
}

func (p *page) draw(c *ui.Context, state mygo.DocumentState) {
	p.updateSyntax(state.Path)
	dark := c.Theme().Dark
	c.SetTheme(appTheme(dark))
	pal := colors(dark)
	ui.Column(c).Fill().Background(pal.paper).Children(func() {
		p.toolbar(c, state, pal)
		if p.preview {
			p.reader(c, pal, state.Path)
			return
		}
		style := &editor.Theme{
			Background: pal.paper, Text: pal.ink, LineNumber: pal.number, ActiveLineNumber: pal.activeNumber,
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
		e := editor.View(c.Key("source"), p.edit).Grow(1).MinHeight(0).FillWidth().Margin(12, 0, 10, 6)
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
		Font: p.edit.Font.Family, CodeFont: p.edit.Font.Family,
		FontSize: p.edit.Font.Size, LineHeight: 1.72, CodeLineHeight: 1.52,
		CodeSize: 0.92, InlineCodeSize: 0.92,
		BlockSpacing: 0.85, ItemSpacing: 0.3,
		Text: pal.ink, Muted: pal.muted, Link: pal.url, Strong: pal.ink, StrongWeight: 600,
		QuoteBar: pal.accent.Alpha(0.55), QuoteBarWidth: 2.5, QuoteText: pal.muted,
		Rule:           pal.divider,
		CodeBackground: pal.ink.Alpha(0.055), CodeBlockBackground: pal.chrome,
		CodeBlockBorder: pal.divider, CodeBlockRadius: 8, CodeBlockPadding: 0.95,
		TableBorder: pal.divider, TableHeader: pal.chrome,
		Headings: [6]markdown.HeadingStyle{
			{Size: 1.55, Weight: 700, Color: pal.ink, Top: 1.2, Bottom: 0.55},
			{Size: 1.28, Weight: 650, Color: pal.ink, Top: 1.35, Bottom: 0.45},
			{Size: 1.12, Weight: 600, Color: pal.ink, Top: 1.2, Bottom: 0.4},
			{Size: 1.0, Weight: 600, Color: pal.ink, Top: 1.0, Bottom: 0.35},
			{Size: 0.94, Weight: 600, Color: pal.muted, Top: 0.9, Bottom: 0.3},
			{Size: 0.88, Weight: 600, Color: pal.muted, Top: 0.9, Bottom: 0.3},
		},
	}
	if path != "" {
		md.LoadImage = localImages(filepath.Dir(path))
	}
	w, _ := c.Size()
	padding := min(48, max(24, w*0.065))
	ui.Scroll(c.Key("preview")).Grow(1).MinHeight(0).FillWidth().Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).FontFeatures(p.edit.Font.Features).Padding(30, padding, 52).Children(func() {
			markdown.View(c, p.renderedSource, md).FillWidth().MaxWidth(680)
		})
	})
}

func (p *page) toolbar(c *ui.Context, state mygo.DocumentState, pal palette) {
	bar := c.TitleBar()
	active := c.WindowActive()
	fade := float32(1)
	if !active {
		fade = 0.55
	}
	reserve := max(84, bar.Left+8, bar.Right+82)
	ui.Row(c).Height(barHeight).Shrink(0).AlignItems(ui.Center).
		Background(pal.chrome).BorderWidth(0, 0, 1, 0).BorderColor(pal.divider).Children(func() {
		ui.Row(c).FillHeight().Grow(1).MinWidth(0).Padding(0, reserve).Gap(6).
			Justify(ui.Center).AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Image(c, titleIcon(state.Path)).Size(16, 16).Opacity(fade).Shrink(0)
			ui.Text(c, state.Name).FontSize(13).FontWeight(500).TextColor(pal.ink.Alpha(fade)).
				SingleLine().TruncateMiddle().MinWidth(0).Shrink(1).Tooltip(state.Path)
			var note string
			var warn bool
			switch {
			case state.Conflict:
				note, warn = "磁盘文件已更改", true
			case state.Deleted:
				note, warn = "文件已移除", true
			case state.ReadOnly:
				note = "只读"
			case state.Edited:
				note = "未保存"
			}
			if note != "" {
				bg, fg := pal.ink.Alpha(0.06*fade), pal.muted.Alpha(fade)
				if warn {
					bg, fg = pal.warnBg.Alpha(fade), pal.warnInk.Alpha(fade)
				}
				ui.Box(c).Padding(2, 6).Radius(4).Background(bg).Shrink(0).Children(func() {
					ui.Text(c, note).FontSize(11).FontWeight(500).TextColor(fg).SingleLine()
				})
			}
		})
		ui.Row(c).Absolute().Top((barHeight - 26) / 2).Right(bar.Right + 10).Gap(4).Children(func() {
			icon, label := copyGlyph, "复制全部内容"
			if left := p.copyUntil.Sub(c.Now()); left > 0 {
				c.After(left)
				icon, label = checkGlyph, "已复制"
				if p.copyFailed {
					icon, label = errorGlyph, "复制失败，请重试"
				}
			}
			if toolButton(c.Key("copy"), pal, icon, label, false, fade) {
				c.WriteClipboardThen(p.edit.Buffer.String(), func(err error) {
					p.copyFailed = err != nil
					p.copyUntil = time.Now().Add(1100 * time.Millisecond)
				})
			}
			label = "预览 Markdown"
			if p.preview {
				label = "返回编辑"
			}
			if toolButton(c.Key("preview-toggle"), pal, previewGlyph, label, p.preview, fade) {
				p.setPreview(!p.preview)
			}
		})
	})
}

func toolButton(c *ui.Context, pal palette, icon *ui.SVG, label string, active bool, fade float32) bool {
	b := ui.ButtonBase(c).Size(30, 26).Radius(6).Center().KeepFocus().Label(label).Tooltip(label)
	var down float32
	if b.Pressed() {
		down = 1
	}
	press := b.Animate("press", down, 100*time.Millisecond)
	bg, edge, ink := ui.Transparent, ui.Transparent, pal.symbol.Alpha(fade)
	if active {
		bg, edge, ink = pal.activeBg, pal.activeBorder, pal.accent.Alpha(fade)
		if b.Hovered() {
			bg = pal.accent.Alpha(0.18)
		}
	} else if icon == checkGlyph {
		bg, ink = pal.activeBg, pal.accent
	} else if icon == errorGlyph {
		ink = c.Theme().Danger
	} else if b.Hovered() {
		bg, ink = pal.btnHover, pal.ink
	}
	if b.Pressed() {
		if active {
			bg = pal.accent.Alpha(0.24)
		} else {
			bg = pal.btnPress
		}
	}
	b.Background(bg).Border(1, edge).Scale(1-.05*press, 1-.05*press).
		Children(func() { ui.Icon(c, icon).Size(15, 15).TextColor(ink) })
	return b.Clicked()
}
