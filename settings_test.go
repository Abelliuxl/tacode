package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFontSettings(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	choices := fontChoices()
	if choices[0] != defaultFamily || !slices.Contains(choices, "Menlo") {
		t.Fatalf("missing built-in or system font")
	}
	a := application{family: readFamily()}
	if a.family != defaultFamily || !doubleWidth(editorFont(a.family)) {
		t.Fatal("the default needs two Latin characters per Han character")
	}
	screen := ui.NewTester(func(c *ui.Context) {
		a.drawSettings(c, choices)
	}, 402, 230)
	screen.ClickAt(160, 34)
	screen.Key(ui.Cmd, ui.KeyA)
	screen.Type("Menlo")
	screen.Key(0, ui.KeyEnter)
	if a.family != "Menlo" || readFamily() != "Menlo" {
		t.Fatalf("saved %q instead of the selected font, controls %v", readFamily(), screen.Texts())
	}
	if !screen.HasText("中英文宽度未按 2∶1 对齐") {
		t.Fatal("no warning for non-aligned fallback")
	}
	click(t, screen, "恢复默认")
	if a.family != defaultFamily || readFamily() != defaultFamily {
		t.Fatal("reset did not persist")
	}
	storePreference("font", "A font no longer installed")
	if readFamily() != defaultFamily {
		t.Fatal("did not fall back after a font was removed")
	}
}

func TestPreviewFontAndReload(t *testing.T) {
	p, screen := testPage("# 标题\n\n正文\n\n    abcd")
	p.edit.Select(2, 8)
	click(t, screen, "预览 Markdown")
	for _, family := range []string{"Menlo", defaultFamily} {
		font := editorFont(family)
		p.edit.Font = font
		screen.Frame()
		if p.markdown.Theme.Font != font.Family || p.markdown.Theme.CodeFont != font.Family {
			t.Fatalf("preview does not follow %s", family)
		}
	}
	click(t, screen, "返回编辑")
	if p.edit.SelectedText() != "标题" || p.edit.Buffer.Modified() {
		t.Fatal("a font change modified selection or contents")
	}
	p.edit.Font = editorFont("Menlo")
	p.load(newText("文件已更新").buffer)
	if p.edit.Font != editorFont("Menlo") {
		t.Fatal("reload reset the font")
	}
}
