package main

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui/editor"
	"golang.org/x/text/width"
)

const tabSize = 4

// MyGo expands tabs by rune count. A Han glyph uses two cells, so the
// first tab after it can miss the column. Only change the displayed width
// of tabs, leaving their bytes, arrow-key behavior and undo history intact.
type tabLayout struct {
	version     uint64
	first, last int
	ready       bool
}

func (l *tabLayout) covers(st *editor.State) bool {
	first, last := st.VisibleLines()
	return l.ready && first >= l.first && last <= l.last
}

func (l *tabLayout) update(st *editor.State) {
	text := st.Buffer.Snapshot()
	if l.version == text.Version() && l.covers(st) {
		return
	}
	first, last := st.VisibleLines()
	l.first, l.last = max(0, first-24), last+24
	l.version, l.ready = text.Version(), true
	var tabs []editor.Replacement
	for n := l.first; n <= l.last && n < text.LineCount(); n++ {
		start, end := text.LineStart(n), text.LineEnd(n)
		// Most lines have no tabs. Check the rope directly so that long
		// lines need no temporary copies.
		hasTab := false
		text.Chunks(start, end, func(s string) bool {
			hasTab = strings.ContainsRune(s, '\t')
			return !hasTab
		})
		if !hasTab {
			continue
		}
		col, wide := 0, false
		for i, r := range text.Line(n) {
			if r == '\t' {
				w := tabSize - col%tabSize
				if wide {
					tabs = append(tabs, editor.Replacement{Start: start + i, End: start + i + 1, Text: "    "[:w]})
				}
				col += w
			} else if r < 128 {
				col++
			} else if unicode.Is(unicode.Mn, r) {
				wide = true
			} else {
				switch width.LookupRune(r).Kind() {
				case width.EastAsianWide, width.EastAsianFullwidth:
					col += 2
					wide = true
				default:
					col++
				}
			}
		}
	}
	st.SetReplacements(tabs)
}
