package main

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var linkLanguage = &editor.Language{
	Name: "Text", HardTabs: true,
	Tokenizer: editor.TokenizerFunc(highlightLinks),
}

// Work on one line at a time, using the editor's UTF-8 byte offsets for
// both token coloring and Command-click. Keep balanced parentheses in URLs.
var webLink = regexp.MustCompile("(?i)https?://[^\\s\\p{Z}<>\\x00-\\x1F\\x7F\"\x60\\\\，。！？、；：‘’“”【】（）《》「」]+")

func trimLink(s string) string {
	parens := strings.Count(s, ")") - strings.Count(s, "(")
	brackets := strings.Count(s, "]") - strings.Count(s, "[")
	braces := strings.Count(s, "}") - strings.Count(s, "{")
	for len(s) > 0 {
		switch s[len(s)-1] {
		case '.', ',', ';', ':', '?', '!', '\'', '*':
		case ')':
			if parens <= 0 {
				return s
			}
			parens--
		case ']':
			if brackets <= 0 {
				return s
			}
			brackets--
		case '}':
			if braces <= 0 {
				return s
			}
			braces--
		default:
			return s
		}
		s = s[:len(s)-1]
	}
	return s
}

func validLink(s string) bool {
	if !ui.SafeToOpen(s) {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != ""
}

func linksIn(line string, visit func(start, end int)) {
	if !strings.Contains(line, "://") {
		return
	}
	for _, m := range webLink.FindAllStringIndex(line, -1) {
		if m[0] > 0 {
			prev, _ := utf8.DecodeLastRuneInString(line[:m[0]])
			if prev >= 'a' && prev <= 'z' || prev >= 'A' && prev <= 'Z' || prev >= '0' && prev <= '9' || prev == '_' {
				continue
			}
		}
		s := trimLink(line[m[0]:m[1]])
		if validLink(s) {
			visit(m[0], m[0]+len(s))
		}
	}
}

func highlightLinks(line string, _ uint64, dst []editor.Token) ([]editor.Token, uint64) {
	last := 0
	linksIn(line, func(start, end int) {
		if start > last {
			dst = append(dst, editor.Token{End: start, Kind: editor.TokenText})
		}
		dst = append(dst, editor.Token{End: end, Kind: editor.TokenLink})
		last = end
	})
	if last < len(line) {
		dst = append(dst, editor.Token{End: len(line), Kind: editor.TokenText})
	}
	return dst, 0
}

func linkAt(text editor.Snapshot, offset int) string {
	p := text.Pos(offset)
	line := text.Line(p.Line)
	var link string
	linksIn(line, func(start, end int) {
		if start <= p.Col && p.Col < end {
			link = line[start:end]
		}
	})
	return link
}

// Let the editor hit-test the pointer and position its caret. Only launch
// a URL on release, never for a drag, the gutter or space after the line.
func (p *page) clickedLink(ev ui.InputEvent) string {
	switch ev.Kind {
	case ui.InputPointerDown:
		p.linkPress = nil
		if ev.Mods == ui.Cmd && ev.Button == 0 && ev.X >= p.edit.TextX() {
			p.linkPress = &ev
		}
	case ui.InputPointerUp:
		down := p.linkPress
		p.linkPress = nil
		if down == nil || ev.Canceled || ev.Button != 0 || ev.Mods != ui.Cmd || !p.edit.Selection().Empty() {
			break
		}
		dx, dy := ev.X-down.X, ev.Y-down.Y
		if dx*dx+dy*dy > 9 {
			break
		}
		off := p.edit.Cursor()
		caret, ok := p.edit.Rect(off)
		if !ok || down.Y < caret.Y || down.Y >= caret.Y+caret.H {
			break
		}
		if down.X < caret.X && off > 0 {
			off-- // right half of the last character before the caret
		}
		return linkAt(p.edit.Buffer.Snapshot(), off)
	}
	return ""
}
