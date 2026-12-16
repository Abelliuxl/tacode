package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func testPage(src string) (*page, *ui.Tester) {
	p := newPage(newText(src).buffer)
	screen := ui.NewTester(func(c *ui.Context) {
		p.draw(c, mygo.DocumentState{Name: "海边散步.md", Path: "/tmp/海边散步.md", Edited: p.edit.Buffer.Modified()})
	}, 820, 520)
	screen.SetTitleBar(ui.TitleBar{Left: 76, Height: barHeight})
	return p, screen
}

func click(t *testing.T, screen *ui.Tester, label string) {
	t.Helper()
	if err := screen.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestEditing(t *testing.T) {
	p, screen := testPage("")
	screen.Type("笔记 📎")
	if got := p.edit.Buffer.String(); got != "笔记 📎" || !screen.HasText("未保存") {
		t.Fatalf("typing did not edit document: %q, %v", got, screen.Texts())
	}
	screen.Command("undo")
	if p.edit.Buffer.Len() != 0 || screen.HasText("未保存") {
		t.Fatal("undo did not clear unsaved indicator")
	}
	screen.Command("redo")
	click(t, screen, "复制全部内容")
	if screen.Clipboard() != "笔记 📎" || !screen.HasText("已复制") {
		t.Fatal("copy all failed", screen.Clipboard(), screen.Texts())
	}
	screen.Type(" after copy")
	if got := p.edit.Buffer.String(); got != "笔记 📎 after copy" {
		t.Errorf("typing lost focus after copy, got %q", got)
	}
	screen.Advance(2 * time.Second)
	if !screen.HasText("复制全部内容") || screen.FramePending() {
		t.Error("button should have stopped animating")
	}
}

func TestPreview(t *testing.T) {
	const src = "# 标题\n\n正文 **重点**\n\n- 列表\n\n[链接](https://example.org)"
	p, screen := testPage(src)
	if p.preview || p.markdown != nil || p.renderedSource != "" {
		t.Fatal("preview was not off at launch")
	}
	p.edit.Select(2, 2+len("标题"))
	screen.Frame()
	click(t, screen, "预览 Markdown")
	if !p.preview || !screen.HasText("标题") {
		t.Fatalf("no rendered heading: %v", screen.Texts())
	}
	screen.SetDark(true)
	click(t, screen, "复制全部内容")
	if screen.Clipboard() != src {
		t.Fatalf("expected full Markdown, got %q", screen.Clipboard())
	}
	click(t, screen, "返回编辑")
	if p.preview || p.markdown != nil || p.renderedSource != "" || p.edit.SelectedText() != "标题" {
		t.Fatalf("preview changed selection or retained source")
	}
	screen.Type("新标题")
	if p.edit.Buffer.String() != strings.Replace(src, "标题", "新标题", 1) {
		t.Error("did not return to editing")
	}
}

func TestCommandClick(t *testing.T) {
	const src = "中文正文\n[参考](https://example.org/notes?id=2)。"
	p, screen := testPage(src)
	box, ok := screen.Find("正文")
	if !ok {
		t.Fatal("no editor")
	}
	caret, ok := p.edit.Rect(strings.Index(src, "example"))
	if !ok {
		t.Fatal("no link location")
	}
	x, y := box.X+caret.X, box.Y+caret.Y+caret.H/2
	screen.ClickAt(x, y)
	screen.Advance(time.Second)
	screen.ClickAtWith(ui.Cmd, x, box.Y+12)
	if len(screen.OpenedURLs()) != 0 {
		t.Fatal("opened on non-link or normal click")
	}
	screen.ClickAtWith(ui.Cmd, x, y)
	if urls := screen.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.org/notes?id=2" {
		t.Fatalf("wanted one link activation, got %v", urls)
	}
}

func TestLayout(t *testing.T) {
	const src = "# 海边散步\n\n雨停了，下午沿着海岸线走了很远。\n\n## 随身带的东西\n\n- 一本空白笔记本\n- 铅笔和胶片相机\n- 一小盒 **薄荷糖**\n\n> 潮水退去的时候，礁石上会留下小小的水洼。\n\n参考路线：https://example.org/coast/walk\n"
	p, screen := testPage(src)
	save := func(file string) {
		if dir := os.Getenv("TACODE_SCREENSHOTS"); dir != "" {
			f, err := os.Create(filepath.Join(dir, file+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := png.Encode(f, screen.Image()); err != nil {
				t.Fatal(err)
			}
		}
	}
	save("light")
	p.edit.Run(editor.Find)
	screen.Frame()
	screen.Type("海边")
	save("find-light")
	screen.Key(0, ui.KeyEscape)
	screen.Frame()
	click(t, screen, "预览 Markdown")
	screen.Advance(time.Second)
	save("preview")
	screen.SetDark(true)
	save("dark-preview")
	click(t, screen, "返回编辑")
	screen.Advance(time.Second)
	save("dark")
	p.edit.Run(editor.Find)
	screen.Frame()
	save("find-dark")
	screen.Key(0, ui.KeyEscape)
	screen.Frame()
	screen.SetSize(344, 220)
	screen.Type("修改")
	save("narrow")
	for _, label := range []string{"正文", "复制全部内容", "预览 Markdown"} {
		r, ok := screen.Find(label)
		if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 344 || r.Y+r.H > 220 {
			t.Fatalf("%s outside window: %+v", label, r)
		}
	}
}

func TestColumnAlignment(t *testing.T) {
	// Measure actual caret positions after shaping each row. A fallback
	// font with a proportional Latin face can look close on a single pair
	// but cause columns to drift over a full line.
	for _, weight := range []int{400, 700} {
		rows := []string{"中文", "abcd", "iiii", "WWWW", "字ab", "a中b", "  字", "字  ", "0123", "!=()", "，。", "（）"}
		for i := range rows {
			rows[i] = strings.Repeat(rows[i], 12)
		}
		p, screen := testPage(strings.Join(rows, "\n"))
		p.edit.Font.Weight = weight
		screen.SetLocale("zh-Hans")
		for _, scale := range []float32{1, 2} {
			screen.SetScale(scale)
			origin, _ := p.edit.Rect(0)
			first, _ := p.edit.Rect(len("中"))
			han := first.X - origin.X
			doc := p.edit.Buffer.Snapshot()
			start := doc.LineStart(1)
			latin, _ := p.edit.Rect(start + 1)
			cell := latin.X - origin.X
			t.Logf("%s weight %d @%.0fx, Latin %.2f, Han %.2f", p.edit.Font.Family, weight, scale, cell, han)
			if cell <= 0 || han != 2*cell {
				t.Errorf("wanted two Latin cells per Han character")
			}
			for i, row := range rows {
				r, ok := p.edit.Rect(doc.LineEnd(i))
				if !ok || r.X-origin.X != 48*cell {
					t.Errorf("row %s: got %.2f, want %.2f", row, r.X-origin.X, 48*cell)
				}
			}
		}
	}
}

func TestTabStops(t *testing.T) {
	const text = "中\tA\tend\nab\tA\tend\n中文\tB\tend\nabcd\tB\tend"
	p, screen := testPage(text)
	s := p.edit.Buffer.Snapshot()
	for _, pair := range [][2]int{{0, 1}, {2, 3}} {
		a, _ := p.edit.Rect(s.LineEnd(pair[0]))
		b, _ := p.edit.Rect(s.LineEnd(pair[1]))
		if a.X != b.X {
			t.Errorf("misaligned tab stops on lines %v: %f and %f", pair, a.X, b.X)
		}
	}
	p.edit.Select(0, s.Len())
	screen.Command("copy")
	if screen.Clipboard() != text {
		t.Errorf("copy replaced literal tabs: %q", screen.Clipboard())
	}
}

func TestContextMenuAndSearch(t *testing.T) {
	p, screen := testPage("hello world")
	screen.SetLocale("zh-Hans")
	r, _ := screen.Find("正文")
	screen.RightClickAt(r.X+80, r.Y+10)
	if items := screen.Menu(); len(items) == 0 || strings.Contains(strings.Join(items, " "), "定义") {
		t.Fatalf("expected an editing menu, got %v", items)
	}
	screen.CloseMenu()
	p.edit.Run(editor.Find)
	screen.Frame()
	screen.Command("selectAll")
	screen.Type("world")
	if got := p.edit.SelectedText(); got != "world" {
		t.Errorf("search did not select the result: %q (buffer %q)", got, p.edit.Buffer.String())
	}
}

func TestPreviewImages(t *testing.T) {
	load := localImages("assets")
	if _, err := load("MD-64.png"); err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{"https://example.org/x.png", "file:///tmp/image", "../assets/MD-64.png", "%2e%2e/assets/MD-64.png"} {
		if _, err := load(src); err == nil {
			t.Fatal("preview fetched", src)
		}
	}
}
