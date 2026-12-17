package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestSyntaxSelection(t *testing.T) {
	p := newPage(newText("package main").buffer)
	for _, tc := range []struct{ path, want string }{
		{"", "Text"}, {"main.go", "Go"}, {"app.TS", "TypeScript"},
		{"notes.mdown", "Markdown"}, {"out.log", "Text"}, {"x.txt", "Text"},
		{"main.go", "Go"}, {"x.unknown123", "Text"},
	} {
		p.updateSyntax(tc.path)
		b := p.edit.Buffer
		lang := b.Language()
		if lang.Name != tc.want || !lang.HardTabs || b.Modified() {
			t.Fatalf("%q: got %q, modified=%v", tc.path, lang.Name, b.Modified())
		}
		p.updateSyntax(tc.path)
		if b.Language() != lang {
			t.Fatal("replaced language on unchanged frame")
		}
	}
	p.updateSyntax("main.go")
	b := newText(strings.Repeat("x", maxSyntaxBytes)).buffer
	p.load(b)
	p.updateSyntax("main.go")
	if b.Language().Name != "Go" {
		t.Fatal("reload at size limit lost syntax")
	}
	b.Edit(editor.Edit{Text: "x"})
	p.updateSyntax("main.go")
	if b.Language() != linkLanguage || !b.Undo() {
		t.Fatal("large document fallback or undo failed")
	}
	p.updateSyntax("main.go")
	if b.Language().Name != "Go" {
		t.Fatal("undo did not restore highlighting")
	}
}

func TestSyntaxLinks(t *testing.T) {
	p := newPage(newText("").buffer)
	p.updateSyntax("main.go")
	lexer := p.edit.Buffer.Language().Tokenizer
	line := "var x = 1 /* 中文 https://example.org/a and https://example.org/b !"
	tokens, state := lexer.Tokenize(line, 0, nil)
	_, want := editor.LanguageFor("main.go").Tokenizer.Tokenize(line, 0, nil)
	if state == 0 || state != want || tokens[0].Kind != editor.TokenKeyword {
		t.Fatalf("lost lexer state or keyword: %v, %d", tokens, state)
	}
	start, links := 0, 0
	for _, token := range tokens {
		if token.End <= start || token.End > len(line) {
			t.Fatalf("invalid token range: %v", tokens)
		}
		if token.Kind == editor.TokenLink {
			links++
			if got := line[start:token.End]; got != "https://example.org/a" && got != "https://example.org/b" {
				t.Fatalf("wrong URL: %q", got)
			}
		}
		start = token.End
	}
	if links != 2 || start != len(line) || tokens[len(tokens)-1].Kind != editor.TokenComment {
		t.Fatalf("incorrect link overlay: %v", tokens)
	}
}

func TestSyntaxRendering(t *testing.T) {
	p := newPage(newText("package main\nfunc main() {}").buffer)
	screen := ui.NewTester(func(c *ui.Context) {
		p.draw(c, mygo.DocumentState{Name: "main.go", Path: "/tmp/main.go"})
	}, 640, 320)
	for _, dark := range []bool{false, true} {
		screen.SetDark(dark)
		screen.Frame()
		img := screen.Image()
		want := editor.DefaultTheme(appTheme(dark)).TokenColor(editor.TokenKeyword)
		found := false
		for y := int(barHeight); y < img.Bounds().Max.Y && !found; y++ {
			for x := 0; x < img.Bounds().Max.X; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if uint8(r>>8) == want.R && uint8(g>>8) == want.G && uint8(b>>8) == want.B {
					found = true
					break
				}
			}
		}
		if !found {
			t.Errorf("missing keyword color %v (dark=%v)", want, dark)
		}
	}
}
