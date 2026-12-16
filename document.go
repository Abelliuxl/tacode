package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
)

const utf8BOM = "\xef\xbb\xbf"

// The window owns the live buffer. Disk and recovery writes only see the
// immutable snapshot captured at the time of the edit.
type fileVersion struct {
	buffer *editor.Buffer
	text   editor.Snapshot
	bom    bool
	ending string // "" for mixed endings
}

func (v *fileVersion) capture() {
	v.text = v.buffer.Snapshot()
	v.ending = v.buffer.LineEnding()
	if v.buffer.MixedLineEndings() {
		v.ending = ""
	}
}

func newText(text string) fileVersion {
	hasBOM := strings.HasPrefix(text, utf8BOM)
	buffer := editor.NewBuffer(strings.TrimPrefix(text, utf8BOM))
	buffer.SetLanguage(linkLanguage)
	v := fileVersion{buffer: buffer, bom: hasBOM}
	v.capture()
	return v
}

var errInvalidText = errors.New("文件不是有效的 UTF-8 文本，请先转换编码再打开。")

// Reject binary files as soon as a NUL appears. Only validate UTF-8 once
// the text is complete, since a read may end partway through a character.
func readText(r io.Reader) (fileVersion, error) {
	var data strings.Builder
	var chunk [16 << 10]byte
	for {
		n, err := r.Read(chunk[:])
		if bytes.IndexByte(chunk[:n], 0) >= 0 {
			return fileVersion{}, errInvalidText
		}
		data.Write(chunk[:n])
		if err == io.EOF {
			break
		}
		if err != nil {
			return fileVersion{}, err
		}
	}
	if !utf8.ValidString(data.String()) {
		return fileVersion{}, errInvalidText
	}
	return newText(data.String()), nil
}

func writeText(w io.Writer, v fileVersion) error {
	if v.bom {
		if _, err := io.WriteString(w, utf8BOM); err != nil {
			return err
		}
	}
	_, err := v.text.WriteTo(w)
	return err
}

func sameText(a, b fileVersion) bool {
	if a.bom != b.bom || a.ending != b.ending || a.text.Len() != b.text.Len() || a.text.LineCount() != b.text.LineCount() {
		return false
	}
	// Compare equal-length edits without allocating two whole strings.
	pos, equal := 0, true
	a.text.Chunks(0, a.text.Len(), func(part string) bool {
		b.text.Chunks(pos, pos+len(part), func(other string) bool {
			equal = part[:len(other)] == other
			pos += len(other)
			part = part[len(other):]
			return equal
		})
		return equal
	})
	if !equal || a.ending != "" {
		return equal
	}
	// Identical text with mixed line endings may still differ on disk.
	var left, right strings.Builder
	a.text.WriteTo(&left)
	b.text.WriteTo(&right)
	return left.String() == right.String()
}
