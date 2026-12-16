package main

import "github.com/egoist/mygo/ui"

const (
	defaultFamily = "Tacode Mono"
	writingFont   = defaultFamily + ", Hiragino Sans GB, monospace"
)

func init() {
	for _, weight := range []string{"Regular", "Bold"} {
		data, err := assets.ReadFile("assets/fonts/TacodeMono-" + weight + ".ttf")
		if err != nil {
			panic(err)
		}
		if err := ui.RegisterFont(data, defaultFamily); err != nil {
			panic(err)
		}
	}
}

func editorFont(family string) ui.Font {
	stack := writingFont
	if family != "" && family != defaultFamily {
		stack = family + ", " + stack
	}
	// Keep full-width punctuation intact and avoid ligatures across cells.
	return ui.Font{Family: stack, Size: 16, Features: "liga=0,calt=0,kern=0"}
}

// Check the actual shaped advances, including fallback fonts. A font's
// monospaced flag alone says nothing about the width of its Han fallback.
func doubleWidth(font ui.Font) bool {
	glyphs := ui.Shape("iW09 中字", font)
	if len(glyphs) != 7 || glyphs[0].Advance <= 0 {
		return false
	}
	for i, g := range glyphs {
		want := glyphs[0].Advance
		if i >= 5 {
			want *= 2
		}
		if g.Advance != want {
			return false
		}
	}
	return true
}
