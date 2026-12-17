package main

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

const maxSyntaxBytes = 2 << 20

// Reconsider the tokenizer only on rename, reload or a size boundary crossing.
func (p *page) updateSyntax(path string) {
	b := p.edit.Buffer
	if path != "" && b.Len() > maxSyntaxBytes {
		path = ""
	}
	if path == p.syntaxPath {
		return
	}
	p.syntaxPath = path
	switch strings.ToLower(filepath.Ext(path)) {
	case ".txt", ".log":
		b.SetLanguage(linkLanguage)
		return
	case ".mdown":
		path = "document.md"
	}
	if path != "" {
		if lang := editor.LanguageFor(path); lang != nil && lang.Tokenizer != nil {
			// Use only the lexer so Tab and indentation keep Tacode's behavior.
			b.SetLanguage(&editor.Language{Name: lang.Name, HardTabs: true, Tokenizer: linkedSyntax{lang.Tokenizer}})
			return
		}
	}
	b.SetLanguage(linkLanguage)
}

type linkedSyntax struct{ editor.Tokenizer }

func (s linkedSyntax) Tokenize(line string, state uint64, dst []editor.Token) ([]editor.Token, uint64) {
	if !strings.Contains(line, "://") {
		return s.Tokenizer.Tokenize(line, state, dst)
	}
	// Lex the whole line first so URLs never interrupt multiline lexer state.
	tokens, next := s.Tokenizer.Tokenize(line, state, nil)
	pos := 0
	linksIn(line, func(start, end int) {
		for len(tokens) > 0 && tokens[0].End <= start {
			dst = append(dst, tokens[0])
			pos, tokens = tokens[0].End, tokens[1:]
		}
		if pos < start {
			kind := editor.TokenText
			if len(tokens) > 0 {
				kind = tokens[0].Kind
			}
			dst = append(dst, editor.Token{End: start, Kind: kind})
		}
		dst = append(dst, editor.Token{End: end, Kind: editor.TokenLink})
		pos = end
		for len(tokens) > 0 && tokens[0].End <= end {
			tokens = tokens[1:]
		}
	})
	return append(dst, tokens...), next
}
