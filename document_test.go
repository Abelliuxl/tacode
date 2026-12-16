package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestRoundTrip(t *testing.T) {
	for _, src := range []string{"", "你好 🌱\n", utf8BOM + "第一行\r\n第二行\n\r末尾", "only\rreturns", "a\r\nb\r\n", strings.Repeat("a", 16383) + "中"} {
		got, err := readText(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(got.buffer.String(), utf8BOM) {
			t.Fatal("BOM was exposed as editable text")
		}
		// A delayed save must not include changes made after the snapshot.
		got.buffer.Edit(editor.Edit{Text: "前言"})
		var out bytes.Buffer
		if err := writeText(&out, got); err != nil || out.String() != src {
			t.Fatalf("round trip of %q gave %q, %v", src, out.String(), err)
		}
		changed := got
		changed.capture()
		if sameText(got, changed) {
			t.Fatal("edit did not register")
		}
		got.buffer.Undo()
		changed.capture()
		if !sameText(got, changed) {
			t.Fatal("undo did not restore the saved state")
		}
	}
	if sameText(newText("a\r\n"), newText("a\n")) || sameText(newText("ab"), newText("ac")) {
		t.Fatal("missed same-length change")
	}
}

func TestRejectInvalidText(t *testing.T) {
	large := strings.NewReader("\x00" + strings.Repeat("a", 1<<20))
	if _, err := readText(large); err == nil || large.Len() == 0 {
		t.Fatal("did not stop early on binary data")
	}
	for _, src := range []string{"\x00\x01", "\xff\xfehello", "abc\xc1"} {
		if _, err := readText(strings.NewReader(src)); err == nil {
			t.Fatalf("accepted invalid text %q", src)
		}
	}
}

func TestLinkRanges(t *testing.T) {
	for _, tc := range []struct {
		line string
		want string
	}{
		{"请看 https://example.org/示例。还有 http://127.0.0.1:3000/path?x=1&y=2#end！", "https://example.org/示例 http://127.0.0.1:3000/path?x=1&y=2#end"},
		{"[笔记](https://example.net/Go_(language))", "https://example.net/Go_(language)"},
		{"<HTTPS://EXAMPLE.NET> 或者 `http://[::1]:8080`", "HTTPS://EXAMPLE.NET http://[::1]:8080"},
		{"abcHTTPS://invalid https:///missing file:///tmp/data javascript:alert() https://", ""},
	} {
		var got []string
		last := 0
		tokens, _ := highlightLinks(tc.line, 0, nil)
		text := newText("开始 👋\n" + tc.line).text
		for _, tok := range tokens {
			if tok.Kind == editor.TokenLink {
				want := tc.line[last:tok.End]
				got = append(got, want)
				if link := linkAt(text, text.LineStart(1)+last); link != want {
					t.Errorf("link at %d was %s, want %s", last, link, want)
				}
			}
			last = tok.End
		}
		if last != len(tc.line) || strings.Join(got, " ") != tc.want {
			t.Errorf("highlighted %q, expected %q", got, tc.want)
		}
	}
}
